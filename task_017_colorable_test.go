package colorable

import "testing"

// TestTask017 isolates the 多段控制码 regression.
func TestTask017(t *testing.T) {
	TestNonColorableBadESC(t)
}
