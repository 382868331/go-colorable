package colorable
import("bytes";"testing")
func TestTask013FlushesTrailingPayloadAtEOF(t *testing.T){
	var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write([]byte("\x1b[31mtrailing"));err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"trailing";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
