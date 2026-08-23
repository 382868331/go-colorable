package colorable
import("bytes";"testing")
func TestTask009PreservesNULPayload(t *testing.T){
	for _,in:=range [][]byte{{'a',0,'b'},{0,0,'x'}}{
		var b bytes.Buffer
		if _,err:=NewNonColorable(&b).Write(in);err!=nil{t.Fatal(err)}
		if !bytes.Equal(b.Bytes(),in){t.Fatalf("output=%v want=%v",b.Bytes(),in)}
	}
}
