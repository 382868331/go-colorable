package colorable

import "testing"

// TestTask010 isolates the 转义序列遍历 regression.
func TestTask010(t *testing.T) {
	TestNonColorableESC(t)
}
