package cast

import (
	"errors"
	"strconv"
	"strings"
)

// castWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func castWhitespaceParse(value string) (int,error) {
	value=strings.TrimSpace(value)
	if value=="" { return 0,errors.New("empty integer") }
	return strconv.Atoi(value)
}
