package metadata

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
)

func TestOutboxRecordsAreReadInAnnouncementThenWithdrawalOrder(t *testing.T) {
	domainID := newTestDomain(t)
	_, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(t.TempDir(), "outbox")
	now := time.Now().UTC()
	announcement, err := CreateAnnouncementRecord(Object{
		DomainID: domainID, ObjectID: "service-a", ObjectType: "service",
		Revision: 7, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(),
		Payload: []byte("service metadata"),
	}, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	withdrawal, err := CreateWithdrawalRecord(domainID, "service-a", 7, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteOutboxRecord(directory, "service-a", 7, withdrawal); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteOutboxRecord(directory, "service-a", 7, announcement); err != nil {
		t.Fatal(err)
	}
	records, err := ReadOutbox(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].Type != OutboxAnnouncement || records[1].Type != OutboxWithdrawal {
		t.Fatalf("unexpected outbox order: %+v", records)
	}
}

func TestWriteOutboxRecordDoesNotOverwrite(t *testing.T) {
	domainID := newTestDomain(t)
	_, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	record, err := CreateAnnouncementRecord(Object{
		DomainID: domainID, ObjectID: "domain-info", ObjectType: "domain",
		Revision: 1, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(),
		Payload: []byte("domain"),
	}, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if _, err := WriteOutboxRecord(directory, "domain-info", 1, record); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteOutboxRecord(directory, "domain-info", 1, record); err == nil {
		t.Fatal("expected duplicate outbox record to be rejected")
	}
}

func TestOutboxObjectIDCannotEscapeDirectory(t *testing.T) {
	domainID := newTestDomain(t)
	_, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	record, err := CreateAnnouncementRecord(Object{
		DomainID: domainID, ObjectID: "../outside", ObjectType: "domain",
		Revision: 1, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(),
		Payload: []byte("domain"),
	}, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	path, err := WriteOutboxRecord(directory, "../outside", 1, record)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != directory {
		t.Fatalf("outbox record escaped its directory: %s", path)
	}
}

func TestWriteOutboxRecordRejectsFilenameIdentityMismatch(t *testing.T) {
	domainID := newTestDomain(t)
	_, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	record, err := CreateAnnouncementRecord(Object{
		DomainID: domainID, ObjectID: "actual-id", ObjectType: "domain",
		Revision: 4, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(),
		Payload: []byte("domain"),
	}, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteOutboxRecord(t.TempDir(), "different-id", 4, record); err == nil {
		t.Fatal("expected mismatched outbox identity to be rejected")
	}
}

func TestReadOutboxEnforcesTotalSizeLimit(t *testing.T) {
	directory := t.TempDir()
	for i := 0; i < 44; i++ {
		path := filepath.Join(directory, fmt.Sprintf("record-%02d.cbor", i))
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Truncate(MaxObjectSize); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ReadOutbox(directory); err == nil {
		t.Fatal("expected total outbox size limit to be enforced")
	}
}

func TestReadOutboxRejectsPermissiveDirectory(t *testing.T) {
	directory := t.TempDir()
	if err := os.Chmod(directory, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadOutbox(directory); err == nil {
		t.Fatal("expected group/world-writable outbox directory to be rejected")
	}
}

func TestReadOutboxRejectsCorruptRecord(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "bad.cbor"), []byte("not cbor"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadOutbox(directory); err == nil {
		t.Fatal("expected corrupt outbox record to be rejected")
	}
}

func TestCreateAnnouncementRecordUsesSigningKey(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	record, err := CreateAnnouncementRecord(Object{
		DomainID: domainID, ObjectID: "domain-info", ObjectType: "domain",
		Revision: 1, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(),
		Payload: []byte("domain"),
	}, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(record.SignedMetadata, domainID, publicKey, now, 0); err != nil {
		t.Fatalf("signed outbox metadata did not verify: %v", err)
	}
}
