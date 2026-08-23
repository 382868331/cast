package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _ = reflect.DeepEqual
var _ = time.Second

func TestTaskCast007Primary(t *testing.T) {
 got,err:=cast.ToStringSliceE(" alpha  beta\t gamma ");want:=[]string{"alpha","beta","gamma"};actual:=got;if err!=nil||!reflect.DeepEqual(actual,want){t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}

func TestTaskCast007Boundary(t *testing.T) {
 got,err:=cast.ToStringSliceE("one\n two");want:=[]string{"one","two"};actual:=got;if err!=nil||!reflect.DeepEqual(actual,want){t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}
