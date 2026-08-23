package colorable

import "testing"

// TestTask011 isolates the 并发写入 regression.
func TestTask011(t *testing.T) {
	TestNonColorableBadESC(t)
}
