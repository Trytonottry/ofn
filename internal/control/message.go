// Package control defines the typed OFN control-plane message envelope and payloads.
package control

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"

	"github.com/Trytonottry/ofn/internal/codec"
	"github.com/Trytonottry/ofn/internal/identity"
)

const (
	ProtocolFamily         = "ofn.control"
	ProtocolVersion uint16 = 1

	MaxCapabilities        = 64
	MaxCapabilityIDSize    = 128
	MaxImplementationSize  = 128
	MaxDiagnosticSize      = 512
	MaxSignedMetadataSize  = 768 << 10
)

type MessageType string

const (
	MessageGreeting             MessageType = "greeting"
	MessageMetadataAnnouncement MessageType = "metadata_announcement"
	MessageMetadataWithdrawal   MessageType = "metadata_withdrawal"
	MessageHeartbeat            MessageType = "heartbeat"
	MessageError                MessageType = "error"
	MessageClose                MessageType = "close"
)

var (
	ErrInvalidSessionEpoch = errors.New("invalid session epoch")
	ErrInvalidSequence     = errors.New("sequence number must be greater than zero")
	ErrUnknownMessageType  = errors.New("unknown control message type")
	ErrInvalidMessage      = errors.New("invalid control message")
)

type SessionEpoch [16]byte

// NewSessionEpoch creates a cryptographically random session identifier.
func NewSessionEpoch() (SessionEpoch, error) {
	var epoch SessionEpoch
	if _, err := rand.Read(epoch[:]); err != nil {
		return SessionEpoch{}, fmt.Errorf("generate session epoch: %w", err)
	}
	return epoch, nil
}

func (e SessionEpoch) IsZero() bool {
	var zero SessionEpoch
	return e == zero
}

type Capability struct {
	ID        string `cbor:"id"`
	Mandatory bool   `cbor:"mandatory"`
}

// Greeting advertises protocol compatibility and supported capabilities.
// The sender Domain ID must independently match the authenticated channel identity.
type Greeting struct {
	ProtocolFamily string            `cbor:"protocol_family"`
	MinVersion     uint16            `cbor:"min_version"`
	MaxVersion     uint16            `cbor:"max_version"`
	DomainID       identity.DomainID `cbor:"domain_id"`
	Capabilities   []Capability      `cbor:"capabilities"`
	Implementation string            `cbor:"implementation,omitempty"`
}

type MetadataAnnouncement struct {
	// SignedMetadata is an RFC-0001 signed metadata object encoded as deterministic CBOR.
	SignedMetadata []byte `cbor:"signed_metadata"`
}

type MetadataWithdrawal struct {
	ObjectID  string `cbor:"object_id"`
	Revision  uint64 `cbor:"revision"`
	Signature []byte `cbor:"signature"`
}

type Heartbeat struct{}

type ErrorCode string

const (
	ErrorUnsupportedVersion    ErrorCode = "unsupported_version"
	ErrorCapabilityUnavailable ErrorCode = "capability_unavailable"
	ErrorIdentityMismatch      ErrorCode = "identity_mismatch"
	ErrorPeeringDenied         ErrorCode = "peering_denied"
	ErrorInvalidMetadata       ErrorCode = "invalid_metadata"
	ErrorStaleMessage          ErrorCode = "stale_or_replayed"
	ErrorMalformedMessage      ErrorCode = "malformed_message"
	ErrorResourceLimit          ErrorCode = "resource_limit"
	ErrorInternal               ErrorCode = "internal"
)

type ProtocolError struct {
	Code   ErrorCode `cbor:"code"`
	Detail string    `cbor:"detail,omitempty"`
}

type CloseReason string

const (
	CloseNormal        CloseReason = "normal"
	CloseShutdown      CloseReason = "shutdown"
	CloseProtocolError CloseReason = "protocol_error"
	ClosePolicy        CloseReason = "policy"
)

type SessionClose struct {
	Reason CloseReason `cbor:"reason"`
}

type envelope struct {
	Version      uint16       `cbor:"version"`
	Type         MessageType  `cbor:"type"`
	SessionEpoch SessionEpoch `cbor:"session_epoch"`
	Sequence     uint64       `cbor:"sequence"`
	Payload      []byte       `cbor:"payload"`
}

// EncodeMessage encodes one typed control message in the OFN envelope.
func EncodeMessage(epoch SessionEpoch, sequence uint64, payload any) ([]byte, error) {
	if epoch.IsZero() {
		return nil, ErrInvalidSessionEpoch
	}
	if sequence == 0 {
		return nil, ErrInvalidSequence
	}

	messageType, err := typeOf(payload)
	if err != nil {
		return nil, err
	}
	if err := validatePayload(payload); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
	}
	encodedPayload, err := codec.Encode(payload)
	if err != nil {
		return nil, fmt.Errorf("encode %s payload: %w", messageType, err)
	}

	return codec.Encode(envelope{
		Version: ProtocolVersion, Type: messageType,
		SessionEpoch: epoch, Sequence: sequence, Payload: encodedPayload,
	})
}

