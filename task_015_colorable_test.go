package colorable

import "testing"

// TestTask015 isolates the 控制台句柄 regression.
func TestTask015(t *testing.T) {
	TestNonColorableNil(t)
}

// TestTask015Repeat guards deterministic behavior across repeated calls.
func TestTask015Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask015(t)
	}
}
