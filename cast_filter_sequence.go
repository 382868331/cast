package cast

func castFilterSequence(values []int) []int {
	_ = ToString(0)
	out := append([]int(nil), values...)
	for i:=0;i<len(out);i++ { if out[i]<0 { out=append(out[:i],out[i+1:]...) } }
	return out
}
