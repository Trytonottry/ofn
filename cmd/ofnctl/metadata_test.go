package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/metadata"
)

func TestMetadataPublishQueuesSignedAnnouncement(t *testing.T) {
	directory := t.TempDir()
	domainID, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	domainPath := filepath.Join(directory, "domain-id")
	keyPath := filepath.Join(directory, "metadata.key")
	payloadPath := filepath.Join(directory, "payload.bin")
	outbox := filepath.Join(directory, "outbox")
	if err := os.WriteFile(domainPath, []byte(domainID.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, privateKey, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(payloadPath, []byte("example domain metadata"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	err = runMetadataPublish([]string{
		"-domain-id", domainPath, "-key", keyPath, "-object-id", "domain-info",
		"-type", "domain", "-revision", "4", "-payload", payloadPath, "-outbox", outbox,
	}, &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("publish command failed: %v", err)
	}
	if !strings.Contains(stdout.String(), "queued for publication") {
		t.Fatalf("unexpected command output: %s", stdout.String())
	}
	records, err := metadata.ReadOutbox(outbox)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Type != metadata.OutboxAnnouncement {
		t.Fatalf("unexpected outbox records: %+v", records)
	}
	object, err := metadata.Verify(records[0].SignedMetadata, domainID, publicKey, time.Now(), 0)
	if err != nil {
		t.Fatalf("published metadata signature did not verify: %v", err)
	}
	if object.ObjectID != "domain-info" || object.Revision != 4 {
		t.Fatalf("unexpected signed metadata: %+v", object)
	}
}

func TestMetadataWithdrawQueuesSignedWithdrawal(t *testing.T) {
	directory := t.TempDir()
	domainID, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	domainPath := filepath.Join(directory, "domain-id")
	keyPath := filepath.Join(directory, "metadata.key")
	outbox := filepath.Join(directory, "outbox")
	if err := os.WriteFile(domainPath, []byte(domainID.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, privateKey, 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	err = runMetadataWithdraw([]string{
		"-domain-id", domainPath, "-key", keyPath, "-object-id", "service-a",
		"-revision", "9", "-outbox", outbox,
	}, &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("withdraw command failed: %v", err)
	}
	records, err := metadata.ReadOutbox(outbox)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Type != metadata.OutboxWithdrawal ||
		records[0].Withdrawal.ObjectID != "service-a" || records[0].Withdrawal.Revision != 9 {
		t.Fatalf("unexpected withdrawal outbox record: %+v", records)
	}
}
