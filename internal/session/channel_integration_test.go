package session

import (
	"crypto/tls"
	"io"
	"net"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/transport"
)

func TestTwoDomainChannelReconnectPreservesLocalServices(t *testing.T) {
	domainA, domainB := newDomain(t), newDomain(t)
	certA := channelCertificate(t, "domain-a-gateway")
	certB := channelCertificate(t, "domain-b-gateway")

	serviceA := startLocalTestService(t)
	serviceB := startLocalTestService(t)
	assertLocalTestServiceAvailable(t, serviceA)
	assertLocalTestServiceAvailable(t, serviceB)

	channelA, channelB := newTwoDomainChannels(t, domainA, domainB, certA, certB)
	establishTwoDomainChannels(t, channelA, channelB)
	assertNegotiatedHeartbeat(t, channelA, channelB)

	closeRemote := make(chan error, 1)
	go func() {
		payload, err := channelB.Receive()
		if err == nil {
			if _, ok := payload.(*control.SessionClose); !ok {
				err = io.ErrUnexpectedEOF
			}
		}
		closeRemote <- err
	}()
	if err := channelA.Close(control.CloseNormal); err != nil {
		t.Fatalf("close first control channel: %v", err)
	}
	if err := <-closeRemote; err != nil {
		t.Fatalf("receive first channel close: %v", err)
	}

	// A control-channel failure must not take either independently hosted
	// local service offline or change its local network configuration.
	assertLocalTestServiceAvailable(t, serviceA)
	assertLocalTestServiceAvailable(t, serviceB)

	reconnectedA, reconnectedB := newTwoDomainChannels(t, domainA, domainB, certA, certB)
	establishTwoDomainChannels(t, reconnectedA, reconnectedB)
	assertNegotiatedHeartbeat(t, reconnectedA, reconnectedB)
	assertLocalTestServiceAvailable(t, serviceA)
	assertLocalTestServiceAvailable(t, serviceB)

	closeRemote = make(chan error, 1)
	go func() {
		payload, err := reconnectedB.Receive()
		if err == nil {
			if _, ok := payload.(*control.SessionClose); !ok {
				err = io.ErrUnexpectedEOF
			}
		}
		closeRemote <- err
	}()
	if err := reconnectedA.Close(control.CloseNormal); err != nil {
		t.Fatalf("close reconnected control channel: %v", err)
	}
	if err := <-closeRemote; err != nil {
		t.Fatalf("receive reconnected channel close: %v", err)
	}
}

func newTwoDomainChannels(
	t *testing.T,
	domainA, domainB identity.DomainID,
	certA, certB tls.Certificate,
) (*Channel, *Channel) {
	t.Helper()
	tlsA, tlsB := tlsPair(t, certA, certB)
	pinA := channelPin(t, domainB, certB)
	pinB := channelPin(t, domainA, certA)

	sessionA, err := New(Config{
		Role:           RoleInitiator,
		LocalDomainID:  domainA,
		ExpectedPeer:   pinA,
		TLSState:       tlsA.ConnectionState(),
		MinVersion:     1,
		MaxVersion:     1,
		Capabilities:   []control.Capability{{ID: "heartbeat", Mandatory: true}},
		Implementation: "ofn-integration-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessionB, err := New(Config{
		Role:           RoleResponder,
		LocalDomainID:  domainB,
		ExpectedPeer:   pinB,
		TLSState:       tlsB.ConnectionState(),
		MinVersion:     1,
		MaxVersion:     1,
		Capabilities:   []control.Capability{{ID: "heartbeat", Mandatory: true}},
		Implementation: "ofn-integration-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	streamA, err := transport.NewStream(tlsA, 0, 2*time.Second, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	streamB, err := transport.NewStream(tlsB, 0, 2*time.Second, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	channelA, err := NewChannel(sessionA, streamA)
	if err != nil {
		t.Fatal(err)
	}
	channelB, err := NewChannel(sessionB, streamB)
	if err != nil {
		t.Fatal(err)
	}
	return channelA, channelB
}

func establishTwoDomainChannels(t *testing.T, channelA, channelB *Channel) {
	t.Helper()
	established := make(chan error, 1)
	go func() { established <- channelB.Establish() }()
	if err := channelA.Establish(); err != nil {
		t.Fatalf("domain A establish: %v", err)
	}
	if err := <-established; err != nil {
		t.Fatalf("domain B establish: %v", err)
	}
	if channelA.session.State() != StateEstablished || channelB.session.State() != StateEstablished {
		t.Fatal("both domain sessions must be established")
	}
	versionA, okA := channelA.session.NegotiatedVersion()
	versionB, okB := channelB.session.NegotiatedVersion()
	if !okA || !okB || versionA != 1 || versionB != 1 {
		t.Fatalf("negotiated versions = (%d, %t), (%d, %t); want (1, true) for both", versionA, okA, versionB, okB)
	}
}

func assertNegotiatedHeartbeat(t *testing.T, channelA, channelB *Channel) {
	t.Helper()
	if got := channelA.session.NegotiatedCapabilities(); len(got) != 1 || got[0] != "heartbeat" {
		t.Fatalf("domain A negotiated capabilities = %v, want [heartbeat]", got)
	}
	if got := channelB.session.NegotiatedCapabilities(); len(got) != 1 || got[0] != "heartbeat" {
		t.Fatalf("domain B negotiated capabilities = %v, want [heartbeat]", got)
	}
	assertHeartbeatExchange(t, channelA, channelB)
	assertHeartbeatExchange(t, channelB, channelA)
}

func assertHeartbeatExchange(t *testing.T, sender, receiver *Channel) {
	t.Helper()
	received := make(chan error, 1)
	go func() {
		payload, err := receiver.Receive()
		if err == nil {
			if _, ok := payload.(*control.Heartbeat); !ok {
				err = io.ErrUnexpectedEOF
			}
		}
		received <- err
	}()
	if err := sender.Send(control.Heartbeat{}); err != nil {
		t.Fatalf("send heartbeat: %v", err)
	}
	if err := <-received; err != nil {
		t.Fatalf("receive heartbeat: %v", err)
	}
}

func startLocalTestService(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_, _ = conn.Write([]byte("local-ok"))
			}()
		}
	}()
	return listener.Addr().String()
}

func assertLocalTestServiceAvailable(t *testing.T, address string) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", address, time.Second)
	if err != nil {
		t.Fatalf("local service %s unavailable: %v", address, err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	response := make([]byte, len("local-ok"))
	if _, err := io.ReadFull(conn, response); err != nil {
		t.Fatalf("read local service %s: %v", address, err)
	}
	if string(response) != "local-ok" {
		t.Fatalf("local service %s returned %q", address, response)
	}
}
