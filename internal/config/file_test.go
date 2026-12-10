package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// dirWith copies a fixture into a fresh dir as config.yaml and returns the dir.
func dirWith(t *testing.T, fixture string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "config", fixture))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func wantReason(t *testing.T, err error, reason string) *Error {
	t.Helper()
	var ce *Error
	if !errors.As(err, &ce) || ce.Reason != reason || ce.Kind != KindGeneral {
		t.Fatalf("want general/%s, got %#v", reason, err)
	}
	return ce
}

func TestLoadAbsent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nope")
	f, err := Load(dir)
	if err != nil || f == nil || len(f.Profiles) != 0 || f.Current != "" {
		t.Fatalf("Load = %+v, %v", f, err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("Load must not create the folder")
	}
	empty := t.TempDir()
	if f, err := Load(empty); err != nil || len(f.Profiles) != 0 {
		t.Fatalf("folder without file: %+v, %v", f, err)
	}
	if _, err := os.Stat(filepath.Join(empty, "config.yaml")); !os.IsNotExist(err) {
		t.Fatal("Load must not create the file")
	}
}

func TestLoadV1Fixtures(t *testing.T) {
	fixtures, _ := filepath.Glob(filepath.Join("testdata", "config", "v1-*.yaml"))
	if len(fixtures) < 2 {
		t.Fatalf("expected v1 fixtures, got %v", fixtures)
	}
	for _, p := range fixtures {
		t.Run(filepath.Base(p), func(t *testing.T) {
			f, err := Load(dirWith(t, filepath.Base(p)))
			if err != nil {
				t.Fatal(err)
			}
			if f.Version != 1 || f.Current != "dev" || len(f.Profiles) == 0 || f.Profiles[0].Name != "dev" {
				t.Fatalf("unexpected %+v", f)
			}
		})
	}
	f, _ := Load(dirWith(t, "v1-valid.yaml"))
	if len(f.Profiles) != 2 || f.Profiles[1].Name != "prod" || f.Profiles[1].BaseURL != "https://prod.xme.example.test" {
		t.Fatalf("order or fields wrong: %+v", f.Profiles)
	}
}

func TestLoadDanglingCurrentIsNotAFileError(t *testing.T) {
	f, err := Load(dirWith(t, "dangling-current.yaml"))
	if err != nil || f.Current != "ghost" {
		t.Fatalf("%+v, %v", f, err)
	}
}

func TestLoadRefusals(t *testing.T) {
	tests := []struct {
		fixture, reason, contains string
	}{
		{"v2-future.yaml", ReasonFileVersionUnsupported, "version 2"},
		{"malformed.yaml", ReasonFileMalformed, ""},
		{"no-version.yaml", ReasonFileMalformed, "version"},
		{"case-collision.yaml", ReasonFileMalformed, "Dev"},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			dir := dirWith(t, tt.fixture)
			path := filepath.Join(dir, "config.yaml")
			before, _ := os.ReadFile(path)
			_, err := Load(dir)
			ce := wantReason(t, err, tt.reason)
			if !strings.Contains(ce.Msg, path) || !strings.Contains(ce.Msg, tt.contains) {
				t.Errorf("message %q should name %q and %q", ce.Msg, path, tt.contains)
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(before, after) {
				t.Error("file modified")
			}
		})
	}
}

func TestLoadInvalidProfileNameMalformed(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("version: 1\nprofiles:\n  - name: \"a b\"\n    base_url: https://x.example.test\n"), 0o600))
	_, err := Load(dir)
	_ = wantReason(t, err, ReasonFileMalformed)
}

func TestLoadUnreadable(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root ignores permissions; Windows has no POSIX modes")
	}
	dir := dirWith(t, "v1-valid.yaml")
	path := filepath.Join(dir, "config.yaml")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir)
	ce := wantReason(t, err, ReasonFileUnreadable)
	if !strings.Contains(ce.Msg, path) {
		t.Errorf("message %q lacks path", ce.Msg)
	}
	// A directory in place of the file is also unreadable.
	d2 := t.TempDir()
	must(t, os.Mkdir(filepath.Join(d2, "config.yaml"), 0o700))
	_, err = Load(d2)
	_ = wantReason(t, err, ReasonFileUnreadable)
}

func TestSaveCreatesWithModes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub", ".xme-cli")
	f := &File{Current: "dev", Profiles: []Profile{{Name: "dev", BaseURL: "https://dev.xme.example.test"}}}
	up, err := Save(dir, f)
	if err != nil || up {
		t.Fatalf("Save = %v, %v", up, err)
	}
	di, _ := os.Stat(dir)
	fi, err := os.Stat(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return // POSIX mode bits are not meaningful on Windows
	}
	if di.Mode().Perm() != 0o700 || fi.Mode().Perm() != 0o600 {
		t.Errorf("modes dir=%v file=%v", di.Mode().Perm(), fi.Mode().Perm())
	}
	got, err := Load(dir)
	if err != nil || got.Version != 1 || got.Current != "dev" || len(got.Profiles) != 1 {
		t.Fatalf("round trip: %+v, %v", got, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("leftover temp files: %v", entries)
	}
}

func TestSaveUpgradesOlderFormat(t *testing.T) {
	dir := dirWith(t, "v0-old.yaml")
	path := filepath.Join(dir, "config.yaml")
	before, _ := os.ReadFile(path)
	f, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Fatal("Load changed the file")
	}
	up, err := Save(dir, f)
	if err != nil || !up {
		t.Fatalf("Save upgraded=%v err=%v", up, err)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "version: 1") {
		t.Errorf("not upgraded:\n%s", b)
	}
	f2, _ := Load(dir)
	if up, _ := Save(dir, f2); up {
		t.Error("second save should not report upgrade")
	}
}

