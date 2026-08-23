package cast

import (
	"testing"

)

func TestCastOptionalInput(t *testing.T) {
	got := castOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}
