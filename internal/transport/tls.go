package transport

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
)

var (
	ErrInvalidPeerPin     = errors.New("invalid peer pin")
	ErrPeerPinMismatch    = errors.New("peer SPKI fingerprint does not match configured pin")
	ErrPeerDomainMismatch = errors.New("peer Domain ID does not match configured identity")
	ErrInvalidPeerCert    = errors.New("invalid peer certificate")
)

// PeerPin binds an operator-provisioned Domain ID to a gateway TLS public key.
// SPKISHA256 is SHA-256 over the DER-encoded SubjectPublicKeyInfo, not the certificate.
type PeerPin struct {
	DomainID   identity.DomainID
	SPKISHA256 [sha256.Size]byte
}

// PeerRole identifies the local TLS endpoint role.
type PeerRole uint8

const (
	PeerRoleClient PeerRole = iota + 1
	PeerRoleServer
)

// NewPeerPin creates a pin from a DER-encoded X.509 certificate.
func NewPeerPin(domainID identity.DomainID, certificateDER []byte) (PeerPin, error) {
	if domainID == (identity.DomainID{}) {
		return PeerPin{}, ErrInvalidPeerPin
	}
	certificate, err := x509.ParseCertificate(certificateDER)
	if err != nil {
		return PeerPin{}, fmt.Errorf("parse peer certificate: %w", err)
	}
	return PeerPin{DomainID: domainID, SPKISHA256: sha256.Sum256(certificate.RawSubjectPublicKeyInfo)}, nil
}

// SPKIFingerprint returns the SHA-256 fingerprint of a certificate's public key info.
func SPKIFingerprint(certificate *x509.Certificate) [sha256.Size]byte {
	if certificate == nil {
		return [sha256.Size]byte{}
	}
	return sha256.Sum256(certificate.RawSubjectPublicKeyInfo)
}

// NewPinnedTLSConfig builds a TLS 1.3-only configuration with explicit SPKI pinning.
// The caller must provision PeerPin out of band; this function never performs TOFU or CA discovery.
func NewPinnedTLSConfig(localCertificate tls.Certificate, expectedPeer PeerPin, role PeerRole) (*tls.Config, error) {
	if expectedPeer.DomainID == (identity.DomainID{}) || expectedPeer.SPKISHA256 == ([sha256.Size]byte{}) {
		return nil, ErrInvalidPeerPin
	}
	if role != PeerRoleClient && role != PeerRoleServer {
		return nil, errors.New("invalid local TLS role")
	}
	if len(localCertificate.Certificate) == 0 || localCertificate.PrivateKey == nil {
		return nil, errors.New("local TLS certificate and private key are required")
	}
	localLeaf, err := x509.ParseCertificate(localCertificate.Certificate[0])
	if err != nil {
		return nil, fmt.Errorf("parse local TLS certificate: %w", err)
	}
	if err := validateCertificateUsage(localLeaf, oppositeRole(role)); err != nil {
		return nil, fmt.Errorf("validate local TLS certificate: %w", err)
	}
	localCertificate.Leaf = localLeaf

	config := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		MaxVersion:         tls.VersionTLS13,
		Certificates:       []tls.Certificate{localCertificate},
		InsecureSkipVerify: true, // Verification is replaced by the explicit SPKI pin callback below.
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			return verifyPinnedCertificate(rawCerts, expectedPeer, role)
		},
	}
	if role == PeerRoleServer {
		config.ClientAuth = tls.RequireAnyClientCert
	}
	return config, nil
}

func verifyPinnedCertificate(rawCerts [][]byte, expected PeerPin, localRole PeerRole) error {
	if len(rawCerts) == 0 {
		return fmt.Errorf("%w: peer did not present a certificate", ErrInvalidPeerCert)
	}
	certificate, err := x509.ParseCertificate(rawCerts[0])
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPeerCert, err)
	}
	if err := validateCertificateUsage(certificate, oppositeRole(localRole)); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPeerCert, err)
	}
	if SPKIFingerprint(certificate) != expected.SPKISHA256 {
		return ErrPeerPinMismatch
	}
	return nil
}

// VerifyPeerDomain checks the post-handshake greeting identity against the pin
// used to authenticate the TLS peer. A successful TLS handshake alone does not
// establish peering or authorize application access.
func VerifyPeerDomain(state tls.ConnectionState, expected PeerPin, claimedDomainID identity.DomainID) error {
	if expected.DomainID == (identity.DomainID{}) || expected.SPKISHA256 == ([sha256.Size]byte{}) {
		return ErrInvalidPeerPin
	}
	if !state.HandshakeComplete || state.Version != tls.VersionTLS13 || len(state.PeerCertificates) == 0 {
		return ErrInvalidPeerCert
	}
	if SPKIFingerprint(state.PeerCertificates[0]) != expected.SPKISHA256 {
		return ErrPeerPinMismatch
	}
	if claimedDomainID != expected.DomainID {
		return ErrPeerDomainMismatch
	}
	return nil
}

func validateCertificateUsage(certificate *x509.Certificate, certificateRole PeerRole) error {
	// This profile deliberately authenticates by an operator-provisioned SPKI pin,
	// not DNS names or a public CA. Still enforce certificate validity and purpose.
	now := time.Now()
	if now.Before(certificate.NotBefore) || now.After(certificate.NotAfter) {
		return errors.New("certificate is outside its validity period")
	}
	if certificate.IsCA {
		return errors.New("peer leaf certificate must not be a CA")
	}
	if certificate.KeyUsage != 0 && certificate.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		return errors.New("certificate does not permit digital signatures")
	}
	var required x509.ExtKeyUsage
	if certificateRole == PeerRoleServer {
		required = x509.ExtKeyUsageServerAuth
	} else {
		required = x509.ExtKeyUsageClientAuth
	}
	if len(certificate.ExtKeyUsage) > 0 {
		allowed := false
		for _, usage := range certificate.ExtKeyUsage {
			if usage == required || usage == x509.ExtKeyUsageAny {
				allowed = true
				break
			}
		}
		if !allowed {
			return errors.New("certificate extended key usage does not match TLS role")
		}
	}
	return nil
}

func oppositeRole(role PeerRole) PeerRole {
	if role == PeerRoleClient {
		return PeerRoleServer
	}
	return PeerRoleClient
}
