package cast

import (
	"testing"
	"time"
)

func TestCastWorkerLifecycle(t *testing.T) {
	stop:=make(chan struct{}); done:=castWorkerLifecycle(stop); close(stop)
	select { case <-done: case <-time.After(50*time.Millisecond): t.Fatal("worker did not stop") }
}
