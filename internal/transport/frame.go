package transport

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const DefaultMaxFrameSize uint32 = 1 << 20

var (
	ErrInvalidFrameLimit = errors.New("maximum frame size must be greater than zero")
	ErrEmptyFrame        = errors.New("zero-length frame")
	ErrFrameTooLarge     = errors.New("frame exceeds maximum size")
)

// ReadFrame reads a four-byte big-endian length-prefixed frame.
// The size limit is checked before allocating the payload buffer.
func ReadFrame(reader io.Reader, maxSize uint32) ([]byte, error) {
	if maxSize == 0 {
		return nil, ErrInvalidFrameLimit
	}

	var header [4]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return nil, fmt.Errorf("read frame header: %w", err)
	}

	size := binary.BigEndian.Uint32(header[:])
	if size == 0 {
		return nil, ErrEmptyFrame
	}
	if size > maxSize || uint64(size) > uint64(^uint(0)>>1) {
		return nil, ErrFrameTooLarge
	}

	payload := make([]byte, int(size))
	if _, err := io.ReadFull(reader, payload); err != nil {
		return nil, fmt.Errorf("read frame payload: %w", err)
	}
	return payload, nil
}

// WriteFrame writes a payload as a four-byte big-endian length-prefixed frame.
func WriteFrame(writer io.Writer, payload []byte, maxSize uint32) error {
	if maxSize == 0 {
		return ErrInvalidFrameLimit
	}
	if len(payload) == 0 {
		return ErrEmptyFrame
	}
	if uint64(len(payload)) > uint64(maxSize) {
		return ErrFrameTooLarge
	}

	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(payload)))
	if err := writeFull(writer, header[:]); err != nil {
		return fmt.Errorf("write frame header: %w", err)
	}
	if err := writeFull(writer, payload); err != nil {
		return fmt.Errorf("write frame payload: %w", err)
	}
	return nil
}

func writeFull(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}
