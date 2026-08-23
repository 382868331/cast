package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=reflect.DeepEqual
var _=time.Second

func TestTaskCast019Primary(t *testing.T) {
 loc:=time.FixedZone("task",9*3600);got,err:=cast.StringToDateInDefaultLocation("2024-01-02 03:04:05",loc);_,off:=got.Zone();want:=9*3600;actual:=off;if err!=nil||actual!=want{t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskCast019Boundary(t *testing.T) {
 loc:=time.FixedZone("task",-5*3600);got,err:=cast.StringToDateInDefaultLocation("2024-01-02",loc);_,off:=got.Zone();want:=-5*3600;actual:=off;if err!=nil||actual!=want{t.Fatalf("got=%v want=%v",got,want)}
}
