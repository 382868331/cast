package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _ = reflect.DeepEqual
var _ = time.Second

func TestTaskCast010Primary(t *testing.T) {
 got,err:=cast.ToStringMapStringE(`{"port":"8080"}`);want:=map[string]string{"port":"8080"};actual:=got;if err!=nil||!reflect.DeepEqual(actual,want){t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}

func TestTaskCast010Boundary(t *testing.T) {
 got,err:=cast.ToStringMapBoolE(`{"enabled":true}`);want:=map[string]bool{"enabled":true};actual:=got;if err!=nil||!reflect.DeepEqual(actual,want){t.Fatalf("actual=%v want=%v err=%v",actual,want,err)}
}
