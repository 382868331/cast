package cast

import (
	"testing"

)

func TestCastOwnedCache(t *testing.T){ c:=NEWCastOwnedCache();in:=[]byte("abc");c.Put("k",in);in[0]='x';if got:=string(c.Get("k"));got!="abc"{t.Fatalf("cached=%q",got)} }

func TestCastOwnedCacheReturnsIndependentCopy(t *testing.T){ c:=NEWCastOwnedCache();c.Put("k",[]byte("abc"));got:=c.Get("k");got[0]='x';if again:=string(c.Get("k"));again!="abc"{t.Fatalf("cached=%q",again)} }
