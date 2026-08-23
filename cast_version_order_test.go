package cast

import (
	"testing"

)

func TestCastVersionOrder(t *testing.T) {
	if got:=castVersionOrder("1.10","1.9"); got<=0 { t.Fatalf("comparison=%d",got) }
}
