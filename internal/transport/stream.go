package transport

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

var ErrInvalidStreamConfig = errors.New("invalid stream configuration")

// Stream carries length-prefixed OFN messages over an established TLS connection.
// Pass a completed *tls.Conn; the net.Conn interface keeps the framing layer testable.
type Stream struct {
	conn         net.Conn
	maxFrameSize uint32
	readTimeout  time.Duration
	writeTimeout time.Duration
	readMu       sync.Mutex
	writeMu      sync.Mutex
	closeOnce    sync.Once
	closeErr     error
}

// NewStream wraps an established TLS connection with bounded framing and I/O deadlines.
// Both timeouts must be positive. A zero maxFrameSize selects the 1 MiB profile default.
func NewStream(conn net.Conn, maxFrameSize uint32, readTimeout, writeTimeout time.Duration) (*Stream, error) {
	if conn == nil || readTimeout <= 0 || writeTimeout <= 0 {
		return nil, ErrInvalidStreamConfig
	}
	if maxFrameSize == 0 {
		maxFrameSize = DefaultMaxFrameSize
	}
	return &Stream{
		conn: conn, maxFrameSize: maxFrameSize,
		readTimeout: readTimeout, writeTimeout: writeTimeout,
	}, nil
}

// ReadMessage reads one complete framed message. Concurrent reads are serialized.
// Any read or framing error closes the stream because the next frame boundary
// can no longer be trusted after a partial read.
func (s *Stream) ReadMessage() ([]byte, error) {
	s.readMu.Lock()
	defer s.readMu.Unlock()

	if err := s.conn.SetReadDeadline(time.Now().Add(s.readTimeout)); err != nil {
		return nil, fmt.Errorf("set read deadline: %w", err)
	}
	message, err := ReadFrame(s.conn, s.maxFrameSize)
	if err != nil {
		_ = s.Close()
		return nil, fmt.Errorf("read stream message: %w", err)
	}
	return message, nil
}

// WriteMessage writes one complete framed message. Concurrent writes are serialized.
// A write error closes the stream because a partial frame may have been emitted.
func (s *Stream) WriteMessage(message []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if err := s.conn.SetWriteDeadline(time.Now().Add(s.writeTimeout)); err != nil {
		_ = s.Close()
		return fmt.Errorf("set write deadline: %w", err)
	}
	if err := WriteFrame(s.conn, message, s.maxFrameSize); err != nil {
		_ = s.Close()
		return fmt.Errorf("write stream message: %w", err)
	}
	return nil
}

// Close closes the underlying connection. For tls.Conn this sends TLS close_notify.
func (s *Stream) Close() error {
	s.closeOnce.Do(func() {
		_ = s.conn.SetWriteDeadline(time.Now().Add(s.writeTimeout))
		s.closeErr = s.conn.Close()
	})
	return s.closeErr
}
