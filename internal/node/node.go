package node

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/metadata"
	"github.com/Trytonottry/ofn/internal/session"
	"github.com/Trytonottry/ofn/internal/transport"
)

const (
	protocolVersion = control.ProtocolVersion
	heartbeatPeriod = 10 * time.Second
	maxConnections  = 8
)

type Node struct {
	config LoadedConfig
	cert   tls.Certificate
	store  *metadata.Store
	logger *slog.Logger
	sem    chan struct{}
}

func New(config LoadedConfig, logger *slog.Logger) (*Node, error) {
	certificate, err := tls.LoadX509KeyPair(config.TLSCertificateFile, config.TLSPrivateKeyFile)
	if err != nil {
		return nil, fmt.Errorf("load local TLS key pair: %w", err)
	}
	store, err := metadata.OpenStore(config.StateFile)
	if err != nil {
		return nil, fmt.Errorf("open metadata state: %w", err)
	}
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	return &Node{config: config, cert: certificate, store: store, logger: logger, sem: make(chan struct{}, maxConnections)}, nil
}

// Run starts the configured listener and/or outbound peer connection. A node
// may run both; the initial profile trusts exactly one explicitly configured peer.
func (n *Node) Run(ctx context.Context) error {
	if n.config.ListenAddress != "" {
		listener, err := net.Listen("tcp", n.config.ListenAddress)
		if err != nil {
			return fmt.Errorf("listen on %s: %w", n.config.ListenAddress, err)
		}
		defer listener.Close()
		n.logger.Info("OFN listener started", "address", listener.Addr().String(), "domain_id", n.config.LocalDomain.String())
		go n.acceptLoop(ctx, listener)
	}

	if n.config.ConnectAddress != "" {
		return n.connectLoop(ctx)
	}
	<-ctx.Done()
	return nil
}

func (n *Node) acceptLoop(ctx context.Context, listener net.Listener) {
	go func() {
		<-ctx.Done()
		_ = listener.Close()
	}()
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return
			}
			n.logger.Error("accept connection failed", "error", err)
			continue
		}
		select {
		case n.sem <- struct{}{}:
			go func() {
				defer func() { <-n.sem }()
				if err := n.handleConnection(ctx, conn, transport.PeerRoleServer); err != nil && ctx.Err() == nil {
					n.logger.Warn("inbound peer session ended", "peer_domain_id", n.config.PeerPin.DomainID.String(), "error", err)
				}
			}()
		default:
			n.logger.Warn("connection limit reached; rejecting peer")
			_ = conn.Close()
		}
	}
}

