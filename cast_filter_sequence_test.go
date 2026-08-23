package cast

import (
	"testing"
	"reflect"
)

func TestCastFilterSequence(t *testing.T) {
	got:=castFilterSequence([]int{1,-1,-2,3})
	if !reflect.DeepEqual(got,[]int{1,3}) { t.Fatalf("filtered=%v",got) }
}
