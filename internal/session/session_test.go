package session

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/transport"
)

func TestSessionHandshakeAndSequenceEnforcement(t *testing.T) {
	clientDomain := newDomain(t)
	serverDomain := newDomain(t)
	clientCert := newCertificate(t, "client")
	serverCert := newCertificate(t, "server")
	clientPin := newPin(t, clientDomain, clientCert)
	serverPin := newPin(t, serverDomain, serverCert)

	client, err := New(Config{
		Role: RoleInitiator, LocalDomainID: clientDomain, ExpectedPeer: serverPin,
		TLSState: connectionState(t, serverCert), MinVersion: 1, MaxVersion: 2,
		Capabilities: []control.Capability{{ID: "heartbeat", Mandatory: true}, {ID: "metadata/v1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	server, err := New(Config{
		Role: RoleResponder, LocalDomainID: serverDomain, ExpectedPeer: clientPin,
		TLSState: connectionState(t, clientCert), MinVersion: 1, MaxVersion: 1,
		Capabilities: []control.Capability{{ID: "heartbeat", Mandatory: true}},
	})
	if err != nil {
		t.Fatal(err)
	}

	first, err := client.Start()
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.AcceptGreeting(first)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.AcceptGreeting(response); err != nil {
		t.Fatal(err)
	}
	if client.State() != StateEstablished || server.State() != StateEstablished {
		t.Fatal("both sessions should be established")
	}
	if version, ok := client.NegotiatedVersion(); !ok || version != 1 {
		t.Fatalf("client negotiated version = %d, established = %v; want 1/true", version, ok)
	}
	if got := client.NegotiatedCapabilities(); len(got) != 1 || got[0] != "heartbeat" {
		t.Fatalf("negotiated capabilities = %v, want [heartbeat]", got)
	}

	message, err := client.Send(control.Heartbeat{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.Receive(message); err != nil {
		t.Fatalf("receive heartbeat: %v", err)
	}
	if _, err := server.Receive(message); !errors.Is(err, ErrUnexpectedSequence) {
		t.Fatalf("replayed message error = %v, want ErrUnexpectedSequence", err)
	}
}

func TestSessionRejectsMismatchedGreetingDomain(t *testing.T) {
	localDomain := newDomain(t)
	expectedDomain := newDomain(t)
	claimedDomain := newDomain(t)
	peerCert := newCertificate(t, "peer")
	peerPin := newPin(t, expectedDomain, peerCert)
	s, err := New(Config{
		Role: RoleInitiator, LocalDomainID: localDomain, ExpectedPeer: peerPin,
		TLSState: connectionState(t, peerCert), MinVersion: 1, MaxVersion: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	epoch, err := control.NewSessionEpoch()
	if err != nil {
		t.Fatal(err)
	}
	message, err := control.EncodeMessage(epoch, 1, control.Greeting{
		ProtocolFamily: control.ProtocolFamily, MinVersion: 1, MaxVersion: 1,
		DomainID: claimedDomain,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.epoch = epoch
	if _, err := s.AcceptGreeting(message); !errors.Is(err, transport.ErrPeerDomainMismatch) {
		t.Fatalf("mismatched Domain ID error = %v, want ErrPeerDomainMismatch", err)
	}
}

func TestSessionRejectsMissingMandatoryCapability(t *testing.T) {
	clientDomain := newDomain(t)
	serverDomain := newDomain(t)
	clientCert := newCertificate(t, "client")
	serverCert := newCertificate(t, "server")
	clientPin := newPin(t, clientDomain, clientCert)
	serverPin := newPin(t, serverDomain, serverCert)
	client, err := New(Config{
		Role: RoleInitiator, LocalDomainID: clientDomain, ExpectedPeer: serverPin,
		TLSState: connectionState(t, serverCert), MinVersion: 1, MaxVersion: 1,
		Capabilities: []control.Capability{{ID: "required-feature", Mandatory: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	server, err := New(Config{
		Role: RoleResponder, LocalDomainID: serverDomain, ExpectedPeer: clientPin,
		TLSState: connectionState(t, clientCert), MinVersion: 1, MaxVersion: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := client.Start()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.AcceptGreeting(first); !errors.Is(err, ErrMandatoryCapability) {
		t.Fatalf("missing mandatory capability error = %v, want ErrMandatoryCapability", err)
	}
}

func TestSessionRejectsIncompatibleVersionRanges(t *testing.T) {
	clientDomain := newDomain(t)
	serverDomain := newDomain(t)
	clientCert := newCertificate(t, "client")
	serverCert := newCertificate(t, "server")
	clientPin := newPin(t, clientDomain, clientCert)
	serverPin := newPin(t, serverDomain, serverCert)
	client, err := New(Config{
		Role: RoleInitiator, LocalDomainID: clientDomain, ExpectedPeer: serverPin,
		TLSState: connectionState(t, serverCert), MinVersion: 2, MaxVersion: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	server, err := New(Config{
		Role: RoleResponder, LocalDomainID: serverDomain, ExpectedPeer: clientPin,
		TLSState: connectionState(t, clientCert), MinVersion: 1, MaxVersion: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := client.Start()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.AcceptGreeting(first); !errors.Is(err, ErrNoProtocolVersion) {
		t.Fatalf("incompatible version error = %v, want ErrNoProtocolVersion", err)
	}
}

func newDomain(t *testing.T) identity.DomainID {
	t.Helper()
	id, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func newCertificate(t *testing.T, name string) tls.Certificate {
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
	return tls.Certificate{Certificate: [][]byte{der}}
}

func newPin(t *testing.T, domain identity.DomainID, cert tls.Certificate) transport.PeerPin {
	t.Helper()
	pin, err := transport.NewPeerPin(domain, cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	return pin
}

func connectionState(t *testing.T, cert tls.Certificate) tls.ConnectionState {
	t.Helper()
	parsed, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	return tls.ConnectionState{
		Version: tls.VersionTLS13, HandshakeComplete: true,
		PeerCertificates: []*x509.Certificate{parsed},
	}
}