// DecodeMessage validates the envelope and returns its concrete typed payload.
func DecodeMessage(data []byte) (SessionEpoch, uint64, any, error) {
	var message envelope
	if err := codec.Decode(data, &message); err != nil {
		return SessionEpoch{}, 0, nil, fmt.Errorf("decode control envelope: %w", err)
	}
	if message.Version != ProtocolVersion {
		return SessionEpoch{}, 0, nil, fmt.Errorf("%w: unsupported envelope version %d", ErrInvalidMessage, message.Version)
	}
	if message.SessionEpoch.IsZero() {
		return SessionEpoch{}, 0, nil, ErrInvalidSessionEpoch
	}
	if message.Sequence == 0 {
		return SessionEpoch{}, 0, nil, ErrInvalidSequence
	}
	if len(message.Payload) == 0 {
		return SessionEpoch{}, 0, nil, fmt.Errorf("%w: empty payload", ErrInvalidMessage)
	}

	payload, err := newPayload(message.Type)
	if err != nil {
		return SessionEpoch{}, 0, nil, err
	}
	if err := codec.Decode(message.Payload, payload); err != nil {
		return SessionEpoch{}, 0, nil, fmt.Errorf("decode %s payload: %w", message.Type, err)
	}
	if err := validatePayload(payload); err != nil {
		return SessionEpoch{}, 0, nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
	}
	return message.SessionEpoch, message.Sequence, payload, nil
}

func typeOf(payload any) (MessageType, error) {
	switch payload.(type) {
	case Greeting, *Greeting:
		return MessageGreeting, nil
	case MetadataAnnouncement, *MetadataAnnouncement:
		return MessageMetadataAnnouncement, nil
	case MetadataWithdrawal, *MetadataWithdrawal:
		return MessageMetadataWithdrawal, nil
	case Heartbeat, *Heartbeat:
		return MessageHeartbeat, nil
	case ProtocolError, *ProtocolError:
		return MessageError, nil
	case SessionClose, *SessionClose:
		return MessageClose, nil
	default:
		return "", ErrUnknownMessageType
	}
}

func newPayload(messageType MessageType) (any, error) {
	switch messageType {
	case MessageGreeting:
		return &Greeting{}, nil
	case MessageMetadataAnnouncement:
		return &MetadataAnnouncement{}, nil
	case MessageMetadataWithdrawal:
		return &MetadataWithdrawal{}, nil
	case MessageHeartbeat:
		return &Heartbeat{}, nil
	case MessageError:
		return &ProtocolError{}, nil
	case MessageClose:
		return &SessionClose{}, nil
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownMessageType, messageType)
	}
}

func validatePayload(payload any) error {
	switch value := payload.(type) {
	case Greeting:
		return validateGreeting(value)
	case *Greeting:
		if value == nil {
			return errors.New("nil greeting")
		}
		return validateGreeting(*value)
	case MetadataAnnouncement:
		if len(value.SignedMetadata) == 0 || len(value.SignedMetadata) > MaxSignedMetadataSize {
			return errors.New("signed metadata size is outside allowed bounds")
		}
	case *MetadataAnnouncement:
		if value == nil {
			return errors.New("nil metadata announcement")
		}
		return validatePayload(*value)
	case MetadataWithdrawal:
		if !validIdentifier(value.ObjectID, MaxCapabilityIDSize) ||
			value.Revision == 0 || len(value.Signature) != ed25519.SignatureSize {
			return errors.New("invalid metadata withdrawal")
		}
	case *MetadataWithdrawal:
		if value == nil {
			return errors.New("nil metadata withdrawal")
		}
		return validatePayload(*value)
	case Heartbeat:
	case *Heartbeat:
		if value == nil {
			return errors.New("nil heartbeat")
		}
	case ProtocolError:
		return validateError(value)
	case *ProtocolError:
		if value == nil {
			return errors.New("nil protocol error")
		}
		return validateError(*value)
	case SessionClose:
		if !validCloseReason(value.Reason) {
			return errors.New("invalid close reason")
		}
	case *SessionClose:
		if value == nil {
			return errors.New("nil session close")
		}
		return validatePayload(*value)
	default:
		return ErrUnknownMessageType
	}
	return nil
}

func validateGreeting(g Greeting) error {
	if g.ProtocolFamily != ProtocolFamily || g.MinVersion == 0 || g.MinVersion > g.MaxVersion {
		return errors.New("invalid protocol family or version range")
	}
	if g.DomainID == (identity.DomainID{}) {
		return errors.New("zero sender Domain ID")
	}
	if len(g.Capabilities) > MaxCapabilities {
		return errors.New("too many capabilities")
	}
	if len(g.Implementation) > MaxImplementationSize {
		return errors.New("implementation identifier is too long")
	}
	seen := make(map[string]struct{}, len(g.Capabilities))
	for _, capability := range g.Capabilities {
		if !validIdentifier(capability.ID, MaxCapabilityIDSize) {
			return errors.New("invalid capability identifier")
		}
		if _, exists := seen[capability.ID]; exists {
			return errors.New("duplicate capability identifier")
		}
		seen[capability.ID] = struct{}{}
	}
	return nil
}

func validateError(value ProtocolError) error {
	switch value.Code {
	case ErrorUnsupportedVersion, ErrorCapabilityUnavailable, ErrorIdentityMismatch,
		ErrorPeeringDenied, ErrorInvalidMetadata, ErrorStaleMessage, ErrorMalformedMessage,
		ErrorResourceLimit, ErrorInternal:
	default:
		return errors.New("unknown error code")
	}
	if len(value.Detail) > MaxDiagnosticSize {
		return errors.New("error detail is too long")
	}
	return nil
}

func validCloseReason(reason CloseReason) bool {
	switch reason {
	case CloseNormal, CloseShutdown, CloseProtocolError, ClosePolicy:
		return true
	default:
		return false
	}
}

func validIdentifier(value string, max int) bool {
	if value == "" || len(value) > max || strings.TrimSpace(value) != value {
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
