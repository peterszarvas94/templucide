//go:build integration

package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIWorkflowIntegration(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "templucide.json")

	assertCommandContains(t, runCLI(t, "help"), "Available Commands:")
	assertCommandContains(t, runCLI(t, "version"), "templucide version ")

	assertCommandContains(t, runCLI(t, "-c", cfgPath, "init", "--output", "./icons"), "Initialized ")
	assertCommandContains(t, runCLI(t, "-c", cfgPath, "list"), "Total: 0")
	assertCommandContains(t, runCLI(t, "-c", cfgPath, "add", "arrow-left", "arrow-right"), "Added 2 icon(s). Before: 0, After: 2")

	listAfterAdd := runCLI(t, "-c", cfgPath, "list")
	assertCommandContains(t, listAfterAdd, "arrow-left")
	assertCommandContains(t, listAfterAdd, "arrow-right")
	assertCommandContains(t, listAfterAdd, "Total: 2")

	assertCommandContains(t, runCLI(t, "-c", cfgPath, "remove", "arrow-left"), "Removed 1 icon(s). Before: 2, After: 1")

	listAfterRemove := runCLI(t, "-c", cfgPath, "list")
	assertCommandContains(t, listAfterRemove, "arrow-right")
	assertCommandNotContains(t, listAfterRemove, "arrow-left")
	assertCommandContains(t, listAfterRemove, "Total: 1")

	assertCommandContains(t, runCLI(t, "-c", cfgPath, "sync"), "Synced 1 icon(s)")
	assertCommandContains(t, runCLI(t, "-c", cfgPath, "remove", "--all"), "Removed all icons. Before: 1, After: 0")
	assertCommandContains(t, runCLI(t, "-c", cfgPath, "list"), "Total: 0")
}

func runCLI(t *testing.T, args ...string) string {
	t.Helper()

	cmd := exec.Command("go", append([]string{"run", "."}, args...)...)
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command failed: go run . %s\nerror: %v\noutput:\n%s", strings.Join(args, " "), err, string(out))
	}
	return string(out)
}

func assertCommandContains(t *testing.T, output, needle string) {
	t.Helper()
	if !strings.Contains(output, needle) {
		t.Fatalf("expected output to contain %q\nactual output:\n%s", needle, output)
	}
}

func assertCommandNotContains(t *testing.T, output, needle string) {
	t.Helper()
	if strings.Contains(output, needle) {
		t.Fatalf("expected output not to contain %q\nactual output:\n%s", needle, output)
	}
}
