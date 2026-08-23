package cast_test

import (
 "encoding/json"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=json.Number("")
var _=time.Second
type taskCount int

func TestTaskCast015Primary(t *testing.T) {
 got,err:=cast.ToStringE(taskCount(42));want:="42";if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast015Boundary(t *testing.T) {
 got,err:=cast.ToStringE(taskCount(-7));want:="-7";if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
