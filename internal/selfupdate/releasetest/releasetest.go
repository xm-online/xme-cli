// Package releasetest fakes a GitHub releases page of xme for tests: GoReleaser-shaped archives
// whose fake xme prints "xme <version> <os>/<arch>", checksums.txt, and the /latest redirect.
package releasetest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
)

// Platforms are the os/arch pairs every fake release carries.
var Platforms = [][2]string{{"darwin", "amd64"}, {"darwin", "arm64"}, {"linux", "amd64"}, {"linux", "arm64"}}

// ArchiveName is the GoReleaser archive name for version (without "v") and goos/goarch.
func ArchiveName(version, goos, goarch string) string {
	return fmt.Sprintf("xme_%s_%s_%s.tar.gz", version, goos, goarch)
}

// Binary is the content of the fake xme inside an archive.
func Binary(version, goos, goarch string) string {
	return fmt.Sprintf("#!/bin/sh\necho \"xme %s %s/%s\"\n", version, goos, goarch)
}

// Release is one fake release: file name → content.
type Release struct {
	Version string
	Files   map[string][]byte
}

// New builds a release with archives for all Platforms and a matching checksums.txt.
func New(version string) Release {
	r := Release{Version: version, Files: map[string][]byte{}}
	var sums []string
	for _, p := range Platforms {
		name := ArchiveName(version, p[0], p[1])
		data := TarGz(map[string]string{"xme": Binary(version, p[0], p[1]), "README.md": "readme\n"})
		r.Files[name] = data
		sums = append(sums, sha(data)+"  "+name)
	}
	sort.Strings(sums)
	r.Files["checksums.txt"] = []byte(strings.Join(sums, "\n") + "\n")
	return r
}

// SetArchive replaces an archive and keeps its checksums.txt line in sync.
func (r Release) SetArchive(name string, data []byte) {
	r.Files[name] = data
	r.EditChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+name) {
			return sha(data) + "  " + name
		}
		return l
	})
}

// EditChecksums rewrites checksums.txt line by line; returning "" drops the line.
func (r Release) EditChecksums(edit func(line string) string) {
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(r.Files["checksums.txt"])), "\n") {
		if l = edit(l); l != "" {
			out = append(out, l)
		}
	}
	r.Files["checksums.txt"] = []byte(strings.Join(out, "\n") + "\n")
}

// TarGz builds a tar.gz with executable regular files.
func TarGz(entries map[string]string) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	names := make([]string, 0, len(entries))
	for n := range entries {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		body := entries[name]
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(body))
	}
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Server serves /download/v<version>/<file> for the given releases and redirects /latest to
// LatestTo. It records request paths.
type Server struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
}

// NewServer starts the fake releases page; the caller closes it.
func NewServer(latestTo string, rels ...Release) *Server {
	s := &Server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.URL.Path)
		s.mu.Unlock()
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
	return s
}

// Requests returns the request paths seen so far.
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.requests...)
}
