package identity

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

const DomainIDSize = 32

var ErrInvalidDomainID = errors.New("invalid domain ID")

// DomainID is an opaque, stable identifier for an OFN domain.
type DomainID [DomainIDSize]byte

// NewDomainID creates a uniformly random 256-bit domain identifier.
func NewDomainID() (DomainID, error) {
	var id DomainID
	if _, err := rand.Read(id[:]); err != nil {
		return DomainID{}, err
	}
	return id, nil
}

// ParseDomainID parses a 64-character hexadecimal Domain ID.
func ParseDomainID(value string) (DomainID, error) {
	var id DomainID
	if len(value) != hex.EncodedLen(DomainIDSize) {
		return id, ErrInvalidDomainID
	}

	decoded, err := hex.DecodeString(value)
	if err != nil {
		return id, ErrInvalidDomainID
	}
	copy(id[:], decoded)
	return id, nil
}

// String returns the lowercase hexadecimal representation of the ID.
func (id DomainID) String() string {
	return hex.EncodeToString(id[:])
}
