package colorable
import("bytes";"testing")
func TestTask006CSIParametersAreFullyConsumed(t *testing.T){
	var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write([]byte("x\x1b[38;5;196my"));err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"xy";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
