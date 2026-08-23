package cast

import (
	"testing"

)

func TestCastOptionalInput(t *testing.T) {
	got := castOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}

func TestCastOptionalInputCopyIsIndependent(t *testing.T) {
	in := []string{"a", "b"}; got := castOptionalInput(&in); got[0] = "changed"
	if in[0] != "a" { t.Fatalf("copy aliases input: %#v", in) }
}
