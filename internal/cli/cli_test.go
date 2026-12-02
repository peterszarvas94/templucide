package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/peterszarvas94/templucide/internal/config"
	"github.com/peterszarvas94/templucide/internal/lucide"
)

func TestFullCLIWorkflow(t *testing.T) {
	srv := newMockLucideServer(t, "1.86.0", map[string]map[string]string{
		"1.85.0": {
			"arrow-left": `<svg viewBox="0 0 24 24"><path d="m12 19-7-7 7-7" /></svg>`,
			"search":     `<svg viewBox="0 0 24 24"><circle cx="11" cy="11" r="8" /></svg>`,
		},
		"1.86.0": {
			"arrow-left":  `<svg viewBox="0 0 24 24"><path d="m12 19-7-7 7-7" /></svg>`,
			"arrow-right": `<svg viewBox="0 0 24 24"><path d="M5 12h14" /></svg>`,
			"search":      `<svg viewBox="0 0 24 24"><circle cx="11" cy="11" r="8" /></svg>`,
		},
	})
	defer srv.Close()

	client := &lucide.Client{
		HTTPClient: srv.Client(),
		LatestURL:  srv.URL + "/releases/latest",
		ArchiveFmt: srv.URL + "/archive/%s.tar.gz",
		CacheDir:   t.TempDir(),
	}

	workDir := t.TempDir()
	cfgPath := filepath.Join(workDir, config.DefaultPath)

	// init pinned to 1.85.0
	out := mustRun(t, client, "-c", cfgPath, "init", "--output", "./ui/icons", "--lucide", "1.85.0")
	assertContains(t, out, "lucide: 1.85.0")
	assertContains(t, out, "package: icons")

	// list empty
	out = mustRun(t, client, "-c", cfgPath, "list")
	assertContains(t, out, "Total: 0")

	// list --available
	out = mustRun(t, client, "-c", cfgPath, "list", "--available")
	assertContains(t, out, "arrow-left")
	assertContains(t, out, "Total: 2")

	// add unknown icon in 1.85.0 fails without modifying manifest
	_, err := runCLI(client, "-c", cfgPath, "add", "arrow-right")
	if err == nil || !strings.Contains(err.Error(), "unknown icon(s) in lucide 1.85.0: arrow-right") {
		t.Fatalf("expected unknown icon error, got %v", err)
	}
	m, err := config.Load(cfgPath)
	if err != nil || len(m.Icons) != 0 {
		t.Fatalf("expected manifest unchanged after failed add, got %+v, err=%v", m, err)
	}

	// add variadic + comma args
	out = mustRun(t, client, "-c", cfgPath, "add", "search", "arrow-left,search")
	assertContains(t, out, "Added 2 icon(s). Before: 0, After: 2")

	// update to latest (1.86.0)
	out = mustRun(t, client, "-c", cfgPath, "update")
	assertContains(t, out, "Updated lucide 1.85.0 -> 1.86.0 (2 icon(s))")

	// now arrow-right exists in 1.86.0
	out = mustRun(t, client, "-c", cfgPath, "add", "arrow-right")
	assertContains(t, out, "Added 1 icon(s). Before: 2, After: 3")

	// sync
	out = mustRun(t, client, "-c", cfgPath, "sync")
	assertContains(t, out, "Synced 3 icon(s) (lucide 1.86.0)")

	// remove one
	out = mustRun(t, client, "-c", cfgPath, "remove", "arrow-left")
	assertContains(t, out, "Removed 1 icon(s). Before: 3, After: 2")

	// add --all
	out = mustRun(t, client, "-c", cfgPath, "add", "--all")
	assertContains(t, out, "Added all icons. Before: 2, After: 3")

	// remove --all
	out = mustRun(t, client, "-c", cfgPath, "remove", "--all")
	assertContains(t, out, "Removed all icons. Before: 3, After: 0")

	// version
	out = mustRun(t, client, "version")
	assertContains(t, out, "templucide version ")
}

