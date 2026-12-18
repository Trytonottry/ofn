package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Trytonottry/ofn/internal/identity"
)

func TestIdentityInitCreatesDomainAndEd25519Keys(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "identity")
	var stdout, stderr bytes.Buffer
	if err := run([]string{"identity", "init", "-dir", directory}, &stdout, &stderr); err != nil {
		t.Fatalf("identity init: %v", err)
	}

	domainData, err := os.ReadFile(filepath.Join(directory, "domain-id"))
	if err != nil {
		t.Fatal(err)
	}
	domainID, err := identity.ParseDomainID(strings.TrimSpace(string(domainData)))
	if err != nil || domainID == (identity.DomainID{}) {
		t.Fatalf("invalid generated Domain ID: %v", err)
	}
	privateData, err := os.ReadFile(filepath.Join(directory, "metadata-signing.key"))
	if err != nil {
		t.Fatal(err)
	}
	publicData, err := os.ReadFile(filepath.Join(directory, "metadata-signing.pub"))
	if err != nil {
		t.Fatal(err)
	}
	if len(privateData) != ed25519.PrivateKeySize || len(publicData) != ed25519.PublicKeySize {
		t.Fatalf("unexpected Ed25519 key sizes: private=%d public=%d", len(privateData), len(publicData))
	}
	if !ed25519.PublicKey(publicData).Equal(ed25519.PrivateKey(privateData).Public()) {
		t.Fatal("generated Ed25519 public key does not match private key")
	}
	privateInfo, err := os.Stat(filepath.Join(directory, "metadata-signing.key"))
	if err != nil {
		t.Fatal(err)
	}
	if privateInfo.Mode().Perm() != 0o600 {
		t.Fatalf("private key mode = %o, want 600", privateInfo.Mode().Perm())
	}
}

func TestIdentityInitDoesNotOverwriteExistingFiles(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "domain-id")
	if err := os.WriteFile(path, []byte("keep-me"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	err := run([]string{"identity", "init", "-dir", directory}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected identity init to fail on existing output files")
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != "keep-me" {
		t.Fatal("existing file was overwritten")
	}
}

func TestTLSInitAndFingerprint(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "tls")
	var initOut, stderr bytes.Buffer
	if err := run([]string{"tls", "init", "-dir", directory, "-common-name", "test-ofn"}, &initOut, &stderr); err != nil {
		t.Fatalf("tls init: %v", err)
	}
	certificatePath := filepath.Join(directory, "tls.crt")
	certificate, err := readCertificate(certificatePath)
	if err != nil {
		t.Fatal(err)
	}
	if len(certificate.ExtKeyUsage) != 2 {
		t.Fatalf("expected serverAuth and clientAuth, got %v", certificate.ExtKeyUsage)
	}
	expected := sha256.Sum256(certificate.RawSubjectPublicKeyInfo)
	var fingerprintOut bytes.Buffer
	if err := run([]string{"tls", "fingerprint", "-cert", certificatePath}, &fingerprintOut, &stderr); err != nil {
		t.Fatalf("tls fingerprint: %v", err)
	}
	if strings.TrimSpace(fingerprintOut.String()) != hex.EncodeToString(expected[:]) {
		t.Fatal("reported SPKI fingerprint does not match certificate")
	}
	keyInfo, err := os.Stat(filepath.Join(directory, "tls.key"))
	if err != nil {
		t.Fatal(err)
	}
	if keyInfo.Mode().Perm() != 0o600 {
		t.Fatalf("TLS private key mode = %o, want 600", keyInfo.Mode().Perm())
	}
}

func TestTLSInitDoesNotOverwriteExistingKey(t *testing.T) {
	directory := t.TempDir()
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(directory, "tls.key")
	if err := os.WriteFile(keyPath, []byte("existing-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{"tls", "init", "-dir", directory}, &stdout, &stderr); err == nil {
		t.Fatal("expected tls init to fail when output key already exists")
	}
	data, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "existing-key" {
		t.Fatal("existing TLS key was overwritten")
	}
}
