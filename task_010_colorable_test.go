package colorable
import("bytes";"testing")
func TestTask010PreservesLineBreaks(t *testing.T){
	for _,tc:=range []struct{in,want string}{{"first\n\x1b[31msecond\x1b[0m\n","first\nsecond\n"},{"\n\n","\n\n"}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write([]byte(tc.in));err!=nil{t.Fatal(err)}
		if got:=b.String();got!=tc.want{t.Fatalf("output=%q want=%q",got,tc.want)}
	}
}
