package identity

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

const metadataSignatureContext = "OFN-METADATA\x00v1\x00"

var (
	ErrInvalidSigningKey = errors.New("invalid Ed25519 signing key")
	ErrInvalidPublicKey  = errors.New("invalid Ed25519 public key")
	ErrInvalidSignature  = errors.New("invalid metadata signature")
)

// GenerateSigningKey creates an Ed25519 key pair for domain metadata signing.
func GenerateSigningKey() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, nil, err
	}
	return publicKey, privateKey, nil
}

// SigningKeyID returns the SHA-256 identifier of an Ed25519 public key.
func SigningKeyID(publicKey ed25519.PublicKey) (string, error) {
	if len(publicKey) != ed25519.PublicKeySize {
		return "", ErrInvalidPublicKey
	}
	sum := sha256.Sum256(publicKey)
	return hex.EncodeToString(sum[:]), nil
}

// SignMetadata signs the exact payload bytes with an OFN metadata domain separator.
// The caller is responsible for supplying the deterministic encoded payload.
func SignMetadata(privateKey ed25519.PrivateKey, payload []byte) ([]byte, error) {
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, ErrInvalidSigningKey
	}
	message := make([]byte, 0, len(metadataSignatureContext)+len(payload))
	message = append(message, metadataSignatureContext...)
	message = append(message, payload...)
	return ed25519.Sign(privateKey, message), nil
}

// VerifyMetadata verifies a signature over the exact payload bytes.
func VerifyMetadata(publicKey ed25519.PublicKey, payload, signature []byte) error {
	if len(publicKey) != ed25519.PublicKeySize {
		return ErrInvalidPublicKey
	}
	if len(signature) != ed25519.SignatureSize {
		return ErrInvalidSignature
	}
	message := make([]byte, 0, len(metadataSignatureContext)+len(payload))
	message = append(message, metadataSignatureContext...)
	message = append(message, payload...)
	if !ed25519.Verify(publicKey, message, signature) {
		return ErrInvalidSignature
	}
	return nil
}
