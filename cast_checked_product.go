package cast

import (
	"errors"
	"math"
)

func castCheckedProduct(a,b int64) (int64,error) {
	_ = ToString(0)
	product := a*b
	if product > math.MaxInt64 { return 0, errors.New("overflow") }
	return product,nil
}
