// Package install_test runs install.sh against a fake GitHub release server.
package install_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

var platforms = [][2]string{{"darwin", "amd64"}, {"darwin", "arm64"}, {"linux", "amd64"}, {"linux", "arm64"}}

type release struct {
	Version string
	Files   map[string][]byte
}

func archiveName(version, goos, goarch string) string {
	return fmt.Sprintf("xme_%s_%s_%s.tar.gz", version, goos, goarch)
}

// newRelease builds GoReleaser-shaped archives whose fake xme prints "xme <version> <os>/<arch>".
func newRelease(t *testing.T, version string) release {
	t.Helper()
	files := map[string][]byte{}
	var sums []string
	for _, p := range platforms {
		script := fmt.Sprintf("#!/bin/sh\necho \"xme %s %s/%s\"\n", version, p[0], p[1])
		data := tarGz(t, map[string]string{"xme": script, "README.md": "readme\n"})
		name := archiveName(version, p[0], p[1])
		files[name] = data
		sum := sha256.Sum256(data)
		sums = append(sums, hex.EncodeToString(sum[:])+"  "+name)
	}
	sort.Strings(sums)
	files["checksums.txt"] = []byte(strings.Join(sums, "\n") + "\n")
	return release{Version: version, Files: files}
}

// editChecksums rewrites checksums.txt line by line; returning "" drops the line.
func (r release) editChecksums(edit func(line string) string) {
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

type server struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
}

func (s *server) requested(path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.requests {
		if r == path {
			return true
		}
	}
	return false
}

// serve exposes /download/v<ver>/<file>, and /latest redirecting to /tag/v<last release>.
func serve(t *testing.T, rels ...release) *server {
	t.Helper()
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.URL.Path)
		s.mu.Unlock()
		if r.URL.Path == "/latest" && len(rels) > 0 {
			http.Redirect(w, r, "/tag/v"+rels[len(rels)-1].Version, http.StatusFound)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/tag/") {
			_, _ = w.Write([]byte("release page"))
			return
		}
		for _, rel := range rels {
			prefix := "/download/v" + rel.Version + "/"
			if name, ok := strings.CutPrefix(r.URL.Path, prefix); ok {
				if data, ok := rel.Files[name]; ok {
					_, _ = w.Write(data)
					return
				}
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

// fakeUname returns a directory holding a uname that reports s for -s and m for -m.
func fakeUname(t *testing.T, s, m string) string {
	t.Helper()
	dir := t.TempDir()
	script := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\n  -m) echo %q ;;\n  *) echo %q ;;\nesac\n", m, s)
	if err := os.WriteFile(filepath.Join(dir, "uname"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runInstall(t *testing.T, env map[string]string, pathPrefix ...string) (stdout, stderr string, code int) {
	t.Helper()
	script, err := filepath.Abs("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", script)
	path := strings.Join(append(pathPrefix, os.Getenv("PATH")), string(os.PathListSeparator))
	cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + path, "TMPDIR=" + t.TempDir()}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err = cmd.Run()
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
	case err != nil:
		t.Fatal(err)
	}
	return out.String(), errb.String(), code
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}

func runBin(t *testing.T, path string) string {
	t.Helper()
	out, err := exec.Command(path, "version").Output()
	if err != nil {
		t.Fatalf("run %s: %v", path, err)
	}
	return strings.TrimSpace(string(out))
}

func assertNotInstalled(t *testing.T, dir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "xme")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("xme must not be installed in %s (stat err %v)", dir, err)
	}
}

func TestInstall_PinnedVersion(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"))
	dir := filepath.Join(t.TempDir(), "a", "b", "bin")
	out, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_INSTALL_DIR": dir,
	}, fakeUname(t, "Linux", "x86_64"))
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	if got := lastLine(out); got != "xme 1.2.3 linux/amd64" {
		t.Fatalf("last stdout line = %q", got)
	}
	if got := runBin(t, filepath.Join(dir, "xme")); got != "xme 1.2.3 linux/amd64" {
		t.Fatalf("installed binary prints %q", got)
	}
}

func TestInstall_VersionWithV(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"))
	dir := t.TempDir()
	out, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "v1.2.3", "XME_INSTALL_DIR": dir,
	}, fakeUname(t, "Linux", "x86_64"))
	if code != 0 || lastLine(out) != "xme 1.2.3 linux/amd64" {
		t.Fatalf("exit %d, stdout %q, stderr:\n%s", code, out, errOut)
	}
}

