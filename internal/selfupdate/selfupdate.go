// Package selfupdate finds, downloads and verifies xme releases published on GitHub, and replaces
// the running binary. It never calls the GitHub API: the latest version comes from the redirect of
// <base>/latest, assets from <base>/download/v<version>/.
package selfupdate

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"
)

// DefaultBaseURL is the GitHub releases page of xme.
const DefaultBaseURL = "https://github.com/xm-online/xme-cli/releases"

const (
	defaultTimeout = 60 * time.Second
	maxDownload    = 200 << 20 // bytes, per archive and per extracted binary
)

var (
	// ErrNotFound means the requested version or one of its assets does not exist.
	ErrNotFound = errors.New("release not found")
	// ErrChecksum means the archive is missing from checksums.txt or its SHA-256 differs.
	ErrChecksum = errors.New("checksum verification failed")
	// ErrNoRelease means <base>/latest does not redirect to a release tag.
	ErrNoRelease = errors.New("no published release")
)

// Client talks to the releases page. A nil HTTP means a client with a 60 s timeout; an empty
// BaseURL means DefaultBaseURL; MaxBytes caps each download and the extracted binary (0 means
// 200 MiB).
type Client struct {
	HTTP     *http.Client
	BaseURL  string
	MaxBytes int64
}

func (c Client) maxBytes() int64 {
	if c.MaxBytes <= 0 {
		return maxDownload
	}
	return c.MaxBytes
}

func (c Client) base() string {
	if c.BaseURL == "" {
		return DefaultBaseURL
	}
	return strings.TrimSuffix(c.BaseURL, "/")
}

func (c Client) http() *http.Client {
	if c.HTTP == nil {
		return &http.Client{Timeout: defaultTimeout}
	}
	return c.HTTP
}

// Latest returns the latest release version (without "v").
func (c Client) Latest(ctx context.Context) (string, error) {
	hc := *c.http()
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	url := c.base() + "/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("resolve latest release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= http.StatusInternalServerError {
		return "", fmt.Errorf("resolve latest release: %s: HTTP %d", url, resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	i := strings.LastIndex(loc, "/tag/v")
	if i < 0 {
		return "", fmt.Errorf("%w at %s", ErrNoRelease, url)
	}
	v, err := Normalize(loc[i+len("/tag/v"):])
	if err != nil {
		return "", fmt.Errorf("%w at %s: %w", ErrNoRelease, url, err)
	}
	return v, nil
}

// Download fetches the release archive for goos/goarch, verifies it against checksums.txt and
// returns the xme binary it contains.
func (c Client) Download(ctx context.Context, version, goos, goarch string) ([]byte, error) {
	dir := fmt.Sprintf("%s/download/v%s", c.base(), version)
	name := fmt.Sprintf("xme_%s_%s_%s.tar.gz", version, goos, goarch)
	archive, err := c.get(ctx, dir+"/"+name)
	if err != nil {
		return nil, err
	}
	sums, err := c.get(ctx, dir+"/checksums.txt")
	if err != nil {
		return nil, err
	}
	if err := verify(archive, name, sums); err != nil {
		return nil, err
	}
	bin, err := extract(archive, c.maxBytes())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return bin, nil
}

func (c Client) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, fmt.Errorf("%w: %s", ErrNotFound, url)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}
	return readCapped(resp.Body, url, c.maxBytes())
}

func readCapped(r io.Reader, what string, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", what, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("read %s: larger than %d bytes", what, limit)
	}
	return data, nil
}

func verify(archive []byte, name string, sums []byte) error {
	var want string
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[1] == name {
			want = f[0]
			break
		}
	}
	if want == "" {
		return fmt.Errorf("%w: %s not listed in checksums.txt", ErrChecksum, name)
	}
	sum := sha256.Sum256(archive)
	if got := hex.EncodeToString(sum[:]); !strings.EqualFold(got, want) {
		return fmt.Errorf("%w: %s: want %s, got %s", ErrChecksum, name, want, got)
	}
	return nil
}

func extract(archive []byte, limit int64) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("open archive: %w", err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("archive has no xme binary")
		}
		if err != nil {
			return nil, fmt.Errorf("read archive: %w", err)
		}
		if h.Typeflag == tar.TypeReg && path.Clean(h.Name) == "xme" {
			return readCapped(tr, "xme from archive", limit)
		}
	}
}
