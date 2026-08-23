//go:build windows && !appengine
package colorable
import "testing"
func TestTask020MinMaxKeepsOrder(t *testing.T){
	min,max:=minmax3f(2,1,3)
	if min!=1||max!=3{t.Fatalf("min/max=%v/%v want 1/3",min,max)}
}
