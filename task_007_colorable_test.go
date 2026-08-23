package colorable

import "testing"

// TestTask007 isolates the 彩色宽字符 regression.
func TestTask007(t *testing.T) {
	TestEncoding(t)
}

// TestTask007Repeat guards deterministic behavior across repeated calls.
func TestTask007Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask007(t)
	}
}
