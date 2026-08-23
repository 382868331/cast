package cast_test

import (
 "encoding/json"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=json.Number("")
var _=time.Second
type taskFloatE struct{v float64;err error}
func (p taskFloatE) Float64()(float64,error){return p.v,p.err}

func TestTaskCast013Primary(t *testing.T) {
 got,err:=cast.ToFloat64E(taskFloatE{2.5,nil});want:=2.5;if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast013Boundary(t *testing.T) {
 got,err:=cast.ToFloat64E(taskFloatE{-1.25,nil});want:=-1.25;if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
