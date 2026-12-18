package metadata

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/identity"
)

var ErrUnsupportedControlPayload = errors.New("unsupported metadata control payload")

// ApplyControlPayload applies a decoded control-plane metadata payload to the
// persistent store. The caller must pass the Domain ID authenticated by the
// established TLS/session layer and the signing key pinned in local peer config.
func (s *Store) ApplyControlPayload(domainID identity.DomainID, payload any, trustedKey ed25519.PublicKey, now time.Time, clockSkew time.Duration) error {
	switch value := payload.(type) {
	case control.MetadataAnnouncement:
		return s.ApplyAnnouncement(value.SignedMetadata, domainID, trustedKey, now, clockSkew)
	case *control.MetadataAnnouncement:
		if value == nil {
			return ErrUnsupportedControlPayload
		}
		return s.ApplyAnnouncement(value.SignedMetadata, domainID, trustedKey, now, clockSkew)
	case control.MetadataWithdrawal:
		return s.ApplyWithdrawal(domainID, value.ObjectID, value.Revision, value.Signature, trustedKey)
	case *control.MetadataWithdrawal:
		if value == nil {
			return ErrUnsupportedControlPayload
		}
		return s.ApplyWithdrawal(domainID, value.ObjectID, value.Revision, value.Signature, trustedKey)
	default:
		return fmt.Errorf("%w: %T", ErrUnsupportedControlPayload, payload)
	}
}