func TestMigrateCommand(t *testing.T) {
	srv := newMockLucideServer(t, "1.86.0", map[string]map[string]string{
		"1.86.0": {
			"arrow-left": `<svg viewBox="0 0 24 24"><path d="m12 19-7-7 7-7" /></svg>`,
			"search":     `<svg viewBox="0 0 24 24"><circle cx="11" cy="11" r="8" /></svg>`,
		},
	})
	defer srv.Close()

	client := &lucide.Client{
		HTTPClient: srv.Client(),
		LatestURL:  srv.URL + "/releases/latest",
		ArchiveFmt: srv.URL + "/archive/%s.tar.gz",
		CacheDir:   t.TempDir(),
	}

	rootDir := t.TempDir()
	iconsDir := filepath.Join(rootDir, "internal", "icons")
	if err := os.MkdirAll(iconsDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	legacyRegistry := `package myicons
type IconName string
const (
	IconArrowLeft IconName = "arrow-left"
	IconSearch IconName = "search"
)
`
	regPath := filepath.Join(iconsDir, "registry.templ")
	regGenPath := filepath.Join(iconsDir, "registry_templ.go")
	if err := os.WriteFile(regPath, []byte(legacyRegistry), 0o644); err != nil {
		t.Fatalf("write legacy registry: %v", err)
	}
	if err := os.WriteFile(regGenPath, []byte("package myicons\n"), 0o644); err != nil {
		t.Fatalf("write legacy registry_templ.go: %v", err)
	}

	cfgPath := filepath.Join(rootDir, config.DefaultPath)
	out := mustRun(t, client, "-c", cfgPath, "migrate", iconsDir, "--registry")
	assertContains(t, out, "Migrated 2 icon(s)")

	// Old registry files should be removed.
	if _, err := os.Stat(regPath); !os.IsNotExist(err) {
		t.Fatalf("expected registry.templ to be removed")
	}
	if _, err := os.Stat(regGenPath); !os.IsNotExist(err) {
		t.Fatalf("expected registry_templ.go to be removed")
	}

	// New manifest and icons.templ should exist and match.
	m, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load migrated config: %v", err)
	}
	if m.Package != "myicons" || m.Lucide != "1.86.0" || !m.Registry || len(m.Icons) != 2 {
		t.Fatalf("unexpected migrated manifest: %+v", m)
	}

	raw, err := os.ReadFile(filepath.Join(iconsDir, "icons.templ"))
	if err != nil {
		t.Fatalf("read migrated icons.templ: %v", err)
	}
	assertContains(t, string(raw), "package myicons")
	assertContains(t, string(raw), "var ByName = map[string]Icon{")
	assertContains(t, string(raw), "templ Search(attrs ...templ.Attributes)")
}

func newMockLucideServer(t *testing.T, latest string, releases map[string]map[string]string) *httptest.Server {
	t.Helper()
	archives := make(map[string][]byte, len(releases))
	for ver, icons := range releases {
		archives[ver] = buildTarGz(t, ver, icons)
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/releases/latest" {
			http.Redirect(w, r, "https://github.com/lucide-icons/lucide/releases/tag/"+latest, http.StatusFound)
			return
		}
		if ver, ok := strings.CutPrefix(r.URL.Path, "/archive/"); ok {
			ver = strings.TrimSuffix(ver, ".tar.gz")
			if data, exists := archives[ver]; exists {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(data)
				return
			}
		}
		http.NotFound(w, r)
	}))
}

func buildTarGz(t *testing.T, ver string, icons map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, svg := range icons {
		hdr := &tar.Header{
			Name:     "lucide-" + ver + "/icons/" + name + ".svg",
			Mode:     0o644,
			Size:     int64(len(svg)),
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("tar header: %v", err)
		}
		if _, err := tw.Write([]byte(svg)); err != nil {
			t.Fatalf("tar write: %v", err)
		}
	}
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func runCLI(client *lucide.Client, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := NewRootCmdWithClient(client)
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return stdout.String(), err
}

func mustRun(t *testing.T, client *lucide.Client, args ...string) string {
	t.Helper()
	out, err := runCLI(client, args...)
	if err != nil {
		t.Fatalf("command %v failed: %v\noutput:\n%s", args, err, out)
	}
	return out
}

func assertContains(t *testing.T, output, needle string) {
	t.Helper()
	if !strings.Contains(output, needle) {
		t.Fatalf("expected output to contain %q\nactual:\n%s", needle, output)
	}
}
