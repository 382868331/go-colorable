//go:build windows && !appengine
package colorable
import "testing"
func TestTask016ForegroundRedUsesForegroundPlane(t *testing.T){
	got:=consoleColor{red:true}.foregroundAttr()
	if got!=foregroundRed{t.Fatalf("attribute=%#x want=%#x",got,foregroundRed)}
}
