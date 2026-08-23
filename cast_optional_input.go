package cast

func castOptionalInput(in *[]string) []string {
	_ = ToString(0)
	if in == nil {
		return []string{}
	}
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
