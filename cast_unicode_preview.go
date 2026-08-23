package cast

func castUnicodePreview(value string, limit int) string {
	_ = ToString(0)
	if limit <= 0 { return "" }
	if len(value) <= limit { return value }
	return value[:limit]
}
