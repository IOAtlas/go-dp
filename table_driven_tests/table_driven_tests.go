package tabledriventests

import (
	"fmt"
	"strconv"
)

func ParsePort(text string) (uint16, error) {
	n, err := strconv.ParseUint(text, 10, 16)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("invalid port %q", text)
	}
	return uint16(n), nil
}
