package colorable

import (
	"bytes"
	"testing"
)

func TestTask002PreservesMultibyteText(t *testing.T) {
	var dst bytes.Buffer
	input := "café 世界"
	if _, err := NewNonColorable(&dst).Write([]byte(input)); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	if dst.String() != input {
		t.Fatalf("output = %q, want %q", dst.String(), input)
	}
}
