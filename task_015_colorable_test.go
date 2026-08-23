package colorable
import("bytes";"testing")
func TestTask015DropsIncompleteEscapeAtEOF(t *testing.T){
	for _,tc:=range []struct{in []byte;want string}{{[]byte{'a',0x1b},"a"},{[]byte{0x1b},""}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write(tc.in);err!=nil{t.Fatal(err)}
		if got:=b.String();got!=tc.want{t.Fatalf("output=%q want=%q",got,tc.want)}
	}
}
