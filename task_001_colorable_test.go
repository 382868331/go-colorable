package colorable

import (
	"bytes"
	"testing"
)

func TestTask001WriteReportsConsumedInput(t *testing.T) {
	for _, input := range [][]byte{
		[]byte("plain text"),
		[]byte("\x1b[31mred\x1b[0m"),
	} {
		var dst bytes.Buffer
		n, err := NewNonColorable(&dst).Write(input)
		if err != nil {
			t.Fatalf("Write returned error: %v", err)
		}
		if n != len(input) {
			t.Fatalf("Write reported %d bytes, want %d", n, len(input))
		}
	}
}
