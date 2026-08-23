package cast_test

import (
 "testing"
 cast "github.com/spf13/cast"
)

func TestTaskCast003Primary(t *testing.T) {
 got,err:=cast.ToStringE(1.234567890123);want:="1.234567890123";if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast003Boundary(t *testing.T) {
 got,err:=cast.ToStringE(-98765.432109);want:="-98765.432109";if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
