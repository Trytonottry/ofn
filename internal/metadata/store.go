// Package metadata defines signed domain metadata and its persistent acceptance state.
package metadata

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Trytonottry/ofn/internal/codec"
	"github.com/Trytonottry/ofn/internal/identity"
)

const (
	stateVersion  = 1
	MaxStateSize  = 16 << 20
	MaxStateItems = 4096
)

var (
	ErrStaleRevision     = errors.New("metadata revision is stale")
	ErrRevisionConflict  = errors.New("metadata revision conflicts with accepted content")
	ErrObjectWithdrawn   = errors.New("metadata revision has been withdrawn")
	ErrStateCorrupt      = errors.New("metadata state file is corrupt")
	ErrInvalidWithdrawal = errors.New("invalid metadata withdrawal")
)

const withdrawalContext = "OFN-METADATA-WITHDRAWAL\x00v1\x00"

type Withdrawal struct {
	DomainID identity.DomainID `cbor:"domain_id"`
	ObjectID string            `cbor:"object_id"`
	Revision uint64            `cbor:"revision"`
}

type Entry struct {
	DomainID   identity.DomainID `cbor:"domain_id"`
	ObjectID   string            `cbor:"object_id"`
	ObjectType string            `cbor:"object_type"`
	Revision   uint64            `cbor:"revision"`
	ExpiresAt  int64             `cbor:"expires_at"`
	Withdrawn  bool              `cbor:"withdrawn"`
	Encoded    []byte            `cbor:"encoded,omitempty"`
}

type diskState struct {
	Version uint16  `cbor:"version"`
	Entries []Entry `cbor:"entries"`
}

// Store serializes all state transitions and commits them with an atomic rename.
// It is intended for one daemon process and does not coordinate multiple processes.
type Store struct {
	mu      sync.RWMutex
	path    string
	entries map[string]Entry
}

// OpenStore loads an existing state file or creates an empty in-memory store.
// The file is created on the first successful state transition.
func OpenStore(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("metadata state path is empty")
	}
	store := &Store{path: path, entries: make(map[string]Entry)}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("stat metadata state: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: state path is not a regular file", ErrStateCorrupt)
	}
	if info.Size() > MaxStateSize {
		return nil, fmt.Errorf("%w: state file exceeds size limit", ErrStateCorrupt)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read metadata state: %w", err)
	}
	var disk diskState
	if err := codec.Decode(data, &disk); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrStateCorrupt, err)
	}
	if disk.Version != stateVersion || len(disk.Entries) > MaxStateItems {
		return nil, fmt.Errorf("%w: unsupported version or too many entries", ErrStateCorrupt)
	}
	for _, entry := range disk.Entries {
		if err := validateEntry(entry); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrStateCorrupt, err)
		}
		key := stateKey(entry.DomainID, entry.ObjectID)
		if _, exists := store.entries[key]; exists {
			return nil, fmt.Errorf("%w: duplicate object entry", ErrStateCorrupt)
		}
		store.entries[key] = cloneEntry(entry)
	}
	return store, nil
}

// ApplyAnnouncement verifies the signed object before atomically advancing its
// revision. An exact duplicate is idempotent; a conflicting or older revision
// is rejected. Expired objects are never accepted.
func (s *Store) ApplyAnnouncement(encoded []byte, trustedDomain identity.DomainID, trustedKey ed25519.PublicKey, now time.Time, clockSkew time.Duration) error {
	object, err := Verify(encoded, trustedDomain, trustedKey, now, clockSkew)
	if err != nil {
		return err
	}
	entry := Entry{
		DomainID: object.DomainID, ObjectID: object.ObjectID,
		ObjectType: object.ObjectType, Revision: object.Revision,
		ExpiresAt: object.ExpiresAt, Encoded: append([]byte(nil), encoded...),
	}
	if err := validateEntry(entry); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := stateKey(entry.DomainID, entry.ObjectID)
	current, exists := s.entries[key]
	if exists {
		switch {
		case entry.Revision < current.Revision:
			return ErrStaleRevision
		case entry.Revision == current.Revision && current.Withdrawn:
			return ErrObjectWithdrawn
		case entry.Revision == current.Revision && bytes.Equal(entry.Encoded, current.Encoded):
			return nil
		case entry.Revision == current.Revision:
			return ErrRevisionConflict
		}
	}
	return s.commitLocked(key, entry)
}

