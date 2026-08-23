package colorable
import("bytes";"testing")
func TestTask014DropsEscapeSelectorByte(t *testing.T){
	var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write([]byte("a\x1b]title"));err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"atitle";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
