package cast_test

import (
 "testing"
 cast "github.com/spf13/cast"
)

func TestTaskCast002Primary(t *testing.T) {
 got,err:=cast.ToBoolE("1");want:=true;if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast002Boundary(t *testing.T) {
 got,err:=cast.ToBoolE("FALSE");want:=false;if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
