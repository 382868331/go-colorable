package colorable

import "testing"

// TestTask003 isolates the SGR参数解析 regression.
func TestTask003(t *testing.T) {
	TestNonColorableNil(t)
}
