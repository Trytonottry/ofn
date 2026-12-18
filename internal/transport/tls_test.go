package transport

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
)

func TestPinnedTLS13MutualAuthentication(t *testing.T) {
	clientCert := testCertificate(t, "client")
	serverCert := testCertificate(t, "server")
	clientDomain := testDomainID(t)
	serverDomain := testDomainID(t)
	clientPin := testPin(t, clientDomain, clientCert)
	serverPin := testPin(t, serverDomain, serverCert)

	clientConfig, err := NewPinnedTLSConfig(clientCert, serverPin, PeerRoleClient)
	if err != nil {
		t.Fatal(err)
	}
	serverConfig, err := NewPinnedTLSConfig(serverCert, clientPin, PeerRoleServer)
	if err != nil {
		t.Fatal(err)
	}

	clientConn, serverConn := handshakePair(t, clientConfig, serverConfig)
	defer clientConn.Close()
	defer serverConn.Close()
	if got := clientConn.ConnectionState().Version; got != tls.VersionTLS13 {
		t.Fatalf("client negotiated TLS version %#x, want TLS 1.3", got)
	}
	if got := serverConn.ConnectionState().Version; got != tls.VersionTLS13 {
		t.Fatalf("server negotiated TLS version %#x, want TLS 1.3", got)
	}
	if err := VerifyPeerDomain(clientConn.ConnectionState(), serverPin, serverDomain); err != nil {
		t.Fatalf("verify server Domain ID: %v", err)
	}
	if err := VerifyPeerDomain(serverConn.ConnectionState(), clientPin, clientDomain); err != nil {
		t.Fatalf("verify client Domain ID: %v", err)
	}
}

func TestPinnedTLSRejectsUnknownSPKI(t *testing.T) {
	clientCert := testCertificate(t, "client")
	serverCert := testCertificate(t, "server")
	wrongServerCert := testCertificate(t, "wrong-server")
	clientPin := testPin(t, testDomainID(t), clientCert)
	serverPin := testPin(t, testDomainID(t), serverCert)
	wrongServerPin := testPin(t, serverPin.DomainID, wrongServerCert)

	clientConfig, err := NewPinnedTLSConfig(clientCert, wrongServerPin, PeerRoleClient)
	if err != nil {
		t.Fatal(err)
	}
	serverConfig, err := NewPinnedTLSConfig(serverCert, clientPin, PeerRoleServer)
	if err != nil {
		t.Fatal(err)
	}
	_, _, clientErr, serverErr := handshakePairErrors(t, clientConfig, serverConfig)
	if clientErr == nil && serverErr == nil {
		t.Fatal("handshake succeeded with an unknown server SPKI")
	}
	if !errors.Is(clientErr, ErrPeerPinMismatch) && !errors.Is(serverErr, ErrPeerPinMismatch) {
		t.Fatalf("expected SPKI pin mismatch, client error: %v, server error: %v", clientErr, serverErr)
	}
}

func TestVerifyPeerDomainRejectsMismatchedDomainID(t *testing.T) {
	clientCert := testCertificate(t, "client")
	serverCert := testCertificate(t, "server")
	clientPin := testPin(t, testDomainID(t), clientCert)
	serverDomain := testDomainID(t)
	serverPin := testPin(t, serverDomain, serverCert)

	clientConfig, err := NewPinnedTLSConfig(clientCert, serverPin, PeerRoleClient)
	if err != nil {
		t.Fatal(err)
	}
	serverConfig, err := NewPinnedTLSConfig(serverCert, clientPin, PeerRoleServer)
	if err != nil {
		t.Fatal(err)
	}
	clientConn, serverConn := handshakePair(t, clientConfig, serverConfig)
	defer clientConn.Close()
	defer serverConn.Close()

	wrongDomain := testDomainID(t)
	if err := VerifyPeerDomain(clientConn.ConnectionState(), serverPin, wrongDomain); !errors.Is(err, ErrPeerDomainMismatch) {
		t.Fatalf("expected Domain ID mismatch, got %v", err)
	}
}

func TestNewPinnedTLSConfigRejectsMissingPin(t *testing.T) {
	cert := testCertificate(t, "local")
	if _, err := NewPinnedTLSConfig(cert, PeerPin{}, PeerRoleClient); !errors.Is(err, ErrInvalidPeerPin) {
		t.Fatalf("expected invalid peer pin, got %v", err)
	}
}

func handshakePair(t *testing.T, clientConfig, serverConfig *tls.Config) (*tls.Conn, *tls.Conn) {
	t.Helper()
	clientConn, serverConn, clientErr, serverErr := handshakePairErrors(t, clientConfig, serverConfig)
	if clientErr != nil || serverErr != nil {
		t.Fatalf("TLS handshake failed; client: %v; server: %v", clientErr, serverErr)
	}
	return clientConn, serverConn
}

func handshakePairErrors(t *testing.T, clientConfig, serverConfig *tls.Config) (*tls.Conn, *tls.Conn, error, error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverResult := make(chan struct {
		conn *tls.Conn
		err  error
	}, 1)
	go func() {
		raw, acceptErr := listener.Accept()
		if acceptErr != nil {
			serverResult <- struct {
				conn *tls.Conn
				err  error
			}{err: acceptErr}
			return
		}
		conn := tls.Server(raw, serverConfig.Clone())
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		serverResult <- struct {
			conn *tls.Conn
			err  error
		}{conn: conn, err: conn.Handshake()}
	}()

	rawClient, err := net.DialTimeout("tcp", listener.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	clientConn := tls.Client(rawClient, clientConfig.Clone())
	_ = clientConn.SetDeadline(time.Now().Add(5 * time.Second))
	clientErr := clientConn.Handshake()
	server := <-serverResult
	return clientConn, server.conn, clientErr, server.err
}

func testCertificate(t *testing.T, commonName string) tls.Certificate {
	t.Helper()
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    now.Add(-time.Minute),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := tls.X509KeyPair(pemCertificate(der), pemPrivateKey(privateKey))
	if err != nil {
		t.Fatal(err)
	}
	return certificate
}

func pemCertificate(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func pemPrivateKey(privateKey ed25519.PrivateKey) []byte {
	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		panic(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

func testPin(t *testing.T, domainID identity.DomainID, certificate tls.Certificate) PeerPin {
	t.Helper()
	pin, err := NewPeerPin(domainID, certificate.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	return pin
}

func testDomainID(t *testing.T) identity.DomainID {
	t.Helper()
	id, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}
