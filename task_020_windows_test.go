//go:build windows && !appengine
package colorable
import "testing"
func TestTask020MinMaxKeepsOrder(t *testing.T){
	for _,v:=range [][3]float32{{2,1,3},{3,1,4}}{
		min,max:=minmax3f(v[0],v[1],v[2])
		if min!=1||max!=v[2]{t.Fatalf("values=%v min/max=%v/%v",v,min,max)}
	}
}
