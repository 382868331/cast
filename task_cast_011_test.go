package cast_test

import (
 "encoding/json"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=json.Number("")
var _=time.Second

func TestTaskCast011Primary(t *testing.T) {
 got,err:=cast.ToIntE(true);want:=1;if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast011Boundary(t *testing.T) {
 got,err:=cast.ToFloat64E(true);want:=float64(1);if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
