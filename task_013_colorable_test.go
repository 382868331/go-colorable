package colorable
import("bytes";"testing")
func TestTask013FlushesTrailingPayloadAtEOF(t *testing.T){
	for _,tc:=range []struct{in,want string}{{"\x1b[31mtrailing","trailing"},{"plain","plain"}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write([]byte(tc.in));err!=nil{t.Fatal(err)}
		if got:=b.String();got!=tc.want{t.Fatalf("output=%q want=%q",got,tc.want)}
	}
}
