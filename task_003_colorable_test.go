package colorable

import (
	"bytes"
	"testing"
)

func TestTask003CSIAtTerminatorDoesNotConsumeFollowingText(t *testing.T) {
	var dst bytes.Buffer
	input := []byte("A\x1b[2@B")
	if _, err := NewNonColorable(&dst).Write(input); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	if got, want := dst.String(), "AB"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
