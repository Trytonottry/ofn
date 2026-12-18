package node

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Trytonottry/ofn/internal/identity"
)

func TestLoadConfig(t *testing.T) {
	directory := t.TempDir()
	localDomain, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	peerDomain, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	publicKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(directory, "tls.key")
	if err := os.WriteFile(keyPath, []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	publicPath := filepath.Join(directory, "peer.pub")
	if err := os.WriteFile(publicPath, publicKey, 0o644); err != nil {
		t.Fatal(err)
	}
	fingerprint := sha256.Sum256([]byte("peer SPKI"))
	config := Config{
		DomainID: localDomain.String(), ListenAddress: "127.0.0.1:9443",
		TLSCertificateFile: filepath.Join(directory, "tls.crt"), TLSPrivateKeyFile: keyPath,
		PeerDomainID: peerDomain.String(), PeerTLSSPKISHA256: hex.EncodeToString(fingerprint[:]),
		PeerMetadataPublicKey: publicPath, StateFile: filepath.Join(directory, "state.cbor"),
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(directory, "ofnd.json")
	if err := os.WriteFile(configPath, encoded, 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.LocalDomain != localDomain || loaded.PeerPin.DomainID != peerDomain {
		t.Fatal("loaded domain identities do not match configuration")
	}
	if string(loaded.PeerKey) != string(publicKey) {
		t.Fatal("loaded metadata public key does not match file")
	}
}

func TestLoadConfigRejectsPermissivePrivateKey(t *testing.T) {
	directory := t.TempDir()
	localDomain, _ := identity.NewDomainID()
	peerDomain, _ := identity.NewDomainID()
	publicKey, _, _ := ed25519.GenerateKey(rand.Reader)
	keyPath := filepath.Join(directory, "tls.key")
	if err := os.WriteFile(keyPath, []byte("private"), 0o644); err != nil {
		t.Fatal(err)
	}
	publicPath := filepath.Join(directory, "peer.pub")
	if err := os.WriteFile(publicPath, publicKey, 0o644); err != nil {
		t.Fatal(err)
	}
	fingerprint := sha256.Sum256([]byte("peer SPKI"))
	config := Config{
		DomainID: localDomain.String(), ListenAddress: "127.0.0.1:9443",
		TLSCertificateFile: filepath.Join(directory, "tls.crt"), TLSPrivateKeyFile: keyPath,
		PeerDomainID: peerDomain.String(), PeerTLSSPKISHA256: hex.EncodeToString(fingerprint[:]),
		PeerMetadataPublicKey: publicPath, StateFile: filepath.Join(directory, "state.cbor"),
	}
	encoded, _ := json.Marshal(config)
	configPath := filepath.Join(directory, "ofnd.json")
	if err := os.WriteFile(configPath, encoded, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(configPath); err == nil {
		t.Fatal("expected permissive TLS private-key permissions to be rejected")
	}
}
