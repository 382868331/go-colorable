package colorable

import "testing"

// TestTask020 isolates the 终端能力版本 regression.
func TestTask020(t *testing.T) {
	TestNonColorable(t)
}

// TestTask020Repeat guards deterministic behavior across repeated calls.
func TestTask020Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask020(t)
	}
}