func TestCurrentVersionNotReportedAsUpgrade(t *testing.T) {
	dir := dirWith(t, "v1-valid.yaml")
	f, _ := Load(dir)
	if up, err := Save(dir, f); up || err != nil {
		t.Fatalf("up=%v err=%v", up, err)
	}
}

func TestUnknownKeysSurviveRoundTrip(t *testing.T) {
	dir := dirWith(t, "v1-unknown-keys.yaml")
	f, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	f.Profiles = append(f.Profiles, Profile{Name: "qa", BaseURL: "https://qa.xme.example.test"})
	if _, err := Save(dir, f); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "config.yaml"))
	for _, want := range []string{"future_top", "future_field: hello", "qa"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %q in:\n%s", want, b)
		}
	}
}

func TestSaveFailureLeavesOriginal(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root ignores permissions; Windows has no POSIX modes")
	}
	dir := dirWith(t, "v1-valid.yaml")
	path := filepath.Join(dir, "config.yaml")
	before, _ := os.ReadFile(path)
	f, _ := Load(dir)
	must(t, os.Chmod(dir, 0o500))
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	_, err := Save(dir, f)
	_ = wantReason(t, err, ReasonFileWriteFailed)
	must(t, os.Chmod(dir, 0o700))
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Error("original changed")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("temp file left: %v", entries)
	}
}

func TestSaveRenameFailureCleansTemp(t *testing.T) {
	dir := t.TempDir()
	// A non-empty directory at the target makes rename fail.
	target := filepath.Join(dir, "config.yaml")
	must(t, os.MkdirAll(filepath.Join(target, "x"), 0o700))
	_, err := Save(dir, &File{})
	_ = wantReason(t, err, ReasonFileWriteFailed)
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("temp file left: %v", entries)
	}
}

func TestConcurrentSavesNeverCorrupt(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f := &File{Current: "dev", Profiles: []Profile{{Name: "dev", BaseURL: "https://dev.xme.example.test"}}}
			if i%2 == 0 {
				f.Profiles = append(f.Profiles, Profile{Name: "p", BaseURL: "https://p.xme.example.test"})
			}
			// Lost writes are accepted (spec §6); on Windows a rename can still lose to open readers.
			if _, err := Save(dir, f); err != nil && !lostWriteOK(err) {
				t.Error(err)
			}
			if _, err := Load(dir); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if _, err := Load(dir); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("temp files left: %v", entries)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestLoadRefusesInvalidAddress(t *testing.T) {
	for _, fx := range []string{"bad-address.yaml", "no-address.yaml"} {
		t.Run(fx, func(t *testing.T) {
			dir := dirWith(t, fx)
			before, _ := os.ReadFile(Path(dir))
			_, err := Load(dir)
			ce := wantReason(t, err, ReasonFileMalformed)
			if !strings.Contains(ce.Msg, `"dev"`) || !strings.Contains(ce.Msg, Path(dir)) {
				t.Errorf("message must name profile and file: %s", ce.Msg)
			}
			if strings.Contains(ce.Msg, "u:p@") {
				t.Errorf("message leaks embedded credentials: %s", ce.Msg)
			}
			after, _ := os.ReadFile(Path(dir))
			if !bytes.Equal(before, after) {
				t.Error("file changed")
			}
		})
	}
}

func TestLoadNormalizesHandEditedAddress(t *testing.T) {
	dir := dirWith(t, "hand-edited-address.yaml")
	before, _ := os.ReadFile(Path(dir))
	f, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Profiles[0].BaseURL; got != "https://dev.xme.example.test" {
		t.Errorf("BaseURL = %q, want normalized", got)
	}
	after, _ := os.ReadFile(Path(dir))
	if !bytes.Equal(before, after) {
		t.Error("Load must not rewrite the file")
	}
	env, err := NewResolver(Sources{}, func() (*File, error) { return Load(dir) }).Resolve()
	if err != nil {
		t.Fatal(err)
	}
	want := Identity{Kind: IdentitySaved, Name: "dev", Address: "https://dev.xme.example.test"}
	if env.Identity != want {
		t.Errorf("identity = %+v, want %+v", env.Identity, want)
	}
}

func TestUnknownHomeIsRefusedNotWorkingDir(t *testing.T) {
	wd := t.TempDir()
	must(t, os.WriteFile(filepath.Join(wd, "config.yaml"), []byte("version: 1\ncurrent: dev\nprofiles:\n  - name: dev\n    base_url: https://stray.example.test\n"), 0o600))
	t.Chdir(wd)

	_, err := Load("")
	ce := wantReason(t, err, ReasonFileUnreadable)
	if !strings.Contains(ce.Msg, "home folder") {
		t.Errorf("message must name the cause: %s", ce.Msg)
	}
	_, err = Save("", &File{})
	_ = wantReason(t, err, ReasonFileWriteFailed)
	if entries, _ := os.ReadDir(wd); len(entries) != 1 {
		t.Errorf("working directory touched: %v", entries)
	}
}

func lostWriteOK(err error) bool {
	var ce *Error
	return runtime.GOOS == "windows" && errors.As(err, &ce) && ce.Reason == ReasonFileWriteFailed
}
