package cast_test

import (
 "testing"
 cast "github.com/spf13/cast"
)

func TestTaskCast004Primary(t *testing.T) {
 got,err:=cast.ToStringE([]byte("hello"));want:="hello";if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast004Boundary(t *testing.T) {
 got,err:=cast.ToStringE([]byte{0,255});want:=string([]byte{0,255});if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
