package cast

import (
	"testing"

)

func TestCastWhitespaceParse(t *testing.T) {
	got,err:=castWhitespaceParse(" 42 ")
	if err!=nil || got!=42 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestCastWhitespaceParseRejectsWhitespaceOnly(t *testing.T) {
	if _,err:=castWhitespaceParse(" \n\t"); err==nil { t.Fatal("expected empty error") }
}
