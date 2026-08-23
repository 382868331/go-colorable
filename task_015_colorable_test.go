package colorable

import "testing"

// TestTask015 isolates the 控制台句柄 regression.
func TestTask015(t *testing.T) {
	TestNonColorableNil(t)
}
