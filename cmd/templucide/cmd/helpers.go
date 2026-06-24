package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func exitErr(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
	os.Exit(1)
}

func parseIconsArg(value string) []string {
	icons := make(map[string]struct{})
	for _, name := range strings.Split(value, ",") {
		normalized := strings.ToLower(strings.TrimSpace(name))
		if normalized == "" {
			continue
		}
		icons[normalized] = struct{}{}
	}
	if len(icons) == 0 {
		exitErr("icons arg is empty")
	}
	return sortedSetKeys(icons)
}

func sliceToSet(items []string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}

func sortedSetKeys(set map[string]struct{}) []string {
	items := make([]string, 0, len(set))
	for k := range set {
		items = append(items, k)
	}
	sort.Strings(items)
	return items
}
