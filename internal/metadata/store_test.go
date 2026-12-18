package metadata

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
)

func TestStorePersistsRevisionAndRejectsRollbackAfterRestart(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	path := filepath.Join(t.TempDir(), "state", "metadata.cbor")

	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	revisionTwo := testObject(domainID, now)
	revisionTwo.Revision = 2
	encodedTwo, err := Sign(revisionTwo, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyAnnouncement(encodedTwo, domainID, publicKey, now, 0); err != nil {
		t.Fatalf("apply revision 2: %v", err)
	}
	if err := store.ApplyAnnouncement(encodedTwo, domainID, publicKey, now, 0); err != nil {
		t.Fatalf("exact duplicate should be idempotent: %v", err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen state: %v", err)
	}
	revisionOne := testObject(domainID, now)
	encodedOne, err := Sign(revisionOne, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.ApplyAnnouncement(encodedOne, domainID, publicKey, now, 0); !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("rollback error = %v, want ErrStaleRevision", err)
	}

	entry, ok := reopened.Get(domainID, "domain-info")
	if !ok || entry.Revision != 2 || entry.Withdrawn {
		t.Fatalf("unexpected persisted entry: %+v, exists=%v", entry, ok)
	}
}

func TestStoreWithdrawalTombstoneSurvivesRestart(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	path := filepath.Join(t.TempDir(), "metadata.cbor")

	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	announcement, err := Sign(testObject(domainID, now), privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyAnnouncement(announcement, domainID, publicKey, now, 0); err != nil {
		t.Fatal(err)
	}
	signature, err := SignWithdrawal(domainID, "domain-info", 1, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyWithdrawal(domainID, "domain-info", 1, signature, publicKey); err != nil {
		t.Fatalf("apply withdrawal: %v", err)
	}
	if err := store.ApplyWithdrawal(domainID, "domain-info", 1, signature, publicKey); err != nil {
		t.Fatalf("duplicate withdrawal should be idempotent: %v", err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen state: %v", err)
	}
	if err := reopened.ApplyAnnouncement(announcement, domainID, publicKey, now, 0); !errors.Is(err, ErrObjectWithdrawn) {
		t.Fatalf("withdrawn revision replay error = %v, want ErrObjectWithdrawn", err)
	}
	entry, ok := reopened.Get(domainID, "domain-info")
	if !ok || !entry.Withdrawn || entry.Revision != 1 {
		t.Fatalf("withdrawal tombstone was not persisted: %+v, exists=%v", entry, ok)
	}

	revisionTwo := testObject(domainID, now)
	revisionTwo.Revision = 2
	newAnnouncement, err := Sign(revisionTwo, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.ApplyAnnouncement(newAnnouncement, domainID, publicKey, now, 0); err != nil {
		t.Fatalf("newer revision should supersede tombstone: %v", err)
	}
}

func TestStoreRejectsStaleAndInvalidWithdrawals(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	store, err := OpenStore(filepath.Join(t.TempDir(), "metadata.cbor"))
	if err != nil {
		t.Fatal(err)
	}

	revisionTwo := testObject(domainID, now)
	revisionTwo.Revision = 2
	encoded, err := Sign(revisionTwo, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyAnnouncement(encoded, domainID, publicKey, now, 0); err != nil {
		t.Fatal(err)
	}

	staleSignature, err := SignWithdrawal(domainID, "domain-info", 1, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyWithdrawal(domainID, "domain-info", 1, staleSignature, publicKey); !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("stale withdrawal error = %v, want ErrStaleRevision", err)
	}

	invalidSignature := append([]byte(nil), staleSignature...)
	invalidSignature[0] ^= 0xff
	if err := store.ApplyWithdrawal(domainID, "domain-info", 3, invalidSignature, publicKey); !errors.Is(err, ErrInvalidWithdrawal) {
		t.Fatalf("invalid signature error = %v, want ErrInvalidWithdrawal", err)
	}
}

func TestStoreRejectsConflictingSameRevision(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	store, err := OpenStore(filepath.Join(t.TempDir(), "metadata.cbor"))
	if err != nil {
		t.Fatal(err)
	}

	first, err := Sign(testObject(domainID, now), privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyAnnouncement(first, domainID, publicKey, now, 0); err != nil {
		t.Fatal(err)
	}
	conflictingObject := testObject(domainID, now)
	conflictingObject.Payload = []byte("different content at same revision")
	conflicting, err := Sign(conflictingObject, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyAnnouncement(conflicting, domainID, publicKey, now, 0); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("conflicting revision error = %v, want ErrRevisionConflict", err)
	}
}

func TestOpenStoreRejectsNonRegularAndCorruptState(t *testing.T) {
	dir := t.TempDir()
	if _, err := OpenStore(dir); !errors.Is(err, ErrStateCorrupt) {
		t.Fatalf("directory state error = %v, want ErrStateCorrupt", err)
	}

	path := filepath.Join(t.TempDir(), "metadata.cbor")
	if err := os.WriteFile(path, []byte("not cbor"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(path); !errors.Is(err, ErrStateCorrupt) {
		t.Fatalf("corrupt state error = %v, want ErrStateCorrupt", err)
	}
}

func TestStoreGetReturnsDefensiveCopy(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	store, err := OpenStore(filepath.Join(t.TempDir(), "metadata.cbor"))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := Sign(testObject(domainID, now), privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyAnnouncement(encoded, domainID, publicKey, now, 0); err != nil {
		t.Fatal(err)
	}

	entry, ok := store.Get(domainID, "domain-info")
	if !ok {
		t.Fatal("expected metadata entry")
	}
	entry.Encoded[0] ^= 0xff
	again, ok := store.Get(domainID, "domain-info")
	if !ok || string(again.Encoded) != string(encoded) {
		t.Fatal("mutating returned entry changed stored state")
	}
}