func TestInstall_RerunReplaces(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"), newRelease(t, "1.3.0"))
	dir := t.TempDir()
	uname := fakeUname(t, "Darwin", "arm64")
	for _, v := range []string{"1.2.3", "1.3.0"} {
		out, errOut, code := runInstall(t, map[string]string{
			"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": v, "XME_INSTALL_DIR": dir,
		}, uname)
		if want := "xme " + v + " darwin/arm64"; code != 0 || lastLine(out) != want {
			t.Fatalf("install %s: exit %d, stdout %q, stderr:\n%s", v, code, out, errOut)
		}
	}
	if got := runBin(t, filepath.Join(dir, "xme")); got != "xme 1.3.0 darwin/arm64" {
		t.Fatalf("installed binary prints %q", got)
	}
}

func TestInstall_ChecksumMismatch(t *testing.T) {
	rel := newRelease(t, "1.2.3")
	target := archiveName("1.2.3", "linux", "amd64")
	rel.editChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+target) {
			return strings.Repeat("0", 64) + "  " + target
		}
		return l
	})
	srv := serve(t, rel)
	dir := t.TempDir()
	_, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_INSTALL_DIR": dir,
	}, fakeUname(t, "Linux", "x86_64"))
	if code == 0 || !strings.Contains(errOut, "checksum") {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	assertNotInstalled(t, dir)
}

func TestInstall_ChecksumMissingEntry(t *testing.T) {
	rel := newRelease(t, "1.2.3")
	target := archiveName("1.2.3", "linux", "amd64")
	rel.editChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+target) {
			return ""
		}
		return l
	})
	srv := serve(t, rel)
	dir := t.TempDir()
	_, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_INSTALL_DIR": dir,
	}, fakeUname(t, "Linux", "x86_64"))
	if code == 0 || !strings.Contains(errOut, "checksum") {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	assertNotInstalled(t, dir)
}

func TestInstall_UnknownVersion(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"))
	dir := t.TempDir()
	_, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "9.9.9", "XME_INSTALL_DIR": dir,
	}, fakeUname(t, "Linux", "x86_64"))
	if code == 0 || !strings.Contains(errOut, "9.9.9") {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	assertNotInstalled(t, dir)
}

func TestInstall_Platforms(t *testing.T) {
	cases := []struct{ s, m, goos, goarch string }{
		{"Darwin", "arm64", "darwin", "arm64"},
		{"Darwin", "x86_64", "darwin", "amd64"},
		{"Linux", "aarch64", "linux", "arm64"},
		{"Linux", "x86_64", "linux", "amd64"},
		{"Linux", "amd64", "linux", "amd64"},
	}
	for _, c := range cases {
		t.Run(c.s+"_"+c.m, func(t *testing.T) {
			srv := serve(t, newRelease(t, "1.2.3"))
			out, errOut, code := runInstall(t, map[string]string{
				"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_INSTALL_DIR": t.TempDir(),
			}, fakeUname(t, c.s, c.m))
			want := fmt.Sprintf("xme 1.2.3 %s/%s", c.goos, c.goarch)
			if code != 0 || lastLine(out) != want {
				t.Fatalf("exit %d, stdout %q, stderr:\n%s", code, out, errOut)
			}
			if !srv.requested("/download/v1.2.3/" + archiveName("1.2.3", c.goos, c.goarch)) {
				t.Fatalf("archive for %s/%s not requested", c.goos, c.goarch)
			}
		})
	}
}

func TestInstall_UnsupportedPlatform(t *testing.T) {
	for _, c := range [][2]string{{"FreeBSD", "x86_64"}, {"Linux", "armv7l"}} {
		t.Run(c[0]+"_"+c[1], func(t *testing.T) {
			srv := serve(t, newRelease(t, "1.2.3"))
			dir := t.TempDir()
			_, errOut, code := runInstall(t, map[string]string{
				"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_INSTALL_DIR": dir,
			}, fakeUname(t, c[0], c[1]))
			if code == 0 || !strings.Contains(errOut, "unsupported") {
				t.Fatalf("exit %d, stderr:\n%s", code, errOut)
			}
			assertNotInstalled(t, dir)
		})
	}
}

func TestInstall_Latest(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"), newRelease(t, "1.3.0"))
	out, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_INSTALL_DIR": t.TempDir(),
	}, fakeUname(t, "Linux", "x86_64"))
	if code != 0 || lastLine(out) != "xme 1.3.0 linux/amd64" {
		t.Fatalf("exit %d, stdout %q, stderr:\n%s", code, out, errOut)
	}
}