// SignWithdrawal creates the Ed25519 signature carried by a control-plane
// MetadataWithdrawal. The signature is domain-separated from metadata objects.
func SignWithdrawal(domainID identity.DomainID, objectID string, revision uint64, privateKey ed25519.PrivateKey) ([]byte, error) {
	if domainID == (identity.DomainID{}) || !validIdentifier(objectID, MaxIdentifierSize) ||
		revision == 0 || len(privateKey) != ed25519.PrivateKeySize {
		return nil, ErrInvalidWithdrawal
	}
	payload, err := codec.Encode(Withdrawal{DomainID: domainID, ObjectID: objectID, Revision: revision})
	if err != nil {
		return nil, fmt.Errorf("encode metadata withdrawal: %w", err)
	}
	message := append([]byte(withdrawalContext), payload...)
	return ed25519.Sign(privateKey, message), nil
}

// ApplyWithdrawal verifies an authenticated withdrawal and persists a tombstone.
// A withdrawal at the current revision is valid; older revisions cannot change state.
func (s *Store) ApplyWithdrawal(domainID identity.DomainID, objectID string, revision uint64, signature []byte, trustedKey ed25519.PublicKey) error {
	if domainID == (identity.DomainID{}) || !validIdentifier(objectID, MaxIdentifierSize) ||
		revision == 0 || len(signature) != ed25519.SignatureSize ||
		len(trustedKey) != ed25519.PublicKeySize {
		return ErrInvalidWithdrawal
	}
	payload, err := codec.Encode(Withdrawal{DomainID: domainID, ObjectID: objectID, Revision: revision})
	if err != nil {
		return fmt.Errorf("encode metadata withdrawal: %w", err)
	}
	message := append([]byte(withdrawalContext), payload...)
	if !ed25519.Verify(trustedKey, message, signature) {
		return ErrInvalidWithdrawal
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := stateKey(domainID, objectID)
	current, exists := s.entries[key]
	if exists {
		if revision < current.Revision {
			return ErrStaleRevision
		}
		if revision == current.Revision && current.Withdrawn {
			return nil
		}
	}
	entry := Entry{DomainID: domainID, ObjectID: objectID, Revision: revision, Withdrawn: true}
	return s.commitLocked(key, entry)
}

// Get returns a defensive copy of the current object state, including tombstones.
// Expiry is preserved in state to prevent older revisions being replayed later.
func (s *Store) Get(domainID identity.DomainID, objectID string) (Entry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[stateKey(domainID, objectID)]
	if !ok {
		return Entry{}, false
	}
	return cloneEntry(entry), true
}

func (s *Store) commitLocked(key string, entry Entry) error {
	if _, exists := s.entries[key]; !exists && len(s.entries) >= MaxStateItems {
		return fmt.Errorf("%w: maximum number of metadata objects reached", ErrInvalidObject)
	}
	next := make(map[string]Entry, len(s.entries)+1)
	for existingKey, existing := range s.entries {
		next[existingKey] = existing
	}
	next[key] = cloneEntry(entry)

	entries := make([]Entry, 0, len(next))
	for _, value := range next {
		entries = append(entries, value)
	}
	sort.Slice(entries, func(i, j int) bool {
		return stateKey(entries[i].DomainID, entries[i].ObjectID) < stateKey(entries[j].DomainID, entries[j].ObjectID)
	})
	encoded, err := codec.Encode(diskState{Version: stateVersion, Entries: entries})
	if err != nil {
		return fmt.Errorf("encode metadata state: %w", err)
	}
	if len(encoded) > MaxStateSize {
		return fmt.Errorf("%w: metadata state exceeds size limit", ErrInvalidObject)
	}
	if err := atomicWriteFile(s.path, encoded); err != nil {
		return fmt.Errorf("persist metadata state: %w", err)
	}
	s.entries = next
	return nil
}

func atomicWriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		return err
	}
	directory, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}

func validateEntry(entry Entry) error {
	if entry.DomainID == (identity.DomainID{}) || !validIdentifier(entry.ObjectID, MaxIdentifierSize) ||
		entry.Revision == 0 {
		return ErrInvalidObject
	}
	if entry.Withdrawn {
		if len(entry.Encoded) != 0 {
			return ErrInvalidObject
		}
		return nil
	}
	if !validIdentifier(entry.ObjectType, MaxIdentifierSize) || entry.ExpiresAt <= 0 ||
		len(entry.Encoded) == 0 || len(entry.Encoded) > MaxObjectSize {
		return ErrInvalidObject
	}
	return nil
}

func stateKey(domainID identity.DomainID, objectID string) string {
	return hex.EncodeToString(domainID[:]) + ":" + objectID
}

func cloneEntry(entry Entry) Entry {
	entry.Encoded = append([]byte(nil), entry.Encoded...)
	return entry
}
