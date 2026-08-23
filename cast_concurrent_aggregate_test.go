package cast

import (
	"testing"

)

func TestCastConcurrentAggregate(t *testing.T) {
	values := make([]int, 1000); for i := range values { values[i]=1 }
	if got := castConcurrentAggregate(values); got != 1000 { t.Fatalf("sum=%d",got) }
}

func TestCastConcurrentAggregateHandlesEmptyInput(t *testing.T) {
	if got := castConcurrentAggregate(nil); got != 0 { t.Fatalf("empty sum=%d",got) }
}
