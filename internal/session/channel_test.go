package session

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/transport"
)

func TestChannelEstablishExchangeAndClose(t *testing.T) {
	clientDomain, serverDomain := newDomain(t), newDomain(t)
	clientCert := channelCertificate(t, "client")
	serverCert := channelCertificate(t, "server")
	clientTLS, serverTLS := tlsPair(t, clientCert, serverCert)
	clientPin := channelPin(t, serverDomain, serverCert)
	serverPin := channelPin(t, clientDomain, clientCert)

	clientSession, err := New(Config{
		Role: RoleInitiator, LocalDomainID: clientDomain, ExpectedPeer: clientPin,
		TLSState: clientTLS.ConnectionState(), MinVersion: 1, MaxVersion: 1,
		Capabilities: []control.Capability{{ID: "heartbeat", Mandatory: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	serverSession, err := New(Config{
		Role: RoleResponder, LocalDomainID: serverDomain, ExpectedPeer: serverPin,
		TLSState: serverTLS.ConnectionState(), MinVersion: 1, MaxVersion: 1,
		Capabilities: []control.Capability{{ID: "heartbeat", Mandatory: true}},
	})
	if err != nil {
		t.Fatal(err)
	}

	clientStream, err := transport.NewStream(clientTLS, 0, time.Second, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	serverStream, err := transport.NewStream(serverTLS, 0, time.Second, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewChannel(clientSession, clientStream)
	if err != nil {
		t.Fatal(err)
	}
	server, err := NewChannel(serverSession, serverStream)
	if err != nil {
		t.Fatal(err)
	}

	establish := make(chan error, 1)
	go func() { establish <- server.Establish() }()
	if err := client.Establish(); err != nil {
		t.Fatalf("client establish: %v", err)
	}
	if err := <-establish; err != nil {
		t.Fatalf("server establish: %v", err)
	}

	type receiveResult struct {
		payload any
		err     error
	}
	heartbeatReceived := make(chan receiveResult, 1)
	go func() {
		payload, err := server.Receive()
		heartbeatReceived <- receiveResult{payload: payload, err: err}
	}()
	if err := client.Send(control.Heartbeat{}); err != nil {
		t.Fatal(err)
	}
	heartbeat := <-heartbeatReceived
	if heartbeat.err != nil {
		t.Fatal(heartbeat.err)
	}
	if _, ok := heartbeat.payload.(*control.Heartbeat); !ok {
		t.Fatalf("received payload type %T, want *control.Heartbeat", heartbeat.payload)
	}

	closeDone := make(chan error, 1)
	go func() {
		payload, err := server.Receive()
		if err == nil {
			if _, ok := payload.(*control.SessionClose); !ok {
				err = errors.New("received message was not SessionClose")
			}
		}
		closeDone <- err
	}()
	if err := client.Close(control.CloseNormal); err != nil {
		t.Fatal(err)
	}
	if err := <-closeDone; err != nil {
		t.Fatal(err)
	}
}

func tlsPair(t *testing.T, clientCert, serverCert tls.Certificate) (*tls.Conn, *tls.Conn) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	serverConn := make(chan net.Conn, 1)
	acceptErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			acceptErr <- err
			return
		}
		serverConn <- conn
	}()

	clientNet, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var serverNet net.Conn
	select {
	case serverNet = <-serverConn:
	case err := <-acceptErr:
		t.Fatal(err)
	}

	client := tls.Client(clientNet, &tls.Config{
		Certificates: []tls.Certificate{clientCert}, InsecureSkipVerify: true,
		MinVersion: tls.VersionTLS13,
	})
	server := tls.Server(serverNet, &tls.Config{
		Certificates: []tls.Certificate{serverCert}, ClientAuth: tls.RequireAnyClientCert,
		InsecureSkipVerify: true, MinVersion: tls.VersionTLS13,
	})
	errs := make(chan error, 2)
	go func() { errs <- client.Handshake() }()
	go func() { errs <- server.Handshake() }()
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	return client, server
}

func channelCertificate(t *testing.T, name string) tls.Certificate {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    now.Add(-time.Minute),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func channelPin(t *testing.T, domain identity.DomainID, cert tls.Certificate) transport.PeerPin {
	t.Helper()
	pin, err := transport.NewPeerPin(domain, cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	return pin
}
