package transport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func TestFrameRoundTrip(t *testing.T) {
	payload := []byte("OFN control frame")
	var buffer bytes.Buffer

	if err := WriteFrame(&buffer, payload, DefaultMaxFrameSize); err != nil {
		t.Fatalf("WriteFrame() error = %v", err)
	}
	got, err := ReadFrame(&buffer, DefaultMaxFrameSize)
	if err != nil {
		t.Fatalf("ReadFrame() error = %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("ReadFrame() = %q, want %q", got, payload)
	}
}

func TestReadFrameRejectsOversizedFrameBeforePayload(t *testing.T) {
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], 1024)

	_, err := ReadFrame(bytes.NewReader(header[:]), 128)
	if !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("ReadFrame() error = %v, want ErrFrameTooLarge", err)
	}
}

func TestReadFrameRejectsEmptyFrame(t *testing.T) {
	var header [4]byte
	_, err := ReadFrame(bytes.NewReader(header[:]), DefaultMaxFrameSize)
	if !errors.Is(err, ErrEmptyFrame) {
		t.Fatalf("ReadFrame() error = %v, want ErrEmptyFrame", err)
	}
}

func TestReadFrameRejectsTruncatedPayload(t *testing.T) {
	var buffer bytes.Buffer
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], 4)
	buffer.Write(header[:])
	buffer.Write([]byte("ab"))

	_, err := ReadFrame(&buffer, DefaultMaxFrameSize)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("ReadFrame() error = %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestWriteFrameRejectsOversizedPayload(t *testing.T) {
	var buffer bytes.Buffer
	err := WriteFrame(&buffer, []byte("too large"), 4)
	if !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("WriteFrame() error = %v, want ErrFrameTooLarge", err)
	}
	if buffer.Len() != 0 {
		t.Fatal("WriteFrame() wrote data for a rejected payload")
	}
}
