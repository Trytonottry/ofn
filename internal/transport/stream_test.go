package transport

import (
	"errors"
	"net"
	"testing"
	"time"
)

func TestStreamRoundTrip(t *testing.T) {
	left, right := net.Pipe()
	defer right.Close()
	stream, err := NewStream(left, 1024, time.Second, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	want := []byte("ofn control message")
	writeDone := make(chan error, 1)
	go func() { writeDone <- stream.WriteMessage(want) }()

	got, err := ReadFrame(right, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("message = %q, want %q", got, want)
	}
	if err := <-writeDone; err != nil {
		t.Fatal(err)
	}
}

func TestStreamReadDeadline(t *testing.T) {
	left, right := net.Pipe()
	defer right.Close()
	stream, err := NewStream(left, 1024, 25*time.Millisecond, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	started := time.Now()
	_, err = stream.ReadMessage()
	if err == nil {
		t.Fatal("ReadMessage unexpectedly succeeded without input")
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("ReadMessage error = %v, want timeout", err)
	}
	if time.Since(started) > time.Second {
		t.Fatal("read deadline was not enforced")
	}
}

func TestStreamRejectsInvalidConfiguration(t *testing.T) {
	left, right := net.Pipe()
	defer left.Close()
	defer right.Close()
	if _, err := NewStream(left, 1024, 0, time.Second); !errors.Is(err, ErrInvalidStreamConfig) {
		t.Fatalf("NewStream error = %v, want ErrInvalidStreamConfig", err)
	}
}
