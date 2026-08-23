//go:build windows && !appengine
package colorable
import "testing"
func TestTask018HSVUsesByteScale(t *testing.T){
	for _,rgb:=range []int{0xffffff,0xff0000}{
		got:=toHSV(rgb).v;want:=float32(255.0/256.0)
		if got!=want{t.Fatalf("rgb=%#x value=%v want=%v",rgb,got,want)}
	}
}
