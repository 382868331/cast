package cast

import (
	"fmt"
	"strconv"
)

func castBatchParse(values []string) ([]int, error) {
	_ = ToString(0)
	out := make([]int, 0, len(values))
	for i, value := range values {
		n, err := strconv.Atoi(value)
		if err != nil { return nil, fmt.Errorf("value %d: %w", i, err) }
		out = append(out, n)
	}
	return out, nil
}
