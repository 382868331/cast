package cast

import (
	"testing"
	"unicode/utf8"
)

func TestCastUnicodePreview(t *testing.T) {
	got := castUnicodePreview("Go世界",3)
	if !utf8.ValidString(got) || got!="Go世" { t.Fatalf("value=%q valid=%v",got,utf8.ValidString(got)) }
}

func TestCastUnicodePreviewKeepsShortText(t *testing.T) {
	if got:=castUnicodePreview("世界",5); got!="世界" { t.Fatalf("value=%q",got) }
}
