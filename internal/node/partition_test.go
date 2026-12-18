package node

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
)

func TestGatewayLossDoesNotInterruptLocalServices(t *testing.T) {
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

	nodeA := newTestNode(t, directory, "partition-a", domainA, domainB, certA, certDERA, certDERB, publicB)
	nodeB := newTestNode(t, directory, "partition-b", domainB, domainA, certB, certDERB, certDERA, publicA)

	peerListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	peerAddress := peerListener.Addr().String()
	if err := peerListener.Close(); err != nil {
		t.Fatal(err)
	}
	nodeA.config.ConnectAddress = peerAddress
	nodeB.config.ListenAddress = peerAddress

	localServiceA := startLocalService(t)
	localServiceB := startLocalService(t)
	assertLocalServiceReachable(t, localServiceA)
	assertLocalServiceReachable(t, localServiceB)

	clientEvents := logEvents{events: make(chan string, 32)}
	serverEvents := logEvents{events: make(chan string, 32)}
	nodeA.logger = slog.New(slog.NewJSONHandler(clientEvents, nil))
	nodeB.logger = slog.New(slog.NewJSONHandler(serverEvents, nil))

	serverCtx, stopServer := context.WithCancel(context.Background())
	defer stopServer()
	serverResult := make(chan error, 1)
	go func() { serverResult <- nodeB.Run(serverCtx) }()
	waitForTCPListener(t, peerAddress)

	clientCtx, stopClient := context.WithCancel(context.Background())
	defer stopClient()
	clientResult := make(chan error, 1)
	go func() { clientResult <- nodeA.Run(clientCtx) }()

	waitForSessionLog(t, clientEvents.events)
	waitForSessionLog(t, serverEvents.events)

	// Stop the remote gateway while keeping each domain's local service alive.
	stopServer()
	select {
	case err := <-serverResult:
		if err != nil {
			t.Fatalf("server node returned error after shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server node did not stop after context cancellation")
	}

	assertLocalServiceReachable(t, localServiceA)
	assertLocalServiceReachable(t, localServiceB)

	stopClient()
	select {
	case err := <-clientResult:
		if err != nil {
			t.Fatalf("client node returned error after shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("client node did not stop after context cancellation")
	}
}

func startLocalService(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}

func assertLocalServiceReachable(t *testing.T, listener net.Listener) {
	t.Helper()
	connection, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatalf("local service %s became unreachable: %v", listener.Addr(), err)
	}
	_ = connection.Close()
}

func waitForTCPListener(t *testing.T, address string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 100*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("listener %s did not become ready", address)
}
