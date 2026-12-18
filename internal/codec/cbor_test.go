package codec

import (
	"encoding/hex"
	"errors"
	"reflect"
	"testing"
)

type testRecord struct {
	Name     string `cbor:"name"`
	Revision uint64 `cbor:"revision"`
}

func TestEncodeCoreDeterministicVector(t *testing.T) {
	value := map[string]uint64{
		"bb": 2,
		"a":  1,
	}

	got, err := Encode(value)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	const wantHex = "a261610162626202"
	if gotHex := hex.EncodeToString(got); gotHex != wantHex {
		t.Fatalf("Encode() = %s, want %s", gotHex, wantHex)
	}
}

func TestEncodeStructVector(t *testing.T) {
	got, err := Encode(testRecord{Name: "ofn", Revision: 1})
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	const wantHex = "a2646e616d65636f666e687265766973696f6e01"
	if gotHex := hex.EncodeToString(got); gotHex != wantHex {
		t.Fatalf("Encode() = %s, want %s", gotHex, wantHex)
	}
}

func TestDecodeRoundTrip(t *testing.T) {
	input := []byte{0xa2, 0x64, 'n', 'a', 'm', 'e', 0x63, 'o', 'f', 'n', 0x68, 'r', 'e', 'v', 'i', 's', 'i', 'o', 'n', 0x01}
	var got testRecord

	if err := Decode(input, &got); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	want := testRecord{Name: "ofn", Revision: 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Decode() = %+v, want %+v", got, want)
	}
}

func TestDecodeRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{name: "duplicate map key", data: []byte{0xa2, 0x61, 'a', 0x01, 0x61, 'a', 0x02}},
		{name: "indefinite array", data: []byte{0x9f, 0x01, 0xff}},
		{name: "tag", data: []byte{0xc0, 0x00}},
		{name: "trailing data", data: []byte{0x01, 0x02}},
		{name: "non-deterministic map order", data: []byte{0xa2, 0x62, 'b', 'b', 0x02, 0x61, 'a', 0x01}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got any
			if err := Decode(tt.data, &got); err == nil {
				t.Fatal("Decode() unexpectedly succeeded")
			}
		})
	}
}

func TestDecodeRejectsUnknownStructField(t *testing.T) {
	// Canonical map order: "name", "extra", then "revision".
	input := []byte{
		0xa3,
		0x64, 'n', 'a', 'm', 'e', 0x63, 'o', 'f', 'n',
		0x65, 'e', 'x', 't', 'r', 'a', 0x01,
		0x68, 'r', 'e', 'v', 'i', 's', 'i', 'o', 'n', 0x01,
	}

	got := testRecord{Name: "unchanged", Revision: 99}
	err := Decode(input, &got)
	if err == nil {
		t.Fatal("Decode() unexpectedly accepted an unknown field")
	}
	if got != (testRecord{Name: "unchanged", Revision: 99}) {
		t.Fatalf("Decode() modified destination on error: %+v", got)
	}
}

func TestDecodeDoesNotModifyDestinationOnError(t *testing.T) {
	got := uint64(42)
	if err := Decode([]byte{0x18, 0x01}, &got); !errors.Is(err, ErrNonDeterministicCBOR) {
		t.Fatalf("Decode() error = %v, want ErrNonDeterministicCBOR", err)
	}
	if got != 42 {
		t.Fatalf("Decode() modified destination: got %d, want 42", got)
	}
}

func TestDecodeRejectsInvalidDestination(t *testing.T) {
	if err := Decode([]byte{0x01}, nil); !errors.Is(err, ErrInvalidDestination) {
		t.Fatalf("Decode(nil destination) error = %v", err)
	}
	var pointer *uint64
	if err := Decode([]byte{0x01}, pointer); !errors.Is(err, ErrInvalidDestination) {
		t.Fatalf("Decode(nil pointer) error = %v", err)
	}
}

func TestDecodeRejectsEmptyAndOversizedInput(t *testing.T) {
	var got any
	if err := Decode(nil, &got); !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("Decode(empty) error = %v", err)
	}
	if err := Decode(make([]byte, DefaultMaxEncodedSize+1), &got); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("Decode(oversized) error = %v", err)
	}
}

func FuzzDecodeNeverPanics(f *testing.F) {
	f.Add([]byte{0x01})
	f.Add([]byte{0xa1, 0x61, 'a', 0x01})
	f.Add([]byte{0x9f, 0x01, 0xff})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > DefaultMaxEncodedSize {
			t.Skip()
		}
		var value any
		_ = Decode(data, &value)
	})
}
