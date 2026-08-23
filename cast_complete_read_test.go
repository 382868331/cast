package cast

import (
	"testing"
	"bytes"
	"io"
)

type chunkCastCompleteRead struct{ data []byte }
func (r *chunkCastCompleteRead) Read(p []byte)(int,error){ if len(r.data)==0{return 0,io.EOF}; n:=1;if len(p)<n{n=len(p)};copy(p,r.data[:n]);r.data=r.data[n:];return n,nil }
func TestCastCompleteRead(t *testing.T){ got,err:=castCompleteRead(&chunkCastCompleteRead{data:[]byte("abcd")},4);if err!=nil||string(got)!="abcd"{t.Fatalf("got=%q err=%v",got,err)} }

func TestCastCompleteReadReportsTruncatedInput(t *testing.T) {
	if _,err:=castCompleteRead(bytes.NewBufferString("ab"),4); err==nil { t.Fatal("expected short read error") }
}
