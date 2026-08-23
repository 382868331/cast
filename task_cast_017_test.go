package cast_test

import (
 "reflect"
 "testing"
 "time"
 cast "github.com/spf13/cast"
)

var _=reflect.DeepEqual
var _=time.Second

func TestTaskCast017Primary(t *testing.T) {
 got,err:=cast.ToStringMapStringSliceE(map[string]string{"k":"a b"});want:=[]string{"a b"};actual:=got["k"];if err!=nil||!reflect.DeepEqual(actual,want){t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskCast017Boundary(t *testing.T) {
 got,err:=cast.ToStringMapStringSliceE(map[string]string{"other":"x y"});want:=[]string{"x y"};actual:=got["other"];if err!=nil||!reflect.DeepEqual(actual,want){t.Fatalf("got=%v want=%v",got,want)}
}
