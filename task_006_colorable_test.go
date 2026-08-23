package colorable
import("bytes";"testing")
func TestTask006CSIParametersAreFullyConsumed(t *testing.T){
	for _,seq:=range []string{"\x1b[38;5;196m","\x1b[1;2;3H"}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write([]byte("x"+seq+"y"));err!=nil{t.Fatal(err)}
		if got,want:=b.String(),"xy";got!=want{t.Fatalf("output=%q want=%q",got,want)}
	}
}
