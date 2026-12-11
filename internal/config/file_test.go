package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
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

func profileByName(t *testing.T, f *File, name string) Profile {
	t.Helper()
	for _, p := range f.Profiles {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("profile %q not in %+v", name, f.Profiles)
	return Profile{}
}

// sharesSubstring reports whether msg holds any n-character substring of secret.
func sharesSubstring(msg, secret string, n int) bool {
	for i := 0; i+n <= len(secret); i++ {
		if strings.Contains(msg, secret[i:i+n]) {
			return true
		}
	}
	return false
}

func TestLoadKeyStatePerProfile(t *testing.T) {
	f, err := Load(dirWith(t, "v1-with-keys.yaml"))
	if err != nil {
		t.Fatalf("a bad key must never fail the file: %v", err)
	}
	if f.Version != 1 || len(f.Profiles) != 6 {
		t.Fatalf("unexpected %+v", f)
	}
	tests := []struct {
		name  string
		key   string
		state KeyState
	}{
		{"dev", "test-key-dev-0001", KeyStored},
		{"blank", "", KeyNone},
		{"spaced", "", KeyInvalid},
		{"mapped", "", KeyInvalid},
		{"listed", "", KeyInvalid},
		{"bare", "", KeyNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, state := profileByName(t, f, tt.name).Key()
			if key != tt.key || state != tt.state {
				t.Errorf("Key() = %q, %q; want %q, %q", key, state, tt.key, tt.state)
			}
		})
	}
}

