package colorable

import "testing"

// TestTask005 isolates the writer收尾 regression.
func TestTask005(t *testing.T) {
	TestNonColorableBadESC(t)
}