func TestInstall_DefaultDirWritable(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"))
	sys := t.TempDir()
	_, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_SYSTEM_DIR": sys,
	}, fakeUname(t, "Linux", "x86_64"))
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	if got := runBin(t, filepath.Join(sys, "xme")); got != "xme 1.2.3 linux/amd64" {
		t.Fatalf("installed binary prints %q", got)
	}
}

// readOnlyDir returns a directory the current user cannot write; skipped as root.
func readOnlyDir(t *testing.T) string {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root can write any directory")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	return dir
}

func TestInstall_DefaultDirSudo(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"))
	sys := readOnlyDir(t)
	tools := t.TempDir()
	logFile := filepath.Join(tools, "sudo.log")
	fakeSudo := fmt.Sprintf("#!/bin/sh\n[ \"$1\" = -n ] && shift\necho \"$*\" >> %q\nchmod u+w %q\nexec \"$@\"\n", logFile, sys)
	sudo := filepath.Join(tools, "fake-sudo")
	if err := os.WriteFile(sudo, []byte(fakeSudo), 0o755); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_SYSTEM_DIR": sys, "XME_SUDO": sudo,
	}, fakeUname(t, "Linux", "x86_64"))
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	if got := runBin(t, filepath.Join(sys, "xme")); got != "xme 1.2.3 linux/amd64" {
		t.Fatalf("installed binary prints %q", got)
	}
	if data, err := os.ReadFile(logFile); err != nil || len(data) == 0 {
		t.Fatalf("sudo was not used (log %q, err %v)", data, err)
	}
}

func TestInstall_DefaultDirHomeFallback(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"))
	sys := readOnlyDir(t)
	home := t.TempDir()
	_, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_SYSTEM_DIR": sys,
		"XME_SUDO": "xme-no-such-sudo", "HOME": home,
	}, fakeUname(t, "Linux", "x86_64"))
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	if got := runBin(t, filepath.Join(home, ".local", "bin", "xme")); got != "xme 1.2.3 linux/amd64" {
		t.Fatalf("installed binary prints %q", got)
	}
	if !strings.Contains(errOut, ".local/bin") || !strings.Contains(errOut, "PATH") {
		t.Fatalf("missing PATH hint, stderr:\n%s", errOut)
	}
	assertNotInstalled(t, sys)
}

func TestInstall_Wget(t *testing.T) {
	if _, err := exec.LookPath("wget"); err != nil {
		t.Skip("wget not installed")
	}
	srv := serve(t, newRelease(t, "1.2.3"), newRelease(t, "1.3.0"))
	out, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_INSTALL_DIR": t.TempDir(), "XME_DOWNLOADER": "wget",
	}, fakeUname(t, "Linux", "x86_64"))
	if code != 0 || lastLine(out) != "xme 1.3.0 linux/amd64" {
		t.Fatalf("exit %d, stdout %q, stderr:\n%s", code, out, errOut)
	}
}

// failingSudo returns a sudo that always fails, like one needing a password without a terminal.
func failingSudo(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fake-sudo")
	if err := os.WriteFile(p, []byte("#!/bin/sh\necho 'sudo: a password is required' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestInstall_SudoUnusableWithoutTTYFallsBackHome(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"))
	sys := readOnlyDir(t)
	home := t.TempDir()
	_, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_SYSTEM_DIR": sys,
		"XME_SUDO": failingSudo(t), "XME_TTY": filepath.Join(home, "no-tty"), "HOME": home,
	}, fakeUname(t, "Linux", "x86_64"))
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	if got := runBin(t, filepath.Join(home, ".local", "bin", "xme")); got != "xme 1.2.3 linux/amd64" {
		t.Fatalf("installed binary prints %q", got)
	}
	assertNotInstalled(t, sys)
}

func TestInstall_SudoFailsWithTTYGivesHint(t *testing.T) {
	srv := serve(t, newRelease(t, "1.2.3"))
	sys := readOnlyDir(t)
	tty := filepath.Join(t.TempDir(), "tty")
	if err := os.WriteFile(tty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runInstall(t, map[string]string{
		"XME_DOWNLOAD_BASE": srv.URL, "XME_VERSION": "1.2.3", "XME_SYSTEM_DIR": sys,
		"XME_SUDO": failingSudo(t), "XME_TTY": tty,
	}, fakeUname(t, "Linux", "x86_64"))
	if code == 0 || !strings.Contains(errOut, "XME_INSTALL_DIR") {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	assertNotInstalled(t, sys)
}
