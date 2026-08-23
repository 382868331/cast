package cast

import (
	"testing"

)

func TestCastPortableInteger(t *testing.T) {
	got,err:=castPortableInteger("4294967296")
	if err!=nil || got!=4294967296 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestCastPortableIntegerRejectsInvalidText(t *testing.T) {
	if _,err:=castPortableInteger("4x"); err==nil { t.Fatal("expected parse error") }
}
