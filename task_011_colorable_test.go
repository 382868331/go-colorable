package colorable
import("bytes";"testing")
func TestTask011PayloadWrittenExactlyOnce(t *testing.T){
	var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write([]byte("a\x1b[31mb"));err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"ab";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
