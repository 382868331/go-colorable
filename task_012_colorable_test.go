package colorable
import("bytes";"testing")
func TestTask012FlushesPayloadBeforeEscape(t *testing.T){
	for _,tc:=range []struct{in,want string}{{"prefix\x1b[31msuffix","prefixsuffix"},{"a\x1b[0mb\x1b[2Jc","abc"}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write([]byte(tc.in));err!=nil{t.Fatal(err)}
		if got:=b.String();got!=tc.want{t.Fatalf("output=%q want=%q",got,tc.want)}
	}
}
