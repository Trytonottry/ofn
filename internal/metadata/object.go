// Package metadata defines signed, time-bounded domain metadata objects.
package metadata

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/Trytonottry/ofn/internal/codec"
	"github.com/Trytonottry/ofn/internal/identity"
)

const (
	SchemaVersion     = "ofn.metadata.v1"
	MaxObjectSize     = 768 << 10
	MaxPayloadSize    = 700 << 10
	MaxIdentifierSize = 128
)

var (
	ErrInvalidObject    = errors.New("invalid metadata object")
	ErrInvalidSignature = errors.New("invalid metadata signature")
	ErrUntrustedDomain  = errors.New("metadata Domain ID does not match trusted domain")
	ErrUntrustedKey     = errors.New("metadata signing key is not trusted")
	ErrExpired          = errors.New("metadata object has expired")
	ErrIssuedInFuture   = errors.New("metadata object issue time is in the future")
)

type Object struct {
	Schema     string            `cbor:"schema"`
	DomainID   identity.DomainID `cbor:"domain_id"`
	KeyID      string            `cbor:"key_id"`
	ObjectID   string            `cbor:"object_id"`
	ObjectType string            `cbor:"object_type"`
	Revision   uint64            `cbor:"revision"`
	IssuedAt   int64             `cbor:"issued_at"`
	ExpiresAt  int64             `cbor:"expires_at"`
	Payload    []byte            `cbor:"payload"`
}

type signedObject struct {
	Object    Object `cbor:"object"`
	Signature []byte `cbor:"signature"`
}

// Sign validates and signs an object using the domain's Ed25519 metadata key.
func Sign(object Object, privateKey ed25519.PrivateKey) ([]byte, error) {
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, identity.ErrInvalidSigningKey
	}
	object.Schema = SchemaVersion
	publicKey := privateKey.Public().(ed25519.PublicKey)
	keyID, err := identity.SigningKeyID(publicKey)
	if err != nil {
		return nil, err
	}
	object.KeyID = keyID
	if err := validateObject(object); err != nil {
		return nil, err
	}
	payload, err := codec.Encode(object)
	if err != nil {
		return nil, fmt.Errorf("encode metadata object: %w", err)
	}
	signature, err := identity.SignMetadata(privateKey, payload)
	if err != nil {
		return nil, err
	}
	encoded, err := codec.Encode(signedObject{Object: object, Signature: signature})
	if err != nil {
		return nil, fmt.Errorf("encode signed metadata: %w", err)
	}
	if len(encoded) > MaxObjectSize {
		return nil, codec.ErrInputTooLarge
	}
	return encoded, nil
}

// Verify validates structure, trust binding, signature, and time validity.
// Revision rollback protection is intentionally handled by the state layer.
func Verify(encoded []byte, trustedDomain identity.DomainID, trustedKey ed25519.PublicKey, now time.Time, clockSkew time.Duration) (Object, error) {
	if len(encoded) == 0 || len(encoded) > MaxObjectSize {
		return Object{}, ErrInvalidObject
	}
	var signed signedObject
	if err := codec.Decode(encoded, &signed); err != nil {
		return Object{}, fmt.Errorf("%w: %v", ErrInvalidObject, err)
	}
	if err := validateObject(signed.Object); err != nil {
		return Object{}, err
	}
	if signed.Object.DomainID != trustedDomain || trustedDomain == (identity.DomainID{}) {
		return Object{}, ErrUntrustedDomain
	}
	keyID, err := identity.SigningKeyID(trustedKey)
	if err != nil {
		return Object{}, err
	}
	if signed.Object.KeyID != keyID {
		return Object{}, ErrUntrustedKey
	}
	payload, err := codec.Encode(signed.Object)
	if err != nil {
		return Object{}, fmt.Errorf("%w: %v", ErrInvalidObject, err)
	}
	if err := identity.VerifyMetadata(trustedKey, payload, signed.Signature); err != nil {
		return Object{}, fmt.Errorf("%w: %v", ErrInvalidSignature, err)
	}
	if clockSkew < 0 {
		return Object{}, ErrInvalidObject
	}
	nowUnix := now.Unix()
	if signed.Object.IssuedAt > nowUnix+int64(clockSkew/time.Second) {
		return Object{}, ErrIssuedInFuture
	}
	if signed.Object.ExpiresAt <= nowUnix {
		return Object{}, ErrExpired
	}
	return signed.Object, nil
}

func validateObject(object Object) error {
	if object.Schema != SchemaVersion ||
		object.DomainID == (identity.DomainID{}) ||
		!validIdentifier(object.KeyID, 64) ||
		!validIdentifier(object.ObjectID, MaxIdentifierSize) ||
		!validIdentifier(object.ObjectType, MaxIdentifierSize) ||
		object.Revision == 0 ||
		object.IssuedAt <= 0 ||
		object.ExpiresAt <= object.IssuedAt ||
		len(object.Payload) == 0 ||
		len(object.Payload) > MaxPayloadSize {
		return ErrInvalidObject
	}
	return nil
}

func validIdentifier(value string, max int) bool {
	if value == "" || len(value) > max {
		return false
	}
	for _, char := range value {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') ||
			char == '.' || char == '-' || char == '_' || char == '/') {
			return false
		}
	}
	return true
}
