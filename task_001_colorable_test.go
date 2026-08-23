package colorable

import (
	"bytes"
	"testing"
)

func TestTask001WriteReportsConsumedInput(t *testing.T) {
	var dst bytes.Buffer
	input := []byte("plain text")
	n, err := NewNonColorable(&dst).Write(input)
	if err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	if n != len(input) {
		t.Fatalf("Write reported %d bytes, want %d", n, len(input))
	}
}
