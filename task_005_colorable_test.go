package colorable
import("bytes";"testing")
func TestTask005UppercaseCSITerminator(t *testing.T){
	for _,tc:=range []struct{in,want string}{{"before\x1b[2Jafter","beforeafter"},{"a\x1b[1Ab","ab"}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write([]byte(tc.in));err!=nil{t.Fatal(err)}
		if got:=b.String();got!=tc.want{t.Fatalf("output=%q want=%q",got,tc.want)}
	}
}
