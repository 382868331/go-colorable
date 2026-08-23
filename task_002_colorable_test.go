package colorable

import "testing"

// TestTask002 isolates the 写入缓冲所有权 regression.
func TestTask002(t *testing.T) {
	TestNonColorable(t)
}

// TestTask002Repeat guards deterministic behavior across repeated calls.
func TestTask002Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask002(t)
	}
}
