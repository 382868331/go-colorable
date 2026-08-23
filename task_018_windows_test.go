//go:build windows && !appengine
package colorable
import "testing"
func TestTask018HSVUsesByteScale(t *testing.T){
	got:=toHSV(0xffffff).v;want:=float32(255.0/256.0)
	if got!=want{t.Fatalf("value=%v want=%v",got,want)}
}
