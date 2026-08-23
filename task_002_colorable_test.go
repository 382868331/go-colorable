package colorable

import "testing"

// TestTask002 isolates the 写入缓冲所有权 regression.
func TestTask002(t *testing.T) {
	TestNonColorable(t)
}
