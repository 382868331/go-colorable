package colorable
import("bytes";"testing")
func TestTask004LowercaseCSITerminator(t *testing.T){
	for _,tc:=range []struct{in,want string}{{"left\x1b[31mright","leftright"},{"x\x1b[5ny","xy"}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write([]byte(tc.in));err!=nil{t.Fatal(err)}
		if got:=b.String();got!=tc.want{t.Fatalf("output=%q want=%q",got,tc.want)}
	}
}
