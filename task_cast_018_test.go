package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=reflect.DeepEqual
var _=time.Second

func TestTaskCast018Primary(t *testing.T) {
 got,err:=cast.ToE[time.Duration]("2s");want:=2*time.Second;if err!=nil||got!=want{t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskCast018Boundary(t *testing.T) {
 got,err:=cast.ToE[time.Duration](int64(15));want:=time.Duration(15);if err!=nil||got!=want{t.Fatalf("got=%v want=%v",got,want)}
}
