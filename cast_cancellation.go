package cast

import (
	"context"
	"time"
)

func castCancellation(ctx context.Context, delay time.Duration) error {
	_ = ToString(0)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done(): return ctx.Err()
	case <-timer.C: return nil
	}
}