func (n *Node) connectLoop(ctx context.Context) error {
	for ctx.Err() == nil {
		if err := n.dialOnce(ctx); err != nil && ctx.Err() == nil {
			n.logger.Warn("peer session ended", "peer_domain_id", n.config.PeerPin.DomainID.String(), "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(3 * time.Second):
		}
	}
	return nil
}

func (n *Node) dialOnce(ctx context.Context) error {
	dialer := net.Dialer{Timeout: DefaultHandshakeTimeoutSeconds * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", n.config.ConnectAddress)
	if err != nil {
		return fmt.Errorf("dial peer: %w", err)
	}
	return n.handleConnection(ctx, conn, transport.PeerRoleClient)
}

func (n *Node) handleConnection(ctx context.Context, conn net.Conn, role transport.PeerRole) error {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(DefaultHandshakeTimeoutSeconds * time.Second))
	tlsConfig, err := transport.NewPinnedTLSConfig(n.cert, n.config.PeerPin, role)
	if err != nil {
		return err
	}
	secure := tls.Server(conn, tlsConfig)
	if role == transport.PeerRoleClient {
		secure = tls.Client(conn, tlsConfig)
	}
	if err := secure.HandshakeContext(ctx); err != nil {
		return fmt.Errorf("TLS handshake: %w", err)
	}
	_ = secure.SetDeadline(time.Time{})

	sessionRole := session.RoleResponder
	if role == transport.PeerRoleClient {
		sessionRole = session.RoleInitiator
	}
	state := secure.ConnectionState()
	controlSession, err := session.New(session.Config{
		Role: sessionRole, LocalDomainID: n.config.LocalDomain,
		ExpectedPeer: n.config.PeerPin, TLSState: state,
		MinVersion: protocolVersion, MaxVersion: protocolVersion,
		Capabilities:   []control.Capability{{ID: "metadata.v1", Mandatory: true}, {ID: "heartbeat.v1", Mandatory: true}},
		Implementation: n.config.Implementation,
	})
	if err != nil {
		return fmt.Errorf("create control session: %w", err)
	}
	stream, err := transport.NewStream(secure, transport.DefaultMaxFrameSize, DefaultReadTimeoutSeconds*time.Second, DefaultWriteTimeoutSeconds*time.Second)
	if err != nil {
		return err
	}
	channel, err := session.NewChannel(controlSession, stream)
	if err != nil {
		return err
	}
	if err := channel.Establish(); err != nil {
		return err
	}
	n.logger.Info("peer session established", "peer_domain_id", n.config.PeerPin.DomainID.String(), "protocol_version", protocolVersion)
	return n.runChannel(ctx, channel)
}

func (n *Node) runChannel(ctx context.Context, channel *session.Channel) error {
	readResult := make(chan error, 1)
	go func() {
		for {
			payload, err := channel.Receive()
			if err != nil {
				readResult <- err
				return
			}
			switch value := payload.(type) {
			case *control.Heartbeat:
				n.logger.Debug("peer heartbeat received", "peer_domain_id", n.config.PeerPin.DomainID.String())
			case *control.SessionClose:
				readResult <- nil
				return
			case *control.MetadataAnnouncement, *control.MetadataWithdrawal:
				if err := n.store.ApplyControlPayload(n.config.PeerPin.DomainID, value, n.config.PeerKey, time.Now(), 30*time.Second); err != nil {
					n.logger.Warn("metadata control payload rejected", "peer_domain_id", n.config.PeerPin.DomainID.String(), "error", err)
				} else {
					n.logger.Info("metadata control payload accepted", "peer_domain_id", n.config.PeerPin.DomainID.String(), "type", fmt.Sprintf("%T", value))
				}
			case *control.ProtocolError:
				n.logger.Warn("peer reported protocol error", "code", value.Code, "detail", value.Detail)
			default:
				n.logger.Warn("unsupported control payload ignored", "type", fmt.Sprintf("%T", payload))
			}
		}
	}()

	sentRecords := make(map[[32]byte]struct{})
	publishOutbox := func() error {
		records, err := metadata.ReadOutbox(n.config.OutboxDirectory)
		if err != nil {
			return fmt.Errorf("read metadata outbox: %w", err)
		}
		for _, record := range records {
			recordID, err := metadata.OutboxRecordID(record)
			if err != nil {
				return err
			}
			if _, sent := sentRecords[recordID]; sent {
				continue
			}
			var payload any
			switch record.Type {
			case metadata.OutboxAnnouncement:
				payload = control.MetadataAnnouncement{SignedMetadata: record.SignedMetadata}
			case metadata.OutboxWithdrawal:
				payload = *record.Withdrawal
			default:
				return fmt.Errorf("unsupported metadata outbox record type %q", record.Type)
			}
			if err := channel.Send(payload); err != nil {
				return fmt.Errorf("publish metadata outbox record: %w", err)
			}
			sentRecords[recordID] = struct{}{}
			n.logger.Info("metadata outbox record sent", "peer_domain_id", n.config.PeerPin.DomainID.String(), "type", record.Type)
		}
		return nil
	}
	if err := publishOutbox(); err != nil {
		return err
	}
	outboxTicker := time.NewTicker(2 * time.Second)
	defer outboxTicker.Stop()

	ticker := time.NewTicker(heartbeatPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = channel.Close(control.CloseShutdown)
			return nil
		case err := <-readResult:
			return err
		case <-outboxTicker.C:
			if err := publishOutbox(); err != nil {
				return err
			}
		case <-ticker.C:
			if err := channel.Send(control.Heartbeat{}); err != nil {
				return fmt.Errorf("send heartbeat: %w", err)
			}
		}
	}
}
