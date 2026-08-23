package colorable
import("bytes";"testing")
func TestTask012FlushesPayloadBeforeEscape(t *testing.T){
	var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write([]byte("prefix\x1b[31msuffix"));err!=nil{t.Fatal(err)}
	if got,want:=b.String(),"prefixsuffix";got!=want{t.Fatalf("output=%q want=%q",got,want)}
}
