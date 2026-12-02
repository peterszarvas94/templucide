package config

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), DefaultPath)
	in := &Manifest{
		Output: "./web/icons",
		Lucide: "v1.86.0",
		Icons:  []string{" Search ", "arrow-left", "SEARCH"},
	}

	if err := Save(path, in); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	want := &Manifest{
		Output:   "./web/icons",
		Package:  "icons",
		Lucide:   "1.86.0",
		Registry: false,
		Icons:    []string{"arrow-left", "search"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestInferPackageName(t *testing.T) {
	cases := map[string]string{
		"./icons":                "icons",
		"internal/shared/icons":  "icons",
		"./my-ui-icons":          "myuiicons",
		"./123":                  "icons",
		"web/components/ui_icon": "ui_icon",
	}

	for in, want := range cases {
		if got := InferPackageName(in); got != want {
			t.Errorf("InferPackageName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidateErrors(t *testing.T) {
	cases := []Manifest{
		{Package: "icons", Lucide: "1.86.0"},
		{Output: "./icons", Package: "bad-pkg", Lucide: "1.86.0"},
		{Output: "./icons", Package: "icons"},
	}
	for _, m := range cases {
		if err := m.Validate(); err == nil {
			t.Errorf("expected validation error for %+v", m)
		}
	}
}
