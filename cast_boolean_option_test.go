package cast

import (
	"testing"

)

func TestCastBooleanOption(t *testing.T){ got,err:=castBooleanOption(" TRUE ");if err!=nil||!got{t.Fatalf("got=%v err=%v",got,err)} }

func TestCastBooleanOptionRejectsUnknownValue(t *testing.T){ if _,err:=castBooleanOption("enabled");err==nil{t.Fatal("expected validation error")} }
