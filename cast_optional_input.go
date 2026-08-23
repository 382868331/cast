package cast

func castOptionalInput(in *[]string) []string {
	_ = ToString(0)
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
