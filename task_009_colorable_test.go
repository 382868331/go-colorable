package colorable

import "testing"

// TestTask009 isolates the 前景背景组合 regression.
func TestTask009(t *testing.T) {
	TestNonColorableNil(t)
}
