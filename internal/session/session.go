// Package session implements the authenticated OFN control-session state machine.
package session

import (
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"fmt"

	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/transport"
)

type Role uint8

const (
	RoleInitiator Role = iota + 1
	RoleResponder
)

type State uint8

const (
	StateAwaitingGreeting State = iota + 1
	StateEstablished
)

var (
	ErrInvalidConfig        = errors.New("invalid session configuration")
	ErrInvalidState         = errors.New("operation is not valid in the current session state")
	ErrUnexpectedMessage    = errors.New("unexpected control message")
	ErrSessionEpochMismatch = errors.New("control message session epoch mismatch")
	ErrUnexpectedSequence   = errors.New("control message sequence is not the next expected value")
	ErrNoProtocolVersion    = errors.New("no mutually supported protocol version")
	ErrMandatoryCapability  = errors.New("required capability is not supported by the peer")
	ErrSequenceExhausted    = errors.New("outbound sequence number exhausted")
)

type Config struct {
	Role           Role
	LocalDomainID  identity.DomainID
	ExpectedPeer   transport.PeerPin
	TLSState       tls.ConnectionState
	MinVersion     uint16
	MaxVersion     uint16
	Capabilities   []control.Capability
	Implementation string
}

type Session struct {
	role              Role
	state             State
	localGreeting     control.Greeting
	expectedPeer      transport.PeerPin
	tlsState          tls.ConnectionState
	epoch             control.SessionEpoch
	outboundSequence  uint64
	inboundSequence   uint64
	negotiatedVersion uint16
	negotiatedCaps    []string
	remoteGreeting    control.Greeting
}

// New validates the already-established TLS channel and creates a session.
// The initiator creates the session epoch; the responder adopts it from the
// initiator's first greeting. Session methods are not safe for concurrent use.
func New(config Config) (*Session, error) {
	if config.Role != RoleInitiator && config.Role != RoleResponder {
		return nil, fmt.Errorf("%w: invalid role", ErrInvalidConfig)
	}
	if config.LocalDomainID == (identity.DomainID{}) ||
		config.ExpectedPeer.DomainID == (identity.DomainID{}) ||
		config.ExpectedPeer.SPKISHA256 == ([sha256.Size]byte{}) {
		return nil, fmt.Errorf("%w: local or peer identity is zero", ErrInvalidConfig)
	}
	if config.MinVersion == 0 || config.MinVersion > config.MaxVersion {
		return nil, fmt.Errorf("%w: invalid protocol version range", ErrInvalidConfig)
	}
	if !config.TLSState.HandshakeComplete ||
		config.TLSState.Version != tls.VersionTLS13 ||
		len(config.TLSState.PeerCertificates) == 0 {
		return nil, fmt.Errorf("%w: a completed TLS 1.3 handshake is required", ErrInvalidConfig)
	}
	if transport.SPKIFingerprint(config.TLSState.PeerCertificates[0]) != config.ExpectedPeer.SPKISHA256 {
		return nil, fmt.Errorf("%w: TLS peer SPKI does not match configured pin", ErrInvalidConfig)
	}

	greeting := control.Greeting{
		ProtocolFamily: control.ProtocolFamily,
		MinVersion:     config.MinVersion,
		MaxVersion:     config.MaxVersion,
		DomainID:       config.LocalDomainID,
		Capabilities:   append([]control.Capability(nil), config.Capabilities...),
		Implementation: config.Implementation,
	}

	session := &Session{
		role:          config.Role,
		state:         StateAwaitingGreeting,
		localGreeting: greeting,
		expectedPeer:  config.ExpectedPeer,
		tlsState:      config.TLSState,
	}
	if config.Role == RoleInitiator {
		epoch, err := control.NewSessionEpoch()
		if err != nil {
			return nil, fmt.Errorf("create session epoch: %w", err)
		}
		session.epoch = epoch
	}
	// Validate the local greeting against the same schema used on the wire.
	validationEpoch := session.epoch
	if validationEpoch.IsZero() {
		var err error
		validationEpoch, err = control.NewSessionEpoch()
		if err != nil {
			return nil, fmt.Errorf("create validation epoch: %w", err)
		}
	}
	if _, err := control.EncodeMessage(validationEpoch, 1, greeting); err != nil {
		return nil, fmt.Errorf("%w: local greeting: %v", ErrInvalidConfig, err)
	}
	return session, nil
}

// Start emits the initiator's first greeting. The responder waits for it.
func (s *Session) Start() ([]byte, error) {
	if s.role != RoleInitiator || s.state != StateAwaitingGreeting || s.outboundSequence != 0 {
		return nil, ErrInvalidState
	}
	message, err := control.EncodeMessage(s.epoch, 1, s.localGreeting)
	if err != nil {
		return nil, fmt.Errorf("encode local greeting: %w", err)
	}
	s.outboundSequence = 1
	return message, nil
}

