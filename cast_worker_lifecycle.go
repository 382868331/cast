package cast

import (
	"time"
)

func castWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_ = ToString(0)
	done:=make(chan struct{})
	go func(){ for { time.Sleep(time.Millisecond) } }()
	return done
}
