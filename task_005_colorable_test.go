package colorable
import("bytes";"testing")
func TestTask005UppercaseCSITerminator(t *testing.T){
	var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write([]byte("before\x1b[2Jafter"));err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"beforeafter";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
