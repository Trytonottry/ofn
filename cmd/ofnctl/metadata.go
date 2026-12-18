package main

import (
	"crypto/ed25519"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/metadata"
)

func runMetadata(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: ofnctl metadata <publish|withdraw> [options]")
	}
	switch args[0] {
	case "publish":
		return runMetadataPublish(args[1:], stdout, stderr)
	case "withdraw":
		return runMetadataWithdraw(args[1:], stdout, stderr)
	default:
		return fmt.Errorf("unknown metadata command %q", args[0])
	}
}

func metadataSigningInputs(domainPath, keyPath string) (identity.DomainID, ed25519.PrivateKey, error) {
	domainBytes, err := os.ReadFile(domainPath)
	if err != nil {
		return identity.DomainID{}, nil, fmt.Errorf("read Domain ID: %w", err)
	}
	domainID, err := identity.ParseDomainID(strings.TrimSpace(string(domainBytes)))
	if err != nil {
		return identity.DomainID{}, nil, fmt.Errorf("parse Domain ID: %w", err)
	}
	keyInfo, err := os.Lstat(keyPath)
	if err != nil {
		return identity.DomainID{}, nil, fmt.Errorf("stat metadata private key: %w", err)
	}
	if !keyInfo.Mode().IsRegular() || keyInfo.Mode().Perm()&0o077 != 0 {
		return identity.DomainID{}, nil, errors.New("metadata private key must be a regular file with mode 0600 or stricter")
	}
	keyBytes, err := os.ReadFile(keyPath)
	if err != nil {
		return identity.DomainID{}, nil, fmt.Errorf("read metadata private key: %w", err)
	}
	if len(keyBytes) != ed25519.PrivateKeySize {
		return identity.DomainID{}, nil, errors.New("metadata private key must contain exactly 64 raw Ed25519 bytes")
	}
	return domainID, ed25519.PrivateKey(keyBytes), nil
}

func runMetadataPublish(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("metadata publish", flag.ContinueOnError)
	flags.SetOutput(stderr)
	domainPath := flags.String("domain-id", "/etc/ofn/identity/domain-id", "local Domain ID file")
	keyPath := flags.String("key", "/etc/ofn/identity/metadata-signing.key", "local Ed25519 private key")
	objectID := flags.String("object-id", "", "metadata object identifier")
	objectType := flags.String("type", "domain", "metadata object type")
	revision := flags.Uint64("revision", 1, "monotonically increasing object revision")
	payloadPath := flags.String("payload", "", "file containing opaque metadata payload bytes")
	expiresIn := flags.Duration("expires-in", 24*time.Hour, "metadata validity duration")
	outbox := flags.String("outbox", "/var/lib/ofn/outbox", "durable daemon publication directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *objectID == "" || *payloadPath == "" || *revision == 0 || *expiresIn <= 0 {
		return errors.New("usage: ofnctl metadata publish -object-id ID -payload FILE [-revision N] [-type TYPE] [-expires-in 24h]")
	}
	domainID, privateKey, err := metadataSigningInputs(*domainPath, *keyPath)
	if err != nil {
		return err
	}
	payloadInfo, err := os.Stat(*payloadPath)
	if err != nil {
		return fmt.Errorf("stat metadata payload: %w", err)
	}
	if !payloadInfo.Mode().IsRegular() || payloadInfo.Size() <= 0 || payloadInfo.Size() > metadata.MaxPayloadSize {
		return fmt.Errorf("metadata payload must be a regular file between 1 byte and %d bytes", metadata.MaxPayloadSize)
	}
	payload, err := os.ReadFile(*payloadPath)
	if err != nil {
		return fmt.Errorf("read metadata payload: %w", err)
	}
	now := time.Now().UTC()
	record, err := metadata.CreateAnnouncementRecord(metadata.Object{
		DomainID: domainID, ObjectID: *objectID, ObjectType: *objectType,
		Revision: *revision, IssuedAt: now.Unix(), ExpiresAt: now.Add(*expiresIn).Unix(),
		Payload: payload,
	}, privateKey)
	if err != nil {
		return fmt.Errorf("sign metadata: %w", err)
	}
	path, err := metadata.WriteOutboxRecord(*outbox, *objectID, *revision, record)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Signed metadata queued for publication: %s\n", path)
	return nil
}

func runMetadataWithdraw(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("metadata withdraw", flag.ContinueOnError)
	flags.SetOutput(stderr)
	domainPath := flags.String("domain-id", "/etc/ofn/identity/domain-id", "local Domain ID file")
	keyPath := flags.String("key", "/etc/ofn/identity/metadata-signing.key", "local Ed25519 private key")
	objectID := flags.String("object-id", "", "metadata object identifier")
	revisionText := flags.String("revision", "", "revision to withdraw")
	outbox := flags.String("outbox", "/var/lib/ofn/outbox", "durable daemon publication directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *objectID == "" || *revisionText == "" {
		return errors.New("usage: ofnctl metadata withdraw -object-id ID -revision N")
	}
	revision, err := strconv.ParseUint(*revisionText, 10, 64)
	if err != nil || revision == 0 {
		return errors.New("revision must be a positive integer")
	}
	domainID, privateKey, err := metadataSigningInputs(*domainPath, *keyPath)
	if err != nil {
		return err
	}
	record, err := metadata.CreateWithdrawalRecord(domainID, *objectID, revision, privateKey)
	if err != nil {
		return fmt.Errorf("sign metadata withdrawal: %w", err)
	}
	path, err := metadata.WriteOutboxRecord(*outbox, *objectID, revision, record)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Signed metadata withdrawal queued for publication: %s\n", path)
	return nil
}
