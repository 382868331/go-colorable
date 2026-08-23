package colorable
import("bytes";"testing")
func TestTask009PreservesNULPayload(t *testing.T){
	in:=[]byte{'a',0,'b'};var b bytes.Buffer
	if _,err:=NewNonColorable(&b).Write(in);err!=nil{t.Fatal(err)}
	if !bytes.Equal(b.Bytes(),in){t.Fatalf("output=%v want=%v",b.Bytes(),in)}
}
