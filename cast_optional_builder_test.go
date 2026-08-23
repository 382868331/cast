package cast

import (
	"testing"

)

func TestCastOptionalBuilder(t *testing.T) {
	if got:=castOptionalBuilder(2); got!=3 { t.Fatalf("value=%d",got) }
}

func TestCastOptionalBuilderClampsNegativeInput(t *testing.T) {
	if got:=castOptionalBuilder(-2); got!=0 { t.Fatalf("value=%d",got) }
}
