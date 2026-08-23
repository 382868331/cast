package cast_test

import (
 "testing"
 cast "github.com/spf13/cast"
)

func TestTaskCast003Primary(t *testing.T) {
 got,err:=cast.ToStringE(1.234567890123);want:="1.234567890123";if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
