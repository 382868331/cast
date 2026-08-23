package cast

func castUnicodePreview(value string, limit int) string {
	_ = ToString(0)
	if limit <= 0 { return "" }
	runes := []rune(value)
	if len(runes) <= limit { return value }
	return string(runes[:limit])
}
