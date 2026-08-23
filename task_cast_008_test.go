package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _ = reflect.DeepEqual
var _ = time.Second

func TestTaskCast008Primary(t *testing.T) {
 got,err:=cast.ToDurationE("25");want:=25*time.Nanosecond;actual:=got;if err!=nil||actual!=want{t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}
