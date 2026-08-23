package colorable

import "testing"

// TestTask012 isolates the ANSI清理 regression.
func TestTask012(t *testing.T) {
	TestColorable(t)
}
