package cast_test

import (
 "encoding/json"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=json.Number("")
var _=time.Second

func TestTaskCast014Primary(t *testing.T) {
 got,err:=cast.ToTimeE(json.Number("123.0"));want:=time.Unix(123,0);if err!=nil||!got.Equal(want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast014Boundary(t *testing.T) {
 got,err:=cast.ToTimeE(json.Number("-2.000"));want:=time.Unix(-2,0);if err!=nil||!got.Equal(want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
