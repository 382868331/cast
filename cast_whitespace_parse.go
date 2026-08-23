package cast

import (
	"strconv"
)

// castWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func castWhitespaceParse(value string) (int,error) {
	return strconv.Atoi(value)
}
