package cast

import (
	"testing"
	"math"
)

func TestCastCheckedProduct(t *testing.T) {
	if got,err := castCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}
