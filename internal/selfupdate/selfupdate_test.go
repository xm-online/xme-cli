package selfupdate_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/selfupdate"
)

var platforms = [][2]string{{"darwin", "amd64"}, {"darwin", "arm64"}, {"linux", "amd64"}, {"linux", "arm64"}}

func archiveName(version, goos, goarch string) string {
	return fmt.Sprintf("xme_%s_%s_%s.tar.gz", version, goos, goarch)
}

func fakeBinary(version, goos, goarch string) string {
	return fmt.Sprintf("#!/bin/sh\necho \"xme %s %s/%s\"\n", version, goos, goarch)
}

// release is a fake GoReleaser release: archives for every platform plus checksums.txt.
type release struct {
	Version string
	Files   map[string][]byte
}

func newRelease(t *testing.T, version string) release {
	t.Helper()
	files := map[string][]byte{}
	var sums []string
	for _, p := range platforms {
		name := archiveName(version, p[0], p[1])
		data := tarGz(t, map[string]string{"xme": fakeBinary(version, p[0], p[1]), "README.md": "readme\n"})
		files[name] = data
		sum := sha256.Sum256(data)
		sums = append(sums, hex.EncodeToString(sum[:])+"  "+name)
	}
	sort.Strings(sums)
	files["checksums.txt"] = []byte(strings.Join(sums, "\n") + "\n")
	return release{Version: version, Files: files}
}

// setArchive replaces one archive and keeps checksums.txt consistent with it.
func (r release) setArchive(t *testing.T, name string, data []byte) {
	t.Helper()
	r.Files[name] = data
	sum := sha256.Sum256(data)
	r.editChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+name) {
			return hex.EncodeToString(sum[:]) + "  " + name
		}
		return l
	})
}

func (r release) editChecksums(edit func(string) string) {
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(r.Files["checksums.txt"])), "\n") {
		if l = edit(l); l != "" {
			out = append(out, l)
		}
	}
	r.Files["checksums.txt"] = []byte(strings.Join(out, "\n") + "\n")
}

func tarGz(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range entries {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// serve exposes /download/v<ver>/<file> and /latest → latestTo.
func serve(t *testing.T, latestTo string, rels ...release) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			http.Redirect(w, r, latestTo, http.StatusFound)
			return
		}
		for _, rel := range rels {
			if name, ok := strings.CutPrefix(r.URL.Path, "/download/v"+rel.Version+"/"); ok {
				if data, ok := rel.Files[name]; ok {
					_, _ = w.Write(data)
					return
				}
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func client(srv *httptest.Server) selfupdate.Client {
	return selfupdate.Client{HTTP: srv.Client(), BaseURL: srv.URL}
}

func TestLatest(t *testing.T) {
	srv := serve(t, "/tag/v0.0.7", newRelease(t, "0.0.6"), newRelease(t, "0.0.7"))
	got, err := client(srv).Latest(context.Background())
	if err != nil || got != "0.0.7" {
		t.Fatalf("Latest() = %q, %v; want 0.0.7", got, err)
	}
}

func TestLatest_NoRelease(t *testing.T) {
	srv := serve(t, "/releases")
	_, err := client(srv).Latest(context.Background())
	if !errors.Is(err, selfupdate.ErrNoRelease) {
		t.Fatalf("Latest() err = %v, want ErrNoRelease", err)
	}
}

func TestDownload(t *testing.T) {
	srv := serve(t, "/tag/v0.0.6", newRelease(t, "0.0.6"))
	got, err := client(srv).Download(context.Background(), "0.0.6", "linux", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	if want := fakeBinary("0.0.6", "linux", "arm64"); string(got) != want {
		t.Fatalf("Download() = %q, want %q", got, want)
	}
}

func TestDownload_NotFound(t *testing.T) {
	srv := serve(t, "/tag/v0.0.6", newRelease(t, "0.0.6"))
	_, err := client(srv).Download(context.Background(), "9.9.9", "linux", "arm64")
	if !errors.Is(err, selfupdate.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestDownload_ChecksumMismatch(t *testing.T) {
	rel := newRelease(t, "0.0.6")
	name := archiveName("0.0.6", "linux", "arm64")
	rel.editChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+name) {
			return strings.Repeat("0", 64) + "  " + name
		}
		return l
	})
	srv := serve(t, "/tag/v0.0.6", rel)
	_, err := client(srv).Download(context.Background(), "0.0.6", "linux", "arm64")
	if !errors.Is(err, selfupdate.ErrChecksum) {
		t.Fatalf("err = %v, want ErrChecksum", err)
	}
}

func TestDownload_ChecksumMissing(t *testing.T) {
	rel := newRelease(t, "0.0.6")
	name := archiveName("0.0.6", "linux", "arm64")
	rel.editChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+name) {
			return ""
		}
		return l
	})
	srv := serve(t, "/tag/v0.0.6", rel)
	_, err := client(srv).Download(context.Background(), "0.0.6", "linux", "arm64")
	if !errors.Is(err, selfupdate.ErrChecksum) {
		t.Fatalf("err = %v, want ErrChecksum", err)
	}
}

func TestDownload_NoBinaryInArchive(t *testing.T) {
	rel := newRelease(t, "0.0.6")
	name := archiveName("0.0.6", "linux", "arm64")
	rel.setArchive(t, name, tarGz(t, map[string]string{"README.md": "readme\n"}))
	srv := serve(t, "/tag/v0.0.6", rel)
	_, err := client(srv).Download(context.Background(), "0.0.6", "linux", "arm64")
	if err == nil || errors.Is(err, selfupdate.ErrChecksum) || !strings.Contains(err.Error(), name) {
		t.Fatalf("err = %v, want a non-checksum error naming %s", err, name)
	}
}
