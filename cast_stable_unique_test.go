package cast

import (
	"testing"
	"reflect"
)

func TestCastStableUnique(t *testing.T){ want:=[]string{"b","a","c"};got:=castStableUnique([]string{"b","a","b","c"});if !reflect.DeepEqual(got,want){t.Fatalf("order=%v",got)} }

func TestCastStableUniqueHandlesEmptyInput(t *testing.T){ if got:=castStableUnique(nil);len(got)!=0{t.Fatalf("result=%v",got)} }
