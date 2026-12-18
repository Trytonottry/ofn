// Package metadata defines signed metadata and durable local publication records.
package metadata

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Trytonottry/ofn/internal/codec"
	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/identity"
)

const (
	OutboxAnnouncement = "announcement"
	OutboxWithdrawal   = "withdrawal"
	MaxOutboxRecords   = 4096
	MaxOutboxBytes     = 32 << 20
)

var ErrInvalidOutboxRecord = errors.New("invalid metadata outbox record")

type OutboxRecord struct {
	Type           string                      `cbor:"type"`
	SignedMetadata []byte                      `cbor:"signed_metadata,omitempty"`
	Withdrawal     *control.MetadataWithdrawal `cbor:"withdrawal,omitempty"`
}

// CreateAnnouncementRecord signs an object and wraps it for durable publication.
func CreateAnnouncementRecord(object Object, privateKey ed25519.PrivateKey) (OutboxRecord, error) {
	encoded, err := Sign(object, privateKey)
	if err != nil {
		return OutboxRecord{}, err
	}
	return OutboxRecord{Type: OutboxAnnouncement, SignedMetadata: encoded}, nil
}

// CreateWithdrawalRecord signs a withdrawal and wraps it for durable publication.
func CreateWithdrawalRecord(domainID identity.DomainID, objectID string, revision uint64, privateKey ed25519.PrivateKey) (OutboxRecord, error) {
	signature, err := SignWithdrawal(domainID, objectID, revision, privateKey)
	if err != nil {
		return OutboxRecord{}, err
	}
	return OutboxRecord{
		Type:       OutboxWithdrawal,
		Withdrawal: &control.MetadataWithdrawal{ObjectID: objectID, Revision: revision, Signature: signature},
	}, nil
}

// WriteOutboxRecord writes one immutable record without replacing an existing revision.
func WriteOutboxRecord(directory, objectID string, revision uint64, record OutboxRecord) (string, error) {
	if !validIdentifier(objectID, MaxIdentifierSize) || revision == 0 {
		return "", ErrInvalidOutboxRecord
	}
	if err := validateOutboxRecord(record); err != nil {
		return "", err
	}
	switch record.Type {
	case OutboxAnnouncement:
		var signed signedObject
		if err := codec.Decode(record.SignedMetadata, &signed); err != nil ||
			signed.Object.ObjectID != objectID || signed.Object.Revision != revision {
			return "", ErrInvalidOutboxRecord
		}
	case OutboxWithdrawal:
		if record.Withdrawal.ObjectID != objectID || record.Withdrawal.Revision != revision {
			return "", ErrInvalidOutboxRecord
		}
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", fmt.Errorf("create metadata outbox: %w", err)
	}
	if err := validateOutboxDirectory(directory); err != nil {
		return "", err
	}
	suffix := "01-announcement"
	if record.Type == OutboxWithdrawal {
		suffix = "02-withdrawal"
	}
	name := fmt.Sprintf("%s-%020d-%s.cbor", hex.EncodeToString([]byte(objectID)), revision, suffix)
	path := filepath.Join(directory, name)
	encoded, err := codec.Encode(record)
	if err != nil {
		return "", fmt.Errorf("encode outbox record: %w", err)
	}
	file, err := os.CreateTemp(directory, ".ofn-outbox-*")
	if err != nil {
		return "", fmt.Errorf("create temporary outbox record: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return "", err
	}
	if _, err := file.Write(encoded); err != nil {
		_ = file.Close()
		return "", err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	// Linking publishes the complete file atomically and fails if the name exists.
	if err := os.Link(tempPath, path); err != nil {
		return "", fmt.Errorf("publish outbox record: %w", err)
	}
	if err := os.Remove(tempPath); err != nil {
		return "", fmt.Errorf("remove temporary outbox record: %w", err)
	}
	directoryFile, err := os.Open(directory)
	if err != nil {
		return "", err
	}
	defer directoryFile.Close()
	if err := directoryFile.Sync(); err != nil {
		return "", err
	}
	return path, nil
}

// ReadOutbox returns validated records in deterministic filename order.
func ReadOutbox(directory string) ([]OutboxRecord, error) {
	if strings.TrimSpace(directory) == "" {
		return nil, nil
	}
	if _, err := os.Lstat(directory); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("stat metadata outbox: %w", err)
	}
	if err := validateOutboxDirectory(directory); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("read metadata outbox: %w", err)
	}
	if len(entries) > MaxOutboxRecords {
		return nil, fmt.Errorf("%w: too many records", ErrInvalidOutboxRecord)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	records := make([]OutboxRecord, 0, len(entries))
	var totalSize int64
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".cbor" {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("stat outbox record %s: %w", entry.Name(), err)
		}
		totalSize += info.Size()
		if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > MaxObjectSize+4096 || totalSize > MaxOutboxBytes {
			return nil, fmt.Errorf("%w: invalid file %s", ErrInvalidOutboxRecord, entry.Name())
		}
		data, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read outbox record %s: %w", entry.Name(), err)
		}
		var record OutboxRecord
		if err := codec.Decode(data, &record); err != nil {
			return nil, fmt.Errorf("%w: decode %s: %v", ErrInvalidOutboxRecord, entry.Name(), err)
		}
		if err := validateOutboxRecord(record); err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrInvalidOutboxRecord, entry.Name(), err)
		}
		records = append(records, record)
	}
	return records, nil
}

func validateOutboxRecord(record OutboxRecord) error {
	switch record.Type {
	case OutboxAnnouncement:
		if len(record.SignedMetadata) == 0 || len(record.SignedMetadata) > MaxObjectSize || record.Withdrawal != nil {
			return ErrInvalidOutboxRecord
		}
	case OutboxWithdrawal:
		if len(record.SignedMetadata) != 0 || record.Withdrawal == nil ||
			!validIdentifier(record.Withdrawal.ObjectID, MaxIdentifierSize) ||
			record.Withdrawal.Revision == 0 || len(record.Withdrawal.Signature) != ed25519.SignatureSize {
			return ErrInvalidOutboxRecord
		}
	default:
		return ErrInvalidOutboxRecord
	}
	return nil
}

// OutboxRecordID returns a stable identifier for deduplicating sends within one session.
func OutboxRecordID(record OutboxRecord) ([sha256.Size]byte, error) {
	encoded, err := codec.Encode(record)
	if err != nil {
		return [sha256.Size]byte{}, fmt.Errorf("encode outbox record identity: %w", err)
	}
	return sha256.Sum256(encoded), nil
}

func validateOutboxDirectory(directory string) error {
	info, err := os.Lstat(directory)
	if err != nil {
		return fmt.Errorf("stat metadata outbox: %w", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o022 != 0 {
		return fmt.Errorf("%w: outbox must be a non-symlink directory not writable by group or others", ErrInvalidOutboxRecord)
	}
	return nil
}
