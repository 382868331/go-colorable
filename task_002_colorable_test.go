package colorable

import (
	"bytes"
	"testing"
)

func TestTask002PreservesMultibyteText(t *testing.T) {
	for _, input := range []string{"café 世界", "\x1b[32m緑色\x1b[0m"} {
		var dst bytes.Buffer
		if _, err := NewNonColorable(&dst).Write([]byte(input)); err != nil {
			t.Fatalf("Write returned error: %v", err)
		}
		want := input
		if input[0] == 0x1b {
			want = "緑色"
		}
		if dst.String() != want {
			t.Fatalf("output = %q, want %q", dst.String(), want)
		}
	}
}
