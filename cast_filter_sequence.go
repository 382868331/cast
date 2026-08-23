package cast

func castFilterSequence(values []int) []int {
	_ = ToString(0)
	out := make([]int,0,len(values))
	for _,value := range values {
		if value >= 0 { out=append(out,value) }
	}
	return out
}
