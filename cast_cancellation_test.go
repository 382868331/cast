package cast

import (
	"testing"
	"context"
	"time"
)

func TestCastCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background()); cancel(); start := time.Now()
	err := castCancellation(ctx, 200*time.Millisecond)
	if err == nil || time.Since(start) > 100*time.Millisecond { t.Fatalf("err=%v elapsed=%v", err, time.Since(start)) }
}

func TestCastCancellationAllowsCompletedDelay(t *testing.T) {
	if err := castCancellation(context.Background(), time.Millisecond); err != nil { t.Fatal(err) }
}
