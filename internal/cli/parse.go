package cli

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// parseIconArgs accepts space-separated args and/or comma-separated lists.
func parseIconArgs(args []string) ([]string, error) {
	set := make(map[string]struct{})
	for _, arg := range args {
		for _, part := range strings.Split(arg, ",") {
			name := strings.ToLower(strings.TrimSpace(part))
			if name == "" {
				continue
			}
			set[name] = struct{}{}
		}
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("no icon names provided")
	}
	return slices.Sorted(maps.Keys(set)), nil
}

func sliceToSet(items []string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}
