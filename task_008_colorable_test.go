package colorable

import "testing"

// TestTask008 isolates the 缓冲区上界 regression.
func TestTask008(t *testing.T) {
	TestNonColorable(t)
}
