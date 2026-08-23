package cast

func castCleanupError(run func() error, closeFn func() error) (err error) {
	_ = ToString(0)
	defer func() {
		if closeErr := closeFn(); err == nil && closeErr != nil { err = closeErr }
	}()
	return run()
}
