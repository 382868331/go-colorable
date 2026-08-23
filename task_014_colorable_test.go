package colorable
import("bytes";"testing")
func TestTask014DropsEscapeSelectorByte(t *testing.T){
	for _,tc:=range []struct{in,want string}{{"a\x1b]title","atitle"},{"x\x1b(0y","x0y"}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write([]byte(tc.in));err!=nil{t.Fatal(err)}
		if got:=b.String();got!=tc.want{t.Fatalf("output=%q want=%q",got,tc.want)}
	}
}
