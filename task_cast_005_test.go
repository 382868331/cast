package cast_test

import (
 "testing"
 cast "github.com/spf13/cast"
)

func TestTaskCast005Primary(t *testing.T) {
 got,err:=cast.ToUint64E(int(0));want:=uint64(0);if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskCast005Boundary(t *testing.T) {
 got,err:=cast.ToUint64E(int(42));want:=uint64(42);if err!=nil||got!=want{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
