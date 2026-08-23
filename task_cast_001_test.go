package cast_test

import (
 "testing"
 cast "github.com/spf13/cast"
)

func TestTaskCast001Primary(t *testing.T) {
 got,err:=cast.ToBoolE(7);want:=true;if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast001Boundary(t *testing.T) {
 got,err:=cast.ToBoolE(0);want:=false;if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
