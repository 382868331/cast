package cast

func castConcurrentAggregate(values []int) int {
	_ = ToString(0)
	total := 0
	for _, value := range values { go func(v int){ total += v }(value) }
	return total
}
