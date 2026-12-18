package session

import (
	"errors"
	"fmt"
	"sync"

	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/transport"
)

var ErrChannelClosed = errors.New("session channel is closed")

// Channel binds a negotiated Session to a framed transport stream.
// Establish must be called once before Send or Receive. One reader and one
// writer may operate concurrently; Session itself serializes neither direction.
type Channel struct {
	session   *Session
	stream    *transport.Stream
	closeOnce sync.Once
	closeErr  error
}

func NewChannel(session *Session, stream *transport.Stream) (*Channel, error) {
	if session == nil || stream == nil {
		return nil, errors.New("session and stream are required")
	}
	return &Channel{session: session, stream: stream}, nil
}

// Establish exchanges the initial greeting and completes protocol negotiation.
func (c *Channel) Establish() error {
	if c.session.role == RoleInitiator {
		greeting, err := c.session.Start()
		if err != nil {
			return err
		}
		if err := c.stream.WriteMessage(greeting); err != nil {
			_ = c.CloseTransport()
			return fmt.Errorf("write initiator greeting: %w", err)
		}
	}

	peerGreeting, err := c.stream.ReadMessage()
	if err != nil {
		_ = c.CloseTransport()
		return fmt.Errorf("read peer greeting: %w", err)
	}
	response, err := c.session.AcceptGreeting(peerGreeting)
	if err != nil {
		_ = c.CloseTransport()
		return fmt.Errorf("accept peer greeting: %w", err)
	}
	if c.session.role == RoleResponder {
		if err := c.stream.WriteMessage(response); err != nil {
			_ = c.CloseTransport()
			return fmt.Errorf("write responder greeting: %w", err)
		}
	}
	return nil
}

// Send encodes and writes one post-handshake control message.
func (c *Channel) Send(payload any) error {
	message, err := c.session.Send(payload)
	if err != nil {
		return err
	}
	if err := c.stream.WriteMessage(message); err != nil {
		_ = c.CloseTransport()
		return fmt.Errorf("write control message: %w", err)
	}
	return nil
}

// Receive reads and validates one post-handshake control message.
func (c *Channel) Receive() (any, error) {
	message, err := c.stream.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("read control message: %w", err)
	}
	payload, err := c.session.Receive(message)
	if err != nil {
		_ = c.CloseTransport()
		return nil, fmt.Errorf("process control message: %w", err)
	}
	if _, ok := payload.(*control.SessionClose); ok {
		_ = c.CloseTransport()
	}
	return payload, nil
}

// Close sends an orderly session-close message and then closes the transport.
func (c *Channel) Close(reason control.CloseReason) error {
	c.closeOnce.Do(func() {
		if c.session.State() == StateEstablished {
			message, err := c.session.Send(control.SessionClose{Reason: reason})
			if err != nil {
				c.closeErr = err
			} else if err := c.stream.WriteMessage(message); err != nil {
				c.closeErr = fmt.Errorf("write session close: %w", err)
			}
		}
		if err := c.stream.Close(); c.closeErr == nil {
			c.closeErr = err
		}
	})
	return c.closeErr
}

// CloseTransport closes the underlying stream without sending a control message.
// It is used after protocol or I/O errors, when orderly messaging is no longer safe.
func (c *Channel) CloseTransport() error {
	c.closeOnce.Do(func() {
		c.closeErr = c.stream.Close()
	})
	return c.closeErr
}
