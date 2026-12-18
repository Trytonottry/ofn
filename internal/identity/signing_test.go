package identity

import (
	"crypto/ed25519"
	"errors"
	"testing"
)

func TestMetadataSignatureRoundTrip(t *testing.T) {
	publicKey, privateKey, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey() error = %v", err)
	}

	payload := []byte("deterministic metadata payload")
	signature, err := SignMetadata(privateKey, payload)
	if err != nil {
		t.Fatalf("SignMetadata() error = %v", err)
	}
	if err := VerifyMetadata(publicKey, payload, signature); err != nil {
		t.Fatalf("VerifyMetadata() error = %v", err)
	}

	modified := append([]byte(nil), payload...)
	modified[0] ^= 0xff
	if err := VerifyMetadata(publicKey, modified, signature); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("VerifyMetadata() error = %v, want ErrInvalidSignature", err)
	}
}

func TestMetadataSignatureUsesDomainSeparation(t *testing.T) {
	publicKey, privateKey, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey() error = %v", err)
	}

	payload := []byte("payload")
	signature, err := SignMetadata(privateKey, payload)
	if err != nil {
		t.Fatalf("SignMetadata() error = %v", err)
	}

	otherContext := append([]byte("OTHER-CONTEXT\x00"), payload...)
	if ed25519.Verify(publicKey, otherContext, signature) {
		t.Fatal("metadata signature verified under an unrelated context")
	}
}

func TestSigningKeyID(t *testing.T) {
	publicKey, _, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey() error = %v", err)
	}

	first, err := SigningKeyID(publicKey)
	if err != nil {
		t.Fatalf("SigningKeyID() error = %v", err)
	}
	second, err := SigningKeyID(publicKey)
	if err != nil {
		t.Fatalf("SigningKeyID() error = %v", err)
	}
	if first != second {
		t.Fatal("key identifier is not stable")
	}
	if len(first) != 64 {
		t.Fatalf("key identifier length = %d, want 64", len(first))
	}
}
