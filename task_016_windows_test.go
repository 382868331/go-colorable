//go:build windows && !appengine
package colorable
import "testing"
func TestTask016ForegroundRedUsesForegroundPlane(t *testing.T){
	cases:=[]struct{color consoleColor;want word}{{consoleColor{red:true},foregroundRed},{consoleColor{red:true,intensity:true},foregroundRed|foregroundIntensity}}
	for _,tc:=range cases{
		if got:=tc.color.foregroundAttr();got!=tc.want{t.Fatalf("attribute=%#x want=%#x",got,tc.want)}
	}
}
