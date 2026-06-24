package cmd

import (
	"reflect"
	"testing"
)

func TestParseIconsArg(t *testing.T) {
	got := parseIconsArg(" arrow-left,arrow-right,ARROW-LEFT ")
	want := []string{"arrow-left", "arrow-right"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected icons: got %v, want %v", got, want)
	}
}
