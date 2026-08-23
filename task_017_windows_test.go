//go:build windows && !appengine
package colorable
import "testing"
func TestTask017BackgroundIntensityUsesBackgroundPlane(t *testing.T){
	cases:=[]struct{color consoleColor;want word}{{consoleColor{intensity:true},backgroundIntensity},{consoleColor{blue:true,intensity:true},backgroundBlue|backgroundIntensity}}
	for _,tc:=range cases{
		if got:=tc.color.backgroundAttr();got!=tc.want{t.Fatalf("attribute=%#x want=%#x",got,tc.want)}
	}
}
