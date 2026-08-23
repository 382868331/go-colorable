package colorable
import("bytes";"testing")
func TestTask011PayloadWrittenExactlyOnce(t *testing.T){
	for _,tc:=range []struct{in,want string}{{"a\x1b[31mb","ab"},{"plain","plain"}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write([]byte(tc.in));err!=nil{t.Fatal(err)}
		if got:=b.String();got!=tc.want{t.Fatalf("output=%q want=%q",got,tc.want)}
	}
}
