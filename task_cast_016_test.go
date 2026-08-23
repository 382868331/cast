package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=reflect.DeepEqual
var _=time.Second

func TestTaskCast016Primary(t *testing.T) {
 _,err:=cast.ToIntSliceE(nil);got:=err!=nil;want:=true;if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskCast016Boundary(t *testing.T) {
 _,err:=cast.ToBoolSliceE(nil);got:=err!=nil;want:=true;if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}
