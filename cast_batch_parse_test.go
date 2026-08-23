package cast

import (
	"testing"
	"reflect"
)

func TestCastBatchParse(t *testing.T) {
	got, err := castBatchParse([]string{"10","bad","30"})
	if err == nil || got != nil { t.Fatalf("got=%v err=%v", got, err) }
}
