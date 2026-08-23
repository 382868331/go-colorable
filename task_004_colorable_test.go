package colorable

import "testing"

// TestTask004 isolates the 输出取消 regression.
func TestTask004(t *testing.T) {
	TestNonColorableESC(t)
}
