package cast

import (
	"testing"
	"reflect"
)

func TestCastTailWindow(t *testing.T) {
	got := castTailWindow([]int{1,2,3,4}, 2, 2)
	if !reflect.DeepEqual(got, []int{3,4}) { t.Fatalf("tail window = %v", got) }
}
