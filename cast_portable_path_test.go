package cast

import (
	"testing"

)

func TestCastPortablePath(t *testing.T) {
	if got:=castPortablePath("api/v1","items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}

func TestCastPortablePathCleansRepeatedSeparators(t *testing.T) {
	if got:=castPortablePath("api//v1/","/items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}
