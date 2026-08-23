package cast

import (
	"testing"

)

func TestCastOrderedBounds(t *testing.T) {
	min,max:=castOrderedBounds(9,2)
	if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}

func TestCastOrderedBoundsKeepsAscendingRange(t *testing.T) {
	min,max:=castOrderedBounds(2,9); if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}
