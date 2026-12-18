package control

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Trytonottry/ofn/internal/codec"
	"github.com/Trytonottry/ofn/internal/identity"
)

func testEpoch() SessionEpoch {
	var epoch SessionEpoch
	copy(epoch[:], []byte("0123456789abcdef"))
	return epoch
}

func testGreeting() Greeting {
	var domain identity.DomainID
	domain[0] = 1
	return Greeting{
		ProtocolFamily : ProtocolFamily,
		MinVersion     : 1,
		MaxVersion     : 1,
		DomainID       : domain,
		Capabilities   : []Capability{{ID: "metadata.exchange", Mandatory: true}, {ID: "liveness", Mandatory: false}},
		Implementation : "ofnd-test",
	}
}

func TestMessageRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		payload any
	}{
		{name: "greeting", payload: testGreeting()},
		{name: "metadata announcement", payload: MetadataAnnouncement{SignedMetadata: []byte{0xa0}}},
		{name: "metadata withdrawal", payload: MetadataWithdrawal{ObjectID: "domain.profile", Revision: 7, Signature: bytes.Repeat([]byte{1}, 64)}},
		{name: "heartbeat", payload: Heartbeat{}},
		{name: "error", payload: ProtocolError{Code: ErrorPeeringDenied, Detail: "control scope not granted"}},
		{name: "close", payload: SessionClose{Reason: CloseNormal}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			encoded, err := EncodeMessage(testEpoch(), 3, test.payload)
			if err != nil {
				t.Fatalf("EncodeMessage() error = %v", err)
			}
			epoch, sequence, decoded, err := DecodeMessage(encoded)
			if err != nil {
				t.Fatalf("DecodeMessage() error = %v", err)
			}
			if epoch != testEpoch() || sequence != 3 {
				t.Fatalf("envelope = (%x, %d), want (%x, 3)", epoch, sequence, testEpoch())
			}
			wantType, _ := typeOf(test.payload)
			gotType, err := typeOf(decoded)
			if err != nil || gotType != wantType {
				t.Fatalf("decoded message type = %q, error = %v; want %q", gotType, err, wantType)
			}
		})
	}
}

func TestGreetingRoundTripPreservesFields(t *testing.T) {
	want := testGreeting()
	encoded, err := EncodeMessage(testEpoch(), 1, want)
	if err != nil {
		t.Fatal(err)
	}
	_, _, payload, err := DecodeMessage(encoded)
	if err != nil {
		t.Fatal(err)
	}
	got := payload.(*Greeting)
	if got.DomainID != want.DomainID || got.ProtocolFamily != want.ProtocolFamily ||
		got.MinVersion != want.MinVersion || got.MaxVersion != want.MaxVersion ||
		got.Implementation != want.Implementation || len(got.Capabilities) != len(want.Capabilities) {
		t.Fatalf("decoded greeting = %+v, want %+v", got, want)
	}
	for i := range want.Capabilities {
		if got.Capabilities[i] != want.Capabilities[i] {
			t.Fatalf("decoded capabilities = %+v, want %+v", got.Capabilities, want.Capabilities)
		}
	}
}

func TestEncodeRejectsInvalidEnvelope(t *testing.T) {
	if _, err := EncodeMessage(SessionEpoch{}, 1, Heartbeat{}); !errors.Is(err, ErrInvalidSessionEpoch) {
		t.Fatalf("zero epoch error = %v", err)
	}
	if _, err := EncodeMessage(testEpoch(), 0, Heartbeat{}); !errors.Is(err, ErrInvalidSequence) {
		t.Fatalf("zero sequence error = %v", err)
	}
	if _, err := EncodeMessage(testEpoch(), 1, struct{}{}); !errors.Is(err, ErrUnknownMessageType) {
		t.Fatalf("unknown payload error = %v", err)
	}
}

func TestGreetingValidation(t *testing.T) {
	tests := []struct {
		name string
		mutate func(*Greeting)
	}{
		{name: "wrong protocol family", mutate: func(g *Greeting) { g.ProtocolFamily = "other" }},
		{name: "zero minimum version", mutate: func(g *Greeting) { g.MinVersion = 0 }},
		{name: "inverted version range", mutate: func(g *Greeting) { g.MinVersion = 2; g.MaxVersion = 1 }},
		{name: "zero domain ID", mutate: func(g *Greeting) { g.DomainID = identity.DomainID{} }},
		{name: "duplicate capabilities", mutate: func(g *Greeting) { g.Capabilities = []Capability{{ID: "liveness"}, {ID: "liveness"}} }},
		{name: "invalid capability ID", mutate: func(g *Greeting) { g.Capabilities = []Capability{{ID: "bad capability"}} }},
		{name: "too many capabilities", mutate: func(g *Greeting) { g.Capabilities = make([]Capability, MaxCapabilities+1) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			greeting := testGreeting()
			test.mutate(&greeting)
			if _, err := EncodeMessage(testEpoch(), 1, greeting); err == nil {
				t.Fatal("EncodeMessage() unexpectedly succeeded")
			}
		})
	}
}

func TestPayloadValidation(t *testing.T) {
	tests := []struct {
		name string
		payload any
	}{
		{name: "empty metadata", payload: MetadataAnnouncement{}},
		{name: "withdrawal without revision", payload: MetadataWithdrawal{ObjectID: "profile", Signature: bytes.Repeat([]byte{1}, 64)}},
		{name: "withdrawal without signature", payload: MetadataWithdrawal{ObjectID: "profile", Revision: 1}},
		{name: "unknown error code", payload: ProtocolError{Code: "arbitrary"}},
		{name: "oversized error detail", payload: ProtocolError{Code: ErrorInternal, Detail: string(bytes.Repeat([]byte{'x'}, MaxDiagnosticSize+1))}},
		{name: "unknown close reason", payload: SessionClose{Reason: "arbitrary"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := EncodeMessage(testEpoch(), 1, test.payload); err == nil {
				t.Fatal("EncodeMessage() unexpectedly succeeded")
			}
		})
	}
}

func TestDecodeRejectsUnknownMessageType(t *testing.T) {
	encoded, err := codec.Encode(envelope{
		Version      : ProtocolVersion, Type: MessageType("remote_exec"),
		SessionEpoch : testEpoch(), Sequence: 1, Payload: []byte{0xa0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := DecodeMessage(encoded); !errors.Is(err, ErrUnknownMessageType) {
		t.Fatalf("DecodeMessage() error = %v, want ErrUnknownMessageType", err)
	}
}

func TestDecodeRejectsUnsupportedVersion(t *testing.T) {
	encoded, err := codec.Encode(envelope{
		Version      : ProtocolVersion + 1, Type: MessageHeartbeat,
		SessionEpoch : testEpoch(), Sequence: 1, Payload: []byte{0xa0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := DecodeMessage(encoded); err == nil {
		t.Fatal("DecodeMessage() unexpectedly accepted unsupported version")
	}
}
