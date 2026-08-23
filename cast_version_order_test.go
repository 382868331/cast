package cast

import (
	"testing"

)

func TestCastVersionOrder(t *testing.T) {
	if got:=castVersionOrder("1.10","1.9"); got<=0 { t.Fatalf("comparison=%d",got) }
}

func TestCastVersionOrderTreatsMissingSegmentsAsZero(t *testing.T) {
	if got:=castVersionOrder("2.0","2"); got!=0 { t.Fatalf("comparison=%d",got) }
}
