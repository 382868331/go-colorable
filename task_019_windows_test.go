//go:build windows && !appengine
package colorable
import "testing"
func TestTask019HueDistanceWrapsBelowZero(t *testing.T){
	got:=hsv{h:.05}.dist(hsv{h:.95})
	if got>.11{t.Fatalf("wrapped hue distance=%v want near 0.1",got)}
}
