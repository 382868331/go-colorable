package colorable

import "testing"

// TestTask016 isolates the 颜色模式恢复 regression.
func TestTask016(t *testing.T) {
	TestNonColorableESC(t)
}
