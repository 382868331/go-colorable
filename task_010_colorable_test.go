package colorable
import("bytes";"testing")
func TestTask010PreservesLineBreaks(t *testing.T){
	in:="first\n\x1b[31msecond\x1b[0m\n";var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write([]byte(in));err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"first\nsecond\n";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
