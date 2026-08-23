package cast_test

import (
 "encoding/json"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=json.Number("")
var _=time.Second

func TestTaskCast012Primary(t *testing.T) {
 got,err:=cast.ToInt64E("");want:=int64(0);if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast012Boundary(t *testing.T) {
 got,err:=cast.ToFloat32E("");want:=float32(0);if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
