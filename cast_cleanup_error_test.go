package cast

import (
	"testing"
	"errors"
)

func TestCastCleanupError(t *testing.T) {
	want := errors.New("close failed")
	if err := castCleanupError(func() error{return nil}, func() error{return want}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}

func TestCastCleanupErrorKeepsPrimaryError(t *testing.T) {
	want := errors.New("run failed")
	if err := castCleanupError(func() error{return want}, func() error{return errors.New("close")}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}
