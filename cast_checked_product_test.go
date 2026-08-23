package cast

import (
	"testing"
	"math"
)

func TestCastCheckedProduct(t *testing.T) {
	if got,err := castCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestCastCheckedProductMultipliesSafeValues(t *testing.T) {
	if got,err := castCheckedProduct(12,11); err!=nil || got!=132 { t.Fatalf("got=%d err=%v",got,err) }
}
