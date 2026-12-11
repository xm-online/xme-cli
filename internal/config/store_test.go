package config

import (
	"errors"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func wantErr(t *testing.T, err error, kind Kind, reason string) *Error {
	t.Helper()
	var ce *Error
	if !errors.As(err, &ce) || ce.Kind != kind || ce.Reason != reason {
		t.Fatalf("want %s/%s, got %#v", kind, reason, err)
	}
	return ce
}

func newStore(t *testing.T) *ProfileStore {
	t.Helper()
	return NewProfileStore(t.TempDir())
}

// storeWith seeds config.yaml with raw v1 content and returns a store over it.
func storeWith(t *testing.T, content string) *ProfileStore {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(Path(dir), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return NewProfileStore(dir)
}

func mustAdd(t *testing.T, s *ProfileStore, name, addr string) AddResult {
	t.Helper()
	r, err := s.Add(name, addr, "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAddFirstBecomesCurrent(t *testing.T) {
	s := newStore(t)
	r := mustAdd(t, s, "dev", "HTTPS://Dev.Example.com:443/")
	if r.Profile.Name != "dev" || r.Profile.BaseURL != "https://dev.example.com" || !r.BecameCurrent || r.Upgraded || r.Insecure {
		t.Fatalf("result = %+v", r)
	}
	r2 := mustAdd(t, s, "prod", "http://prod.example.com")
	if r2.BecameCurrent || !r2.Insecure {
		t.Fatalf("second add = %+v", r2)
	}
	l, err := s.List()
	if err != nil || l.Current != "dev" || len(l.Profiles) != 2 || l.Profiles[0].Name != "dev" || l.Profiles[1].Name != "prod" {
		t.Fatalf("List = %+v, %v", l, err)
	}
}

func TestAddInvalidSavesNothing(t *testing.T) {
	s := newStore(t)
	_, err := s.Add("bad name", "https://x.io", "")
	_ = wantErr(t, err, KindUsage, ReasonInvalidName)
	_, err = s.Add("ok", "ftp://x.io", "")
	_ = wantErr(t, err, KindUsage, ReasonInvalidAddress)
	if _, err := os.Stat(Path(s.dir)); !os.IsNotExist(err) {
		t.Fatal("file must not exist")
	}
}

func TestAddDuplicateAnyCase(t *testing.T) {
	for _, name := range []string{"dev", "Dev"} {
		s := newStore(t)
		mustAdd(t, s, "dev", "https://a.io")
		before, _ := os.ReadFile(Path(s.dir))
		_, err := s.Add(name, "https://b.io", "")
		ce := wantErr(t, err, KindConflict, ReasonNameTaken)
		if !strings.Contains(ce.Msg, "letter case") {
			t.Fatalf("message %q", ce.Msg)
		}
		after, _ := os.ReadFile(Path(s.dir))
		if string(before) != string(after) {
			t.Fatal("file changed")
		}
	}
}

func TestAddUpgradesOldFormat(t *testing.T) {
	s := NewProfileStore(dirWith(t, "v0-old.yaml"))
	r := mustAdd(t, s, "zzz", "https://z.io")
	if !r.Upgraded {
		t.Fatalf("want upgraded: %+v", r)
	}
}

func TestAddFileErrorPropagates(t *testing.T) {
	s := NewProfileStore(dirWith(t, "malformed.yaml"))
	_, err := s.Add("a", "https://a.io", "")
	_ = wantErr(t, err, KindGeneral, ReasonFileMalformed)
}

func TestGet(t *testing.T) {
	s := newStore(t)
	mustAdd(t, s, "dev", "https://a.io")
	mustAdd(t, s, "prod", "https://b.io")
	g, err := s.Get("DEV")
	if err != nil || g.Profile.Name != "dev" || !g.Current {
		t.Fatalf("Get = %+v, %v", g, err)
	}
	g, err = s.Get("prod")
	if err != nil || g.Current {
		t.Fatalf("Get prod = %+v, %v", g, err)
	}
	_, err = s.Get("qa")
	ce := wantErr(t, err, KindNotFound, ReasonNotFound)
	if !strings.Contains(ce.Msg, `"qa"`) {
		t.Fatalf("message %q", ce.Msg)
	}
}

func TestSetCurrent(t *testing.T) {
	s := newStore(t)
	mustAdd(t, s, "dev", "https://a.io")
	mustAdd(t, s, "Prod", "https://b.io")
	r, err := s.SetCurrent("PROD")
	if err != nil || r.Profile.Name != "Prod" || r.Upgraded {
		t.Fatalf("SetCurrent = %+v, %v", r, err)
	}
	l, _ := s.List()
	if l.Current != "Prod" {
		t.Fatalf("current = %q", l.Current)
	}
	_, err = s.SetCurrent("qa")
	ce := wantErr(t, err, KindNotFound, ReasonNotFound)
	if !strings.Contains(ce.Msg, "dev") || !strings.Contains(ce.Msg, "Prod") {
		t.Fatalf("message must list names: %q", ce.Msg)
	}
	l, _ = s.List()
	if l.Current != "Prod" {
		t.Fatal("current changed on failure")
	}
}

const removeKeyFile = `version: 1
current: dev
profiles:
  - name: dev
    base_url: https://a.io
  - name: old
    base_url: https://old.io
    api_key: test-key-gone-4417
    create_date: "2026-03-01T10:00:00Z"
  - name: broken
    base_url: https://broken.io
    api_key: "test-key-gone\tbad-4418"
  - name: blank
    base_url: https://blank.io
    api_key: ""
`

func TestRemove(t *testing.T) {
	t.Run("current cleared", func(t *testing.T) {
		s := newStore(t)
		mustAdd(t, s, "dev", "https://a.io")
		mustAdd(t, s, "prod", "https://b.io")
		r, err := s.Remove("Dev", false)
		if err != nil || !r.WasCurrent || r.Profile.Name != "dev" {
			t.Fatalf("Remove = %+v, %v", r, err)
		}
		l, _ := s.List()
		if l.Current != "" || len(l.Profiles) != 1 {
			t.Fatalf("List = %+v", l)
		}
	})
	t.Run("non-current keeps current", func(t *testing.T) {
		s := newStore(t)
		mustAdd(t, s, "dev", "https://a.io")
		mustAdd(t, s, "prod", "https://b.io")
		r, err := s.Remove("prod", false)
		if err != nil || r.WasCurrent {
			t.Fatalf("Remove = %+v, %v", r, err)
		}
		if l, _ := s.List(); l.Current != "dev" {
			t.Fatalf("current = %q", l.Current)
		}
	})
	t.Run("dry run reads the entry key state", func(t *testing.T) {
		for _, tt := range []struct {
			name string
			want bool
		}{{"old", true}, {"broken", true}, {"blank", false}, {"dev", false}} {
			s := storeWith(t, removeKeyFile)
			before, _ := os.ReadFile(Path(s.dir))
			r, err := s.Remove(tt.name, true)
			if err != nil || !r.DryRun || r.CredentialsStored != tt.want {
				t.Fatalf("%s: Remove = %+v, %v; want CredentialsStored=%v", tt.name, r, err, tt.want)
			}
			after, _ := os.ReadFile(Path(s.dir))
			if string(before) != string(after) {
				t.Fatalf("%s: dry run changed the file", tt.name)
			}
		}
	})
	t.Run("remove drops the key in one write", func(t *testing.T) {
		s := storeWith(t, removeKeyFile)
		r, err := s.Remove("old", false)
		if err != nil || r.DryRun || r.Profile.Name != "old" {
			t.Fatalf("Remove = %+v, %v", r, err)
		}
		entries, err := os.ReadDir(s.dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].Name() != "config.yaml" {
			t.Fatalf("folder must hold only config.yaml (no temp file, no backup): %v", entries)
		}
		raw, _ := os.ReadFile(Path(s.dir))
		if strings.Contains(string(raw), "test-key-gone-4417") || strings.Contains(string(raw), "2026-03-01") {
			t.Fatalf("key or its date left in the file:\n%s", raw)
		}
		l, _ := s.List()
		if len(l.Profiles) != 3 || l.Current != "dev" {
			t.Fatalf("List = %+v", l)
		}
		if _, state := l.Profiles[1].Key(); state != KeyInvalid {
			t.Errorf("other entries must keep their keys untouched, state = %v", state)
		}
	})
	t.Run("not found", func(t *testing.T) {
		s := storeWith(t, removeKeyFile)
		before, _ := os.ReadFile(Path(s.dir))
		_, err := s.Remove("qa", false)
		_ = wantErr(t, err, KindNotFound, ReasonNotFound)
		after, _ := os.ReadFile(Path(s.dir))
		if string(before) != string(after) {
			t.Fatal("file changed")
		}
	})
}

// TestConcurrentStoreChangesKeepFileIntact follows spec §6: 5 parallel add/use/remove
// calls through the store, repeated 20 times. Lost changes are accepted; a corrupt file,
// an older format or duplicate names are not.
func TestConcurrentStoreChangesKeepFileIntact(t *testing.T) {
	for run := range 20 {
		s := NewProfileStore(t.TempDir())
		mustAdd(t, s, "base", "https://base.xme.example.test")
		var wg sync.WaitGroup
		var ok atomic.Int32
		for w := range 5 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				name := []string{"dev", "Dev", "stage", "DEV", "stage"}[w]
				var err error
				switch w % 3 {
				case 0:
					_, err = s.Add(name, "https://"+strings.ToLower(name)+".xme.example.test", "")
				case 1:
					_, err = s.SetCurrent("base")
				case 2:
					_, err = s.Remove(name, false)
				}
				var ce *Error
				switch {
				case err == nil:
					ok.Add(1)
				case errors.As(err, &ce) && (ce.Reason == ReasonNameTaken || ce.Reason == ReasonNotFound || ce.Reason == ReasonFileWriteFailed):
				default:
					t.Errorf("run %d worker %d: unexpected error %v", run, w, err)
				}
			}()
		}
		wg.Wait()
		if ok.Load() == 0 {
			t.Fatalf("run %d: no change succeeded", run)
		}
		raw, err := os.ReadFile(Path(s.dir))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(raw), "version: 1\n") {
			t.Fatalf("run %d: not version 1:\n%s", run, raw)
		}
		f, err := Load(s.dir)
		if err != nil {
			t.Fatalf("run %d: file unreadable after concurrent changes: %v", run, err)
		}
		for i, p := range f.Profiles {
			for _, q := range f.Profiles[:i] {
				if SameName(p.Name, q.Name) {
					t.Fatalf("run %d: duplicate names %q and %q", run, q.Name, p.Name)
				}
			}
		}
		if entries, _ := os.ReadDir(s.dir); len(entries) != 1 {
			t.Fatalf("run %d: temp files left: %v", run, entries)
		}
	}
}

