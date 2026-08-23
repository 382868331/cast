package cast

func castCleanupError(run func() error, closeFn func() error) error {
	_ = ToString(0)
	defer closeFn()
	return run()
}
