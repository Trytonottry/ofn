package node

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/transport"
)

const (
	DefaultHandshakeTimeoutSeconds = 10
	DefaultReadTimeoutSeconds      = 30
	DefaultWriteTimeoutSeconds     = 10
)

type Config struct {
	DomainID              string `json:"domain_id"`
	ListenAddress         string `json:"listen_address,omitempty"`
	ConnectAddress        string `json:"connect_address,omitempty"`
	TLSCertificateFile    string `json:"tls_certificate_file"`
	TLSPrivateKeyFile     string `json:"tls_private_key_file"`
	PeerDomainID          string `json:"peer_domain_id"`
	PeerTLSSPKISHA256     string `json:"peer_tls_spki_sha256"`
	PeerMetadataPublicKey string `json:"peer_metadata_public_key_file"`
	StateFile             string `json:"state_file"`
	OutboxDirectory       string `json:"outbox_directory,omitempty"`
	Implementation        string `json:"implementation,omitempty"`
}

type LoadedConfig struct {
	Config
	LocalDomain identity.DomainID
	PeerPin     transport.PeerPin
	PeerKey     ed25519.PublicKey
}

func LoadConfig(path string) (LoadedConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return LoadedConfig{}, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(io.LimitReader(file, 1<<20))
	decoder.DisallowUnknownFields()
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return LoadedConfig{}, fmt.Errorf("decode config: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return LoadedConfig{}, errors.New("config contains multiple JSON values")
		}
		return LoadedConfig{}, fmt.Errorf("check config trailer: %w", err)
	}

	if strings.TrimSpace(config.DomainID) == "" || strings.TrimSpace(config.PeerDomainID) == "" ||
		strings.TrimSpace(config.PeerTLSSPKISHA256) == "" ||
		strings.TrimSpace(config.TLSCertificateFile) == "" ||
		strings.TrimSpace(config.TLSPrivateKeyFile) == "" ||
		strings.TrimSpace(config.PeerMetadataPublicKey) == "" ||
		strings.TrimSpace(config.StateFile) == "" ||
		(config.ListenAddress == "" && config.ConnectAddress == "") {
		return LoadedConfig{}, errors.New("config is missing a required field or transport address")
	}

	localDomain, err := identity.ParseDomainID(config.DomainID)
	if err != nil {
		return LoadedConfig{}, fmt.Errorf("parse local Domain ID: %w", err)
	}
	peerDomain, err := identity.ParseDomainID(config.PeerDomainID)
	if err != nil {
		return LoadedConfig{}, fmt.Errorf("parse peer Domain ID: %w", err)
	}
	fingerprint, err := hex.DecodeString(config.PeerTLSSPKISHA256)
	if err != nil || len(fingerprint) != sha256.Size {
		return LoadedConfig{}, errors.New("peer_tls_spki_sha256 must be 64 hexadecimal characters")
	}
	var pin transport.PeerPin
	pin.DomainID = peerDomain
	copy(pin.SPKISHA256[:], fingerprint)
	if pin.SPKISHA256 == ([sha256.Size]byte{}) {
		return LoadedConfig{}, errors.New("peer TLS SPKI fingerprint must not be zero")
	}

	keyInfo, err := os.Lstat(config.TLSPrivateKeyFile)
	if err != nil {
		return LoadedConfig{}, fmt.Errorf("stat TLS private key: %w", err)
	}
	if !keyInfo.Mode().IsRegular() || keyInfo.Mode().Perm()&0o077 != 0 {
		return LoadedConfig{}, errors.New("TLS private key must be a regular file with mode 0600 or stricter")
	}
	keyData, err := os.ReadFile(config.PeerMetadataPublicKey)
	if err != nil {
		return LoadedConfig{}, fmt.Errorf("read peer metadata public key: %w", err)
	}
	if len(keyData) != ed25519.PublicKeySize {
		return LoadedConfig{}, errors.New("peer metadata public key file must contain exactly 32 raw Ed25519 bytes")
	}

	return LoadedConfig{Config: config, LocalDomain: localDomain, PeerPin: pin, PeerKey: ed25519.PublicKey(keyData)}, nil
}
