package lucide

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLatestVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://github.com/lucide-icons/lucide/releases/tag/1.86.0", http.StatusFound)
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client(), LatestURL: srv.URL}
	got, err := client.LatestVersion(context.Background())
	if err != nil {
		t.Fatalf("LatestVersion failed: %v", err)
	}
	if got != "1.86.0" {
		t.Fatalf("got %q, want %q", got, "1.86.0")
	}
}

func TestFetchAndCache(t *testing.T) {
	archive := buildTestTarGz(t, map[string]string{
		"lucide-1.86.0/icons/search.svg": `<svg viewBox="0 0 24 24">
  <circle cx="11" cy="11" r="8" />
  <path d="m21 21-4.3-4.3" />
</svg>`,
		"lucide-1.86.0/icons/arrow-left.svg": `<svg viewBox="0 0 24 24">
  <path d="m12 19-7-7 7-7" />
</svg>`,
		"lucide-1.86.0/icons/search.json":       `{"tags": ["find"]}`,
		"lucide-1.86.0/icons/nested/ignore.svg": `<svg viewBox="0 0 24 24"></svg>`,
	})

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(archive)
	}))
	defer srv.Close()

	client := &Client{
		HTTPClient: srv.Client(),
		ArchiveFmt: srv.URL + "/%s.tar.gz",
		CacheDir:   t.TempDir(),
	}

	icons, err := client.Fetch(context.Background(), "1.86.0", []string{"search"})
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}
	if len(icons) != 1 || icons[0].Name != "search" || icons[0].ViewBox != "0 0 24 24" {
		t.Fatalf("unexpected icons: %+v", icons)
	}
	if !strings.Contains(icons[0].Content, "<circle cx=\"11\" cy=\"11\" r=\"8\" />\n\t\t<path d=\"m21 21-4.3-4.3\" />") {
		t.Fatalf("unexpected content indentation: %q", icons[0].Content)
	}

	// Second call should hit cache rather than the HTTP server.
	names, err := client.ListNames(context.Background(), "1.86.0")
	if err != nil {
		t.Fatalf("ListNames failed: %v", err)
	}
	if !reflect.DeepEqual(names, []string{"arrow-left", "search"}) {
		t.Fatalf("ListNames = %v, want [arrow-left search]", names)
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("expected 1 HTTP hit with caching, got %d", got)
	}

	// Unknown icon error.
	_, err = client.Fetch(context.Background(), "1.86.0", []string{"search", "nope"})
	if err == nil || !strings.Contains(err.Error(), "unknown icon(s) in lucide 1.86.0: nope") {
		t.Fatalf("expected unknown icon error, got %v", err)
	}
}

func TestFetchEmptySkipsHTTP(t *testing.T) {
	client := &Client{ArchiveFmt: "http://127.0.0.1:0/%s.tar.gz"}
	icons, err := client.Fetch(context.Background(), "1.86.0", nil)
	if err != nil {
		t.Fatalf("expected nil error for empty request, got %v", err)
	}
	if len(icons) != 0 {
		t.Fatalf("expected no icons, got %+v", icons)
	}
}

func buildTestTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	for name, body := range files {
		hdr := &tar.Header{
			Name:     name,
			Mode:     0o644,
			Size:     int64(len(body)),
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write tar header: %v", err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatalf("write tar body: %v", err)
		}
	}

	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	return buf.Bytes()
}
