package colorable
import("bytes";"testing")
func TestTask004LowercaseCSITerminator(t *testing.T){
	var b bytes.Buffer; in:=[]byte("left\x1b[31mright")
	if _,err:=NewNonColorable(&b).Write(in);err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"leftright";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