const addKeyFile = `version: 1
current: old
profiles:
  - name: old
    base_url: https://old.io
    custom: keep-me
    create_date: "2026-03-01T10:00:00Z"
  - name: plain
    base_url: https://plain.io
`

func fixedClock(ts time.Time) func() time.Time { return func() time.Time { return ts } }

func TestAddWritesKeyAndCreateDate(t *testing.T) {
	// 2026-05-06 11:12:13 at UTC+3 is 08:12:13 UTC.
	zone := time.FixedZone("EEST", 3*60*60)
	now := time.Date(2026, 5, 6, 11, 12, 13, 0, zone)
	const wantDate = "2026-05-06T08:12:13Z"

	t.Run("key and date", func(t *testing.T) {
		s := newStore(t).WithClock(fixedClock(now))
		r, err := s.Add("dev", "https://dev.io", "stored-k3y-9f2c71")
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(Path(s.dir))
		for _, want := range []string{"name: dev", "base_url: https://dev.io", "api_key: stored-k3y-9f2c71", "create_date: " + wantDate} {
			if !strings.Contains(string(raw), want) {
				t.Fatalf("file lacks %q:\n%s", want, raw)
			}
		}
		if k, state := r.Profile.Key(); k != "stored-k3y-9f2c71" || state != KeyStored {
			t.Fatalf("result key = %q, %v", k, state)
		}
		l, _ := s.List()
		got, ok := l.Profiles[0].CreatedAt()
		if !ok || !got.Equal(now) || got.Location() != time.UTC {
			t.Fatalf("CreatedAt = %v, %v; want %s", got, ok, wantDate)
		}
	})
	t.Run("empty key writes no api_key", func(t *testing.T) {
		s := newStore(t).WithClock(fixedClock(now))
		if _, err := s.Add("dev", "https://dev.io", ""); err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(Path(s.dir))
		if strings.Contains(string(raw), "api_key") || !strings.Contains(string(raw), "create_date: "+wantDate) {
			t.Fatalf("want create_date only:\n%s", raw)
		}
		l, _ := s.List()
		if _, state := l.Profiles[0].Key(); state != KeyNone {
			t.Fatalf("key state = %v, want none", state)
		}
	})
	t.Run("date in UTC with Z suffix", func(t *testing.T) {
		s := newStore(t).WithClock(fixedClock(now))
		mustAdd(t, s, "dev", "https://dev.io")
		raw, _ := os.ReadFile(Path(s.dir))
		if !strings.Contains(string(raw), wantDate) || strings.Contains(string(raw), "+03:00") {
			t.Fatalf("date not UTC:\n%s", raw)
		}
	})
	t.Run("existing entries untouched, never back-filled", func(t *testing.T) {
		s := storeWith(t, addKeyFile).WithClock(fixedClock(now))
		if _, err := s.Add("dev", "https://dev.io", "stored-k3y-9f2c71"); err != nil {
			t.Fatal(err)
		}
		l, _ := s.List()
		if len(l.Profiles) != 3 {
			t.Fatalf("List = %+v", l)
		}
		if _, ok := l.Profiles[1].CreatedAt(); ok {
			t.Error("entry saved before this release got a create_date")
		}
		old, ok := l.Profiles[0].CreatedAt()
		if !ok || old.Format(time.RFC3339) != "2026-03-01T10:00:00Z" {
			t.Errorf("old create_date changed: %v, %v", old, ok)
		}
		raw, _ := os.ReadFile(Path(s.dir))
		if !strings.Contains(string(raw), "custom: keep-me") {
			t.Errorf("unknown key lost:\n%s", raw)
		}
		if got := strings.Count(string(raw), "create_date:"); got != 2 {
			t.Errorf("create_date count = %d, want 2:\n%s", got, raw)
		}
		if got := strings.Count(string(raw), "api_key:"); got != 1 {
			t.Errorf("api_key count = %d, want 1:\n%s", got, raw)
		}
	})
	t.Run("default clock is real time", func(t *testing.T) {
		s := newStore(t)
		before := time.Now().Add(-time.Minute)
		mustAdd(t, s, "dev", "https://dev.io")
		l, _ := s.List()
		got, ok := l.Profiles[0].CreatedAt()
		if !ok || got.Before(before) || got.After(time.Now().Add(time.Minute)) {
			t.Fatalf("CreatedAt = %v, %v", got, ok)
		}
	})
	t.Run("nil clock falls back to real time", func(t *testing.T) {
		s := newStore(t).WithClock(nil)
		mustAdd(t, s, "dev", "https://dev.io")
		l, _ := s.List()
		if _, ok := l.Profiles[0].CreatedAt(); !ok {
			t.Fatal("no create_date with nil clock")
		}
	})
	t.Run("folder 0700 and file 0600", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("POSIX modes")
		}
		s := NewProfileStore(t.TempDir() + "/fresh").WithClock(fixedClock(now))
		if _, err := s.Add("dev", "https://dev.io", "stored-k3y-9f2c71"); err != nil {
			t.Fatal(err)
		}
		di, _ := os.Stat(s.dir)
		fi, _ := os.Stat(Path(s.dir))
		if di.Mode().Perm() != 0o700 || fi.Mode().Perm() != 0o600 {
			t.Fatalf("modes dir=%v file=%v", di.Mode().Perm(), fi.Mode().Perm())
		}
	})
}
