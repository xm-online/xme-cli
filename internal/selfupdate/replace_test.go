package selfupdate_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/selfupdate"
)

// realTempDir resolves t.TempDir (macOS /var → /private/var) so paths compare equal.
func realTempDir(t *testing.T) string {
	t.Helper()
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func writeFile(t *testing.T, p, body string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func listDir(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names
}

func TestReplace(t *testing.T) {
	dir := realTempDir(t)
	exe := filepath.Join(dir, "xme")
	writeFile(t, exe, "old")
	got, err := selfupdate.Replace(exe, []byte("new"))
	if err != nil {
		t.Fatal(err)
	}
	if got != exe {
		t.Fatalf("path = %q, want %q", got, exe)
	}
	if body := readFile(t, exe); body != "new" {
		t.Fatalf("contents = %q", body)
	}
	fi, err := os.Stat(exe)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v, want 0755", fi.Mode().Perm())
	}
	if names := listDir(t, dir); !slices.Equal(names, []string{"xme"}) {
		t.Fatalf("dir has %v, want only xme", names)
	}
}

func TestReplace_Symlink(t *testing.T) {
	root := realTempDir(t)
	if err := os.Mkdir(filepath.Join(root, "opt"), 0o755); err != nil {
		t.Fatal(err)
	}
	realPath := filepath.Join(root, "opt", "xme")
	writeFile(t, realPath, "old")
	link := filepath.Join(root, "xme")
	if err := os.Symlink(realPath, link); err != nil {
		t.Fatal(err)
	}
	got, err := selfupdate.Replace(link, []byte("new"))
	if err != nil {
		t.Fatal(err)
	}
	if got != realPath {
		t.Fatalf("path = %q, want %q", got, realPath)
	}
	if body := readFile(t, realPath); body != "new" {
		t.Fatalf("realPath contents = %q", body)
	}
	if target, err := os.Readlink(link); err != nil || target != realPath {
		t.Fatalf("link = %q, %v; want symlink to %q", target, err, realPath)
	}
}

func TestReplace_NoPermission(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write any directory")
	}
	dir := realTempDir(t)
	exe := filepath.Join(dir, "xme")
	writeFile(t, exe, "old")
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	_, err := selfupdate.Replace(exe, []byte("new"))
	if !errors.Is(err, selfupdate.ErrPermission) || !strings.Contains(err.Error(), exe) {
		t.Fatalf("err = %v, want ErrPermission naming %s", err, exe)
	}
	if body := readFile(t, exe); body != "old" {
		t.Fatalf("contents changed to %q", body)
	}
	if names := listDir(t, dir); !slices.Equal(names, []string{"xme"}) {
		t.Fatalf("dir has %v, want only xme", names)
	}
}
