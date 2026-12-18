package metadata

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/codec"
	"github.com/Trytonottry/ofn/internal/identity"
)

func TestSignAndVerifyMetadata(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	encoded, err := Sign(testObject(domainID, now), privateKey)
	if err != nil {
		t.Fatal(err)
	}

	got, err := Verify(encoded, domainID, publicKey, now, 30*time.Second)
	if err != nil {
		t.Fatalf("verify signed metadata: %v", err)
	}
	if got.ObjectID != "domain-info" || got.Revision != 1 || string(got.Payload) != "domain payload" {
		t.Fatalf("verified object has unexpected values: %+v", got)
	}
}

func TestVerifyRejectsModifiedPayload(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	encoded, err := Sign(testObject(domainID, now), privateKey)
	if err != nil {
		t.Fatal(err)
	}
	var signed signedObject
	if err := codec.Decode(encoded, &signed); err != nil {
		t.Fatal(err)
	}
	signed.Object.Payload[0] ^= 0xff
	modified, err := codec.Encode(signed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(modified, domainID, publicKey, now, 0); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("modified payload error = %v, want ErrInvalidSignature", err)
	}
}

func TestVerifyRejectsUntrustedDomainAndKey(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	otherPublicKey, _, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	encoded, err := Sign(testObject(domainID, now), privateKey)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := Verify(encoded, newTestDomain(t), publicKey, now, 0); !errors.Is(err, ErrUntrustedDomain) {
		t.Fatalf("wrong domain error = %v, want ErrUntrustedDomain", err)
	}
	if _, err := Verify(encoded, domainID, otherPublicKey, now, 0); !errors.Is(err, ErrUntrustedKey) {
		t.Fatalf("wrong key error = %v, want ErrUntrustedKey", err)
	}
}

func TestVerifyRejectsExpiredAndFutureMetadata(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)

	expired := testObject(domainID, now.Add(-2*time.Hour))
	expired.ExpiresAt = now.Add(-time.Hour).Unix()
	expiredBytes, err := Sign(expired, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(expiredBytes, domainID, publicKey, now, 0); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired metadata error = %v, want ErrExpired", err)
	}

	future := testObject(domainID, now.Add(time.Hour))
	futureBytes, err := Sign(future, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(futureBytes, domainID, publicKey, now, 0); !errors.Is(err, ErrIssuedInFuture) {
		t.Fatalf("future metadata error = %v, want ErrIssuedInFuture", err)
	}
	if _, err := Verify(futureBytes, domainID, publicKey, now, 2*time.Hour); err != nil {
		t.Fatalf("metadata within configured clock skew was rejected: %v", err)
	}
}

func TestSignRejectsInvalidMetadata(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	object := testObject(newTestDomain(t), time.Now())
	object.Revision = 0
	if _, err := Sign(object, privateKey); !errors.Is(err, ErrInvalidObject) {
		t.Fatalf("invalid object error = %v, want ErrInvalidObject", err)
	}
}

func testObject(domainID identity.DomainID, issuedAt time.Time) Object {
	return Object{
		DomainID:   domainID,
		ObjectID:   "domain-info",
		ObjectType: "domain",
		Revision:   1,
		IssuedAt:   issuedAt.Unix(),
		ExpiresAt:  issuedAt.Add(time.Hour).Unix(),
		Payload:    []byte("domain payload"),
	}
}

func newTestDomain(t *testing.T) identity.DomainID {
	t.Helper()
	domainID, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	return domainID
}
