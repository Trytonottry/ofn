// Package codec provides the deterministic CBOR profile used by OFN.
package codec

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"

	"github.com/fxamacker/cbor/v2"
)

const DefaultMaxEncodedSize = 1 << 20

var (
	ErrEmptyInput           = errors.New("empty CBOR input")
	ErrInputTooLarge        = errors.New("CBOR input exceeds maximum size")
	ErrInvalidDestination   = errors.New("CBOR destination must be a non-nil pointer")
	ErrNonDeterministicCBOR = errors.New("CBOR input is not core deterministic")
)

var (
	encoder cbor.EncMode
	decoder cbor.DecMode
)

func init() {
	var err error

	encOptions := cbor.CoreDetEncOptions()
	encOptions.TagsMd = cbor.TagsForbidden
	encoder, err = encOptions.EncMode()
	if err != nil {
		panic(fmt.Errorf("initialize deterministic CBOR encoder: %w", err))
	}

	decoder, err = (cbor.DecOptions{
		DupMapKey:         cbor.DupMapKeyEnforcedAPF,
		IndefLength:       cbor.IndefLengthForbidden,
		TagsMd:            cbor.TagsForbidden,
		MaxNestedLevels:   16,
		MaxArrayElements:  1024,
		MaxMapPairs:       1024,
		ExtraReturnErrors: cbor.ExtraDecErrorUnknownField,
		FieldNameMatching: cbor.FieldNameMatchingCaseSensitive,
	}).DecMode()
	if err != nil {
		panic(fmt.Errorf("initialize strict CBOR decoder: %w", err))
	}
}

// Encode returns the RFC 8949 core-deterministic CBOR representation of value.
func Encode(value any) ([]byte, error) {
	encoded, err := encoder.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode CBOR: %w", err)
	}
	if len(encoded) == 0 {
		return nil, ErrEmptyInput
	}
	if len(encoded) > DefaultMaxEncodedSize {
		return nil, ErrInputTooLarge
	}
	return encoded, nil
}

// Decode accepts exactly one core-deterministic CBOR data item.
// The destination is only modified after decoding and canonicality checks succeed.
func Decode(data []byte, destination any) error {
	if len(data) == 0 {
		return ErrEmptyInput
	}
	if len(data) > DefaultMaxEncodedSize {
		return ErrInputTooLarge
	}

	dst := reflect.ValueOf(destination)
	if !dst.IsValid() || dst.Kind() != reflect.Pointer || dst.IsNil() {
		return ErrInvalidDestination
	}

	temporary := reflect.New(dst.Elem().Type())
	if err := decoder.Unmarshal(data, temporary.Interface()); err != nil {
		return fmt.Errorf("decode CBOR: %w", err)
	}

	canonical, err := Encode(temporary.Interface())
	if err != nil {
		return fmt.Errorf("re-encode decoded CBOR: %w", err)
	}
	if !bytes.Equal(data, canonical) {
		return ErrNonDeterministicCBOR
	}

	dst.Elem().Set(temporary.Elem())
	return nil
}