func TestLoadHandEditedKeys(t *testing.T) {
	f, err := Load(dirWith(t, "v1-hand-edited-key.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		key   string
		state KeyState
	}{
		{"dev", "test-key-replaced-by-hand", KeyStored}, // trimmed
		{"prod", "test-key-added-by-hand", KeyStored},
		{"qa", "", KeyInvalid},
	}
	for _, tt := range tests {
		key, state := profileByName(t, f, tt.name).Key()
		if key != tt.key || state != tt.state {
			t.Errorf("%s: Key() = %q, %q; want %q, %q", tt.name, key, state, tt.key, tt.state)
		}
	}
}

func TestLoadCreateDate(t *testing.T) {
	f, err := Load(dirWith(t, "v1-with-keys.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	got, ok := profileByName(t, f, "dev").CreatedAt()
	want := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	if !ok || !got.Equal(want) {
		t.Errorf("dev CreatedAt = %v, %v; want %v", got, ok, want)
	}
	for _, name := range []string{"blank", "listed", "spaced", "bare"} { // unparsable, non-string, missing
		if _, ok := profileByName(t, f, name).CreatedAt(); ok {
			t.Errorf("%s: unparsable or missing create_date must be ignored", name)
		}
	}
}

func TestKeyAndDateRoundTripUnchanged(t *testing.T) {
	dir := dirWith(t, "v1-with-keys.yaml")
	f, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	f.Profiles = append(f.Profiles, Profile{Name: "qa", BaseURL: "https://qa.xme.example.test"})
	if _, err := Save(dir, f); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(Path(dir))
	var raw struct {
		Profiles []map[string]any `yaml:"profiles"`
	}
	must(t, yaml.Unmarshal(b, &raw))
	byName := map[string]map[string]any{}
	for _, p := range raw.Profiles {
		byName[p["name"].(string)] = p
	}
	checks := []struct {
		name, field string
		want        any
	}{
		{"dev", "api_key", "test-key-dev-0001"},
		{"dev", "create_date", "2026-03-01T10:00:00Z"},
		{"blank", "api_key", ""},
		{"blank", "create_date", "yesterday"},
		{"spaced", "api_key", "test-key with space"},
		{"mapped", "api_key", map[string]any{"a": "b"}},
		{"listed", "api_key", []any{"test-key-list-0002"}},
		{"bare", "future_field", "hello"},
	}
	for _, c := range checks {
		p, ok := byName[c.name]
		if !ok {
			t.Fatalf("profile %s lost:\n%s", c.name, b)
		}
		if got := p[c.field]; !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s.%s = %#v, want %#v", c.name, c.field, got, c.want)
		}
	}
	if _, ok := byName["bare"]["api_key"]; ok {
		t.Error("Save must not invent api_key for an entry without one")
	}
	if _, ok := byName["bare"]["create_date"]; ok {
		t.Error("create_date must never be back-filled")
	}
	// The profile keeps its key state through the reload.
	f2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if k, s := profileByName(t, f2, "dev").Key(); k != "test-key-dev-0001" || s != KeyStored {
		t.Errorf("after reload Key() = %q, %q", k, s)
	}
}

// shippedProfile has the shape of the env-profiles release Profile: no key or date fields.
type shippedProfile struct {
	Name    string               `yaml:"name"`
	BaseURL string               `yaml:"base_url"`
	Extra   map[string]yaml.Node `yaml:",inline"`
}

type shippedFile struct {
	Version  int                  `yaml:"version"`
	Current  string               `yaml:"current,omitempty"`
	Profiles []shippedProfile     `yaml:"profiles,omitempty"`
	Extra    map[string]yaml.Node `yaml:",inline"`
}

func TestShippedShapeLoadsFileWithKeys(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "config", "v1-with-keys.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var old shippedFile
	if err := yaml.Unmarshal(src, &old); err != nil {
		t.Fatalf("shipped release must load a file with keys: %v", err)
	}
	// Written by the shipped shape, then read by this release: the fields are kept.
	out, err := yaml.Marshal(&old)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	must(t, os.WriteFile(Path(dir), out, 0o600))
	f, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if k, s := profileByName(t, f, "dev").Key(); k != "test-key-dev-0001" || s != KeyStored {
		t.Errorf("Key() = %q, %q", k, s)
	}
	if _, s := profileByName(t, f, "mapped").Key(); s != KeyInvalid {
		t.Errorf("mapped state = %q", s)
	}
	// And this release's Save is readable by the shipped shape with fields intact.
	dir2 := t.TempDir()
	if _, err := Save(dir2, f); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(Path(dir2))
	var back shippedFile
	if err := yaml.Unmarshal(b, &back); err != nil {
		t.Fatalf("shipped shape cannot read the saved file: %v", err)
	}
	var dev shippedProfile
	for _, p := range back.Profiles {
		if p.Name == "dev" {
			dev = p
		}
	}
	if n, ok := dev.Extra["api_key"]; !ok || n.Value != "test-key-dev-0001" {
		t.Errorf("api_key not kept: %+v", dev.Extra)
	}
	if n, ok := dev.Extra["create_date"]; !ok || n.Value != "2026-03-01T10:00:00Z" {
		t.Errorf("create_date not kept: %+v", dev.Extra)
	}
}

func TestFileErrorsNeverQuoteParserTextOrKey(t *testing.T) {
	const secret = "test-key-leaky-0003"
	for _, fx := range []string{"malformed-api-line.yaml", "malformed.yaml"} {
		t.Run(fx, func(t *testing.T) {
			dir := dirWith(t, fx)
			_, err := Load(dir)
			ce := wantReason(t, err, ReasonFileMalformed)
			if !strings.Contains(ce.Msg, Path(dir)) || !strings.Contains(ce.Msg, "line ") {
				t.Errorf("message must name the file and the line: %s", ce.Msg)
			}
			for _, parser := range []string{"yaml:", "did not find expected", "cannot unmarshal", "mapping values"} {
				if strings.Contains(ce.Msg, parser) {
					t.Errorf("message quotes parser text %q: %s", parser, ce.Msg)
				}
			}
			if sharesSubstring(ce.Msg, secret, 6) {
				t.Errorf("message holds 6+ characters of the key: %s", ce.Msg)
			}
			if sharesSubstring(err.Error(), secret, 6) {
				t.Errorf("Error() holds 6+ characters of the key: %s", err.Error())
			}
		})
	}
}

// seedTemp writes a temp save file holding a key, aged by age (login T22).
func seedTemp(t *testing.T, dir, name string, age time.Duration) string {
	t.Helper()
	must(t, os.MkdirAll(dir, 0o700))
	p := filepath.Join(dir, name)
	must(t, os.WriteFile(p, []byte("version: 1\nprofiles:\n  - name: x\n    api_key: STALE-KEY-123456\n"), 0o600))
	old := time.Now().Add(-age)
	must(t, os.Chtimes(p, old, old))
	return p
}

func TestSaveSweepsStaleTempFiles(t *testing.T) {
	dir := t.TempDir()
	stale := seedTemp(t, dir, ".config-999.tmp", time.Hour)
	fresh := seedTemp(t, dir, ".config-888.tmp", 0)
	other := seedTemp(t, dir, ".other-1.tmp", time.Hour)
	if _, err := Save(dir, &File{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stale temp file kept: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("fresh temp file (a live writer's) removed: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("unrelated file removed: %v", err)
	}
}

func TestLoadSweepsStaleTempFiles(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fixture string
	}{
		{"file present", "v1-valid.yaml"},
		{"file absent", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.fixture != "" {
				dir = dirWith(t, tc.fixture)
			}
			stale := seedTemp(t, dir, ".config-999.tmp", time.Hour)
			if _, err := Load(dir); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("stale temp file kept after Load: %v", err)
			}
		})
	}
}

func TestSaveTightensExistingFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX mode bits are not meaningful on Windows")
	}
	dir := filepath.Join(t.TempDir(), ".xme-cli")
	must(t, os.Mkdir(dir, 0o700))
	must(t, os.Chmod(dir, 0o755))
	if _, err := Save(dir, &File{}); err != nil {
		t.Fatal(err)
	}
	di, _ := os.Stat(dir)
	if di.Mode().Perm() != 0o700 {
		t.Errorf("folder mode = %v, want 0700", di.Mode().Perm())
	}
}

func TestHousekeepSweepsInGlobCharDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "h[1]")
	stale := seedTemp(t, dir, ".config-999.tmp", time.Hour)
	fresh := seedTemp(t, dir, ".config-888.tmp", 0)
	other := seedTemp(t, dir, ".other-1.tmp", time.Hour)
	Housekeep(dir)
	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stale temp file kept: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("fresh temp file removed: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("unrelated file removed: %v", err)
	}
}

func TestLoadSweepsInGlobCharDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "h[1]")
	stale := seedTemp(t, dir, ".config-999.tmp", time.Hour)
	if _, err := Load(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stale temp file kept after Load in a dir with []: %v", err)
	}
}

func TestHousekeepTightensFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX mode bits are not meaningful on Windows")
	}
	dir := filepath.Join(t.TempDir(), ".xme-cli")
	must(t, os.Mkdir(dir, 0o700))
	must(t, os.Chmod(dir, 0o755))
	Housekeep(dir)
	di, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if di.Mode().Perm() != 0o700 {
		t.Errorf("folder mode = %v, want 0700", di.Mode().Perm())
	}
}

func TestHousekeepMissingDirNoop(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "absent")
	Housekeep(dir)
	Housekeep("")
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Housekeep created the missing folder: %v", err)
	}
}

func TestRawKeysSkipsNullAndShortNonStrings(t *testing.T) {
	parse := func(t *testing.T, val string) *File {
		t.Helper()
		var f File
		must(t, yaml.Unmarshal([]byte("version: 1\nprofiles:\n  - name: dev\n    base_url: https://dev.xme.example.test\n    api_key: "+val+"\n"), &f))
		return &f
	}
	for _, tc := range []struct {
		val  string
		want []string
	}{
		{"null", nil},
		{"~", nil},
		{"1", nil},
		{"true", nil},
		{"3.5", nil},
		{"12345678901234", []string{"12345678901234"}},
		{`"1"`, []string{"1"}},
		{"Kx9q-Ts4Lw7Nb2Vd", []string{"Kx9q-Ts4Lw7Nb2Vd"}},
	} {
		t.Run(tc.val, func(t *testing.T) {
			if got := parse(t, tc.val).RawKeys(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RawKeys() = %q, want %q", got, tc.want)
			}
		})
	}
}
