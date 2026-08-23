package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _ = reflect.DeepEqual
var _ = time.Second

func TestTaskCast006Primary(t *testing.T) {
 in:=[]any{"a",1};got,err:=cast.ToSliceE(in);got[0]="x";want:="a";actual:=in[0];if err!=nil||actual!=want{t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}

func TestTaskCast006Boundary(t *testing.T) {
 in:=[]any{"b"};got,err:=cast.ToSliceE(in);in[0]="x";want:="b";actual:=got[0];if err!=nil||actual!=want{t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}
