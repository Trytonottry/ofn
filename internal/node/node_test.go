package node

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log/slog"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/transport"
)

type logEvents struct{ events chan string }

func (w logEvents) Write(data []byte) (int, error) {
	select {
	case w.events <- string(data):
	default:
	}
	return len(data), nil
}

func TestTwoNodesEstablishAndCloseControlSession(t *testing.T) {
	directory := t.TempDir()
	domainA, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	domainB, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	certA, certDERA := writeTestCertificate(t, "domain-a")
	certB, certDERB := writeTestCertificate(t, "domain-b")
	publicA, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicB, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	nodeA := newTestNode(t, directory, "a", domainA, domainB, certA, certDERA, certDERB, publicB)
	nodeB := newTestNode(t, directory, "b", domainB, domainA, certB, certDERB, certDERA, publicA)
	clientEvents := logEvents{events: make(chan string, 8)}
	serverEvents := logEvents{events: make(chan string, 8)}
	nodeA.logger = slog.New(slog.NewJSONHandler(clientEvents, nil))
	nodeB.logger = slog.New(slog.NewJSONHandler(serverEvents, nil))

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverResult := make(chan error, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			serverResult <- acceptErr
			return
		}
		serverResult <- nodeB.handleConnection(ctx, conn, transport.PeerRoleServer)
	}()

	clientConn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	clientResult := make(chan error, 1)
	go func() {
		clientResult <- nodeA.handleConnection(ctx, clientConn, transport.PeerRoleClient)
	}()

	waitForSessionLog(t, clientEvents.events)
	waitForSessionLog(t, serverEvents.events)
	cancel()

	select {
	case err := <-clientResult:
		if err != nil {
			t.Fatalf("client session returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("client session did not stop after context cancellation")
	}
	select {
	case err := <-serverResult:
		if err != nil {
			t.Fatalf("server session returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server session did not stop after context cancellation")
	}
}

func newTestNode(t *testing.T, directory, suffix string, local, peer identity.DomainID, localCert tls.Certificate, localDER, peerDER []byte, peerMetadataKey ed25519.PublicKey) *Node {
	t.Helper()
	certificatePath := filepath.Join(directory, suffix+".crt")
	keyPath := filepath.Join(directory, suffix+".key")
	if err := os.WriteFile(certificatePath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: localDER}), 0o644); err != nil {
		t.Fatal(err)
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(localCert.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	peerKeyPath := filepath.Join(directory, suffix+"-peer.pub")
	if err := os.WriteFile(peerKeyPath, peerMetadataKey, 0o644); err != nil {
		t.Fatal(err)
	}
	pin, err := transport.NewPeerPin(peer, peerDER)
	if err != nil {
		t.Fatal(err)
	}
	instance, err := New(LoadedConfig{
		Config: Config{
			TLSCertificateFile: certificatePath, TLSPrivateKeyFile: keyPath,
			StateFile: filepath.Join(directory, suffix+"-state.cbor"), Implementation: "node-test",
		},
		LocalDomain: local, PeerPin: pin, PeerKey: peerMetadataKey,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return instance
}

func writeTestCertificate(t *testing.T, name string) (tls.Certificate, []byte) {
	t.Helper()
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    now.Add(-time.Minute), NotAfter: now.Add(time.Hour),
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER}),
	)
	if err != nil {
		t.Fatal(err)
	}
	return certificate, der
}

func waitForSessionLog(t *testing.T, events <-chan string) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case event := <-events:
			if strings.Contains(event, "peer session established") {
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for peer session establishment log")
		}
	}
}
