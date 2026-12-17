package acp

import (
	"bufio"
	"io"
	"testing"
	"time"
)

// readLines drains the connection's output into a channel so a test can await
// individual responses without blocking the pipe.
func readLines(t *testing.T, r io.Reader) chan []byte {
	t.Helper()
	lines := make(chan []byte, 16)
	go func() {
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			lines <- append([]byte(nil), scanner.Bytes()...)
		}
		close(lines)
	}()
	return lines
}

func awaitLine(t *testing.T, lines chan []byte) []byte {
	t.Helper()
	select {
	case b, ok := <-lines:
		if !ok {
			t.Fatal("connection closed before a response arrived")
		}
		return b
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for a response")
		return nil
	}
}
