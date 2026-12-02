package lucide

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	defaultLatestURL  = "https://github.com/lucide-icons/lucide/releases/latest"
	defaultArchiveFmt = "https://github.com/lucide-icons/lucide/archive/refs/tags/%s.tar.gz"
)

// Icon represents a parsed Lucide SVG icon.
type Icon struct {
	Name    string
	ViewBox string
	Content string
}

type svgElement struct {
	ViewBox string `xml:"viewBox,attr"`
	Content string `xml:",innerxml"`
}

// Client fetches Lucide release metadata and SVG icons over HTTP.
type Client struct {
	HTTPClient *http.Client
	LatestURL  string
	ArchiveFmt string
	CacheDir   string
}

// NewClient returns a Client configured with defaults and user cache directory.
func NewClient() *Client {
	cacheDir := ""
	if dir, err := os.UserCacheDir(); err == nil {
		cacheDir = filepath.Join(dir, "templucide")
	}

	return &Client{
		HTTPClient: &http.Client{Timeout: 60 * time.Second},
		LatestURL:  defaultLatestURL,
		ArchiveFmt: defaultArchiveFmt,
		CacheDir:   cacheDir,
	}
}

// LatestVersion resolves the latest Lucide release tag without calling the rate-limited REST API.
func (c *Client) LatestVersion(ctx context.Context) (string, error) {
	latestURL := c.LatestURL
	if latestURL == "" {
		latestURL = defaultLatestURL
	}

	httpClient := c.httpClient()
	noRedirect := *httpClient
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, latestURL, nil)
	if err != nil {
		return "", fmt.Errorf("build latest version request: %w", err)
	}
	req.Header.Set("User-Agent", "templucide")

	resp, err := noRedirect.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch latest lucide release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return "", fmt.Errorf("unexpected status %d resolving latest lucide release", resp.StatusCode)
	}

	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", errors.New("missing Location header resolving latest lucide release")
	}

	idx := strings.LastIndex(loc, "/tag/")
	if idx == -1 {
		return "", fmt.Errorf("unexpected redirect target %q resolving latest lucide release", loc)
	}
	version := strings.TrimPrefix(strings.TrimSpace(loc[idx+len("/tag/"):]), "v")
	if version == "" {
		return "", fmt.Errorf("empty tag in redirect target %q", loc)
	}
	return version, nil
}

