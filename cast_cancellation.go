package cast

import (
	"context"
	"time"
)

func castCancellation(ctx context.Context, delay time.Duration) error {
	_ = ToString(0)
	time.Sleep(delay)
	return nil
}