// AcceptGreeting validates the peer greeting and completes negotiation.
// The responder returns its greeting; the initiator returns a nil response.
func (s *Session) AcceptGreeting(data []byte) ([]byte, error) {
	if s.state != StateAwaitingGreeting {
		return nil, ErrInvalidState
	}
	epoch, sequence, payload, err := control.DecodeMessage(data)
	if err != nil {
		return nil, fmt.Errorf("decode peer greeting: %w", err)
	}
	greeting, ok := payload.(*control.Greeting)
	if !ok {
		return nil, ErrUnexpectedMessage
	}
	if sequence != 1 {
		return nil, ErrUnexpectedSequence
	}
	if s.role == RoleInitiator {
		if epoch != s.epoch {
			return nil, ErrSessionEpochMismatch
		}
	} else {
		s.epoch = epoch
	}

	if err := transport.VerifyPeerDomain(s.tlsState, s.expectedPeer, greeting.DomainID); err != nil {
		return nil, fmt.Errorf("authenticate greeting identity: %w", err)
	}
	version, capabilities, err := negotiate(s.localGreeting, *greeting)
	if err != nil {
		return nil, err
	}

	s.remoteGreeting = *greeting
	s.negotiatedVersion = version
	s.negotiatedCaps = capabilities
	s.inboundSequence = 1
	s.state = StateEstablished

	if s.role == RoleResponder {
		response, encodeErr := control.EncodeMessage(s.epoch, 1, s.localGreeting)
		if encodeErr != nil {
			s.state = StateAwaitingGreeting
			s.inboundSequence = 0
			return nil, fmt.Errorf("encode responder greeting: %w", encodeErr)
		}
		s.outboundSequence = 1
		return response, nil
	}
	return nil, nil
}

// Send encodes a non-greeting control message after negotiation completes.
func (s *Session) Send(payload any) ([]byte, error) {
	if s.state != StateEstablished {
		return nil, ErrInvalidState
	}
	if _, ok := payload.(control.Greeting); ok {
		return nil, ErrUnexpectedMessage
	}
	if _, ok := payload.(*control.Greeting); ok {
		return nil, ErrUnexpectedMessage
	}
	if s.outboundSequence == ^uint64(0) {
		return nil, ErrSequenceExhausted
	}
	next := s.outboundSequence + 1
	message, err := control.EncodeMessage(s.epoch, next, payload)
	if err != nil {
		return nil, err
	}
	s.outboundSequence = next
	return message, nil
}

// Receive validates session epoch and strict in-order sequence before returning
// a decoded control payload. Greeting messages are only valid during setup.
func (s *Session) Receive(data []byte) (any, error) {
	if s.state != StateEstablished {
		return nil, ErrInvalidState
	}
	epoch, sequence, payload, err := control.DecodeMessage(data)
	if err != nil {
		return nil, err
	}
	if epoch != s.epoch {
		return nil, ErrSessionEpochMismatch
	}
	if s.inboundSequence == ^uint64(0) || sequence != s.inboundSequence+1 {
		return nil, ErrUnexpectedSequence
	}
	switch payload.(type) {
	case *control.Greeting:
		return nil, ErrUnexpectedMessage
	}
	s.inboundSequence = sequence
	return payload, nil
}

func (s *Session) State() State {
	return s.state
}

func (s *Session) NegotiatedVersion() (uint16, bool) {
	return s.negotiatedVersion, s.state == StateEstablished
}

func (s *Session) NegotiatedCapabilities() []string {
	return append([]string(nil), s.negotiatedCaps...)
}

func negotiate(local, remote control.Greeting) (uint16, []string, error) {
	if local.ProtocolFamily != remote.ProtocolFamily {
		return 0, nil, fmt.Errorf("%w: protocol family mismatch", ErrNoProtocolVersion)
	}
	minimum := local.MinVersion
	if remote.MinVersion > minimum {
		minimum = remote.MinVersion
	}
	maximum := local.MaxVersion
	if remote.MaxVersion < maximum {
		maximum = remote.MaxVersion
	}
	if minimum > maximum {
		return 0, nil, ErrNoProtocolVersion
	}

	localCaps := make(map[string]control.Capability, len(local.Capabilities))
	remoteCaps := make(map[string]control.Capability, len(remote.Capabilities))
	for _, capability := range local.Capabilities {
		localCaps[capability.ID] = capability
	}
	for _, capability := range remote.Capabilities {
		remoteCaps[capability.ID] = capability
		if capability.Mandatory {
			if _, supported := localCaps[capability.ID]; !supported {
				return 0, nil, fmt.Errorf("%w: peer requires %q", ErrMandatoryCapability, capability.ID)
			}
		}
	}
	for _, capability := range local.Capabilities {
		if capability.Mandatory {
			if _, supported := remoteCaps[capability.ID]; !supported {
				return 0, nil, fmt.Errorf("%w: local requirement %q is absent remotely", ErrMandatoryCapability, capability.ID)
			}
		}
	}

	common := make([]string, 0)
	for _, capability := range local.Capabilities {
		if _, supported := remoteCaps[capability.ID]; supported {
			common = append(common, capability.ID)
		}
	}
	return maximum, common, nil
}
