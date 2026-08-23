package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=reflect.DeepEqual
var _=time.Second

func TestTaskCast020Primary(t *testing.T) {
 v,err:=cast.ToIntE("5");got:=cast.Must[int](v,err);want:=5;if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskCast020Boundary(t *testing.T) {
 v,err:=cast.ToStringE(true);got:=cast.Must[string](v,err);want:="true";if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}
