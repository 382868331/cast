package cast

import (
	"testing"

)

func TestCastOptionalBuilder(t *testing.T) {
	if got:=castOptionalBuilder(2); got!=3 { t.Fatalf("value=%d",got) }
}
