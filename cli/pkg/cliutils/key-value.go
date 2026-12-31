package cliutils

import (
	"fmt"
	"strings"
)

func ParseKeyValues(lines []string) (map[string]string, error) {
	values := make(map[string]string)
	for i, l := range lines {
		key, value, found := strings.Cut(l, "=")
		if key == "" {
			return nil, fmt.Errorf("entry %d has no key, use key=value", i+1)
		}
		if !found {
			return nil, fmt.Errorf("entry %d is not in key=value format", i+1)
		}
		values[key] = value
	}
	return values, nil
}
