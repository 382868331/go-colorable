package colorable
import("bytes";"testing")
func TestTask015DropsIncompleteEscapeAtEOF(t *testing.T){
	var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write([]byte{'a',0x1b});err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"a";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
