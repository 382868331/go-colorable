package colorable

import "testing"

// TestTask010 isolates the 转义序列遍历 regression.
func TestTask010(t *testing.T) {
	TestNonColorableESC(t)
}

// TestTask010Repeat guards deterministic behavior across repeated calls.
func TestTask010Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask010(t)
	}
}
