package colorable

import (
	"bytes"
	"testing"
)

func TestTask003CSIAtTerminatorDoesNotConsumeFollowingText(t *testing.T) {
	cases := []struct{ input, want string }{
		{"A\x1b[2@B", "AB"},
		{"left\x1b[@right", "leftright"},
	}
	for _, tc := range cases {
		var dst bytes.Buffer
		if _, err := NewNonColorable(&dst).Write([]byte(tc.input)); err != nil {
			t.Fatalf("Write returned error: %v", err)
		}
		if got := dst.String(); got != tc.want {
			t.Fatalf("output = %q, want %q", got, tc.want)
		}
	}
}
