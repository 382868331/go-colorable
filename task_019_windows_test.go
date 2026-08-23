//go:build windows && !appengine
package colorable
import "testing"
func TestTask019HueDistanceWrapsBelowZero(t *testing.T){
	for _,tc:=range []struct{a,b float32}{{.05,.95},{.02,.98}}{
		got:=hsv{h:tc.a}.dist(hsv{h:tc.b})
		if got>.11{t.Fatalf("hues %v/%v distance=%v want near seam",tc.a,tc.b,got)}
	}
}
