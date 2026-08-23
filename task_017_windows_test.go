//go:build windows && !appengine
package colorable
import "testing"
func TestTask017BackgroundIntensityUsesBackgroundPlane(t *testing.T){
	got:=consoleColor{intensity:true}.backgroundAttr()
	if got!=backgroundIntensity{t.Fatalf("attribute=%#x want=%#x",got,backgroundIntensity)}
}