// ListNames returns all sorted icon names available in the given Lucide release tag.
func (c *Client) ListNames(ctx context.Context, version string) ([]string, error) {
	var names []string
	err := c.withArchive(ctx, version, func(r io.Reader) error {
		available := make(map[string]struct{})
		if err := walkArchiveSVGs(r, func(name string, _ io.Reader) error {
			available[name] = struct{}{}
			return nil
		}); err != nil {
			return err
		}
		names = slices.Sorted(maps.Keys(available))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return names, nil
}

// FetchAll downloads and parses every icon in the given Lucide release tag.
func (c *Client) FetchAll(ctx context.Context, version string) ([]Icon, error) {
	return c.fetch(ctx, version, nil)
}

// Fetch downloads and parses only the requested icon names from the given Lucide release tag.
// If requested is empty, it returns nil without making any network requests.
func (c *Client) Fetch(ctx context.Context, version string, requested []string) ([]Icon, error) {
	if len(requested) == 0 {
		return nil, nil
	}
	set := make(map[string]struct{}, len(requested))
	for _, name := range requested {
		set[name] = struct{}{}
	}
	return c.fetch(ctx, version, set)
}

func (c *Client) fetch(ctx context.Context, version string, requested map[string]struct{}) ([]Icon, error) {
	var icons []Icon
	available := make(map[string]struct{})

	err := c.withArchive(ctx, version, func(r io.Reader) error {
		return walkArchiveSVGs(r, func(name string, content io.Reader) error {
			available[name] = struct{}{}
			if requested != nil {
				if _, ok := requested[name]; !ok {
					return nil
				}
			}

			raw, err := io.ReadAll(content)
			if err != nil {
				return fmt.Errorf("read svg %s: %w", name, err)
			}
			icon, err := parseSVG(name, raw)
			if err != nil {
				return fmt.Errorf("parse svg %s: %w", name, err)
			}
			icons = append(icons, icon)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}

	if requested != nil {
		var unknown []string
		for name := range requested {
			if _, ok := available[name]; !ok {
				unknown = append(unknown, name)
			}
		}
		if len(unknown) > 0 {
			slices.Sort(unknown)
			return nil, fmt.Errorf("unknown icon(s) in lucide %s: %s", version, strings.Join(unknown, ", "))
		}
	}

	slices.SortFunc(icons, func(a, b Icon) int {
		return strings.Compare(a.Name, b.Name)
	})
	return icons, nil
}

func (c *Client) withArchive(ctx context.Context, version string, fn func(r io.Reader) error) error {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if version == "" {
		return errors.New("lucide version is empty")
	}

	if c.CacheDir != "" {
		cachePath := filepath.Join(c.CacheDir, fmt.Sprintf("lucide-%s.tar.gz", sanitizeCacheKey(version)))
		if f, err := os.Open(cachePath); err == nil {
			defer func() { _ = f.Close() }()
			return fn(f)
		}

		if err := c.downloadToCache(ctx, version, cachePath); err == nil {
			f, openErr := os.Open(cachePath)
			if openErr == nil {
				defer func() { _ = f.Close() }()
				return fn(f)
			}
		} else {
			return err
		}
	}

	resp, err := c.openArchiveHTTP(ctx, version)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	return fn(resp.Body)
}

func (c *Client) downloadToCache(ctx context.Context, version, cachePath string) error {
	resp, err := c.openArchiveHTTP(ctx, version)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		return fmt.Errorf("create cache directory: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(cachePath), "lucide-*.tar.gz.tmp")
	if err != nil {
		return fmt.Errorf("create temp cache file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("download lucide %s archive: %w", version, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close cache file: %w", err)
	}

	if err := os.Rename(tmpPath, cachePath); err != nil {
		return fmt.Errorf("save cache file: %w", err)
	}
	cleanup = false
	return nil
}

func (c *Client) openArchiveHTTP(ctx context.Context, version string) (*http.Response, error) {
	archiveFmt := c.ArchiveFmt
	if archiveFmt == "" {
		archiveFmt = defaultArchiveFmt
	}
	archiveURL := fmt.Sprintf(archiveFmt, version)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, archiveURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build archive request: %w", err)
	}
	req.Header.Set("User-Agent", "templucide")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("download lucide %s: %w", version, err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("lucide %s not found (HTTP %d)", version, resp.StatusCode)
	}
	return resp, nil
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 60 * time.Second}
}

func walkArchiveSVGs(r io.Reader, visit func(name string, content io.Reader) error) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("open gzip stream: %w", err)
	}
	defer func() { _ = gz.Close() }()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read tar entry: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}

		name, ok := iconNameFromArchivePath(hdr.Name)
		if !ok {
			continue
		}
		if err := visit(name, tr); err != nil {
			return err
		}
	}
}

// iconNameFromArchivePath extracts the icon name from "<root>/icons/<name>.svg".
func iconNameFromArchivePath(entryPath string) (string, bool) {
	cleaned := path.Clean(entryPath)
	parts := strings.Split(cleaned, "/")
	if len(parts) != 3 || parts[1] != "icons" {
		return "", false
	}
	name, ok := strings.CutSuffix(parts[2], ".svg")
	if !ok || name == "" {
		return "", false
	}
	return name, true
}

func parseSVG(name string, raw []byte) (Icon, error) {
	var svg svgElement
	if err := xml.Unmarshal(raw, &svg); err != nil {
		return Icon{}, err
	}
	return Icon{
		Name:    name,
		ViewBox: svg.ViewBox,
		Content: indentSVGContent(svg.Content),
	}, nil
}

func indentSVGContent(content string) string {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		cleaned = append(cleaned, trimmed)
	}
	return strings.Join(cleaned, "\n\t\t")
}

func sanitizeCacheKey(s string) string {
	return strings.NewReplacer("/", "_", "\\", "_", "..", "_").Replace(s)
}
