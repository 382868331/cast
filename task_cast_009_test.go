package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _ = reflect.DeepEqual
var _ = time.Second

func TestTaskCast009Primary(t *testing.T) {
 got,err:=cast.ToTimeE(int(0));want:=time.Unix(0,0);actual:=got;if err!=nil||!actual.Equal(want){t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}

func TestTaskCast009Boundary(t *testing.T) {
 got,err:=cast.ToTimeE(int(-1));want:=time.Unix(-1,0);actual:=got;if err!=nil||!actual.Equal(want){t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}
