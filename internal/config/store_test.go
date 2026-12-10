package config

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

type recCreds struct {
	has        bool
	hasErr     error
	discardErr error
	hasCalls   []Identity
	discards   []Identity
}

func (r *recCreds) Has(i Identity) (bool, error) {
	r.hasCalls = append(r.hasCalls, i)
	return r.has, r.hasErr
}

func (r *recCreds) Discard(i Identity) error {
	r.discards = append(r.discards, i)
	return r.discardErr
}

func wantErr(t *testing.T, err error, kind Kind, reason string) *Error {
	t.Helper()
	var ce *Error
	if !errors.As(err, &ce) || ce.Kind != kind || ce.Reason != reason {
		t.Fatalf("want %s/%s, got %#v", kind, reason, err)
	}
	return ce
}

func newStore(t *testing.T) (*ProfileStore, *recCreds) {
	t.Helper()
	c := &recCreds{}
	return NewProfileStore(t.TempDir(), c), c
}

func mustAdd(t *testing.T, s *ProfileStore, name, addr string) AddResult {
	t.Helper()
	r, err := s.Add(name, addr)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAddFirstBecomesCurrent(t *testing.T) {
	s, _ := newStore(t)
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
	s, _ := newStore(t)
	_, err := s.Add("bad name", "https://x.io")
	_ = wantErr(t, err, KindUsage, ReasonInvalidName)
	_, err = s.Add("ok", "ftp://x.io")
	_ = wantErr(t, err, KindUsage, ReasonInvalidAddress)
	if _, err := os.Stat(Path(s.dir)); !os.IsNotExist(err) {
		t.Fatal("file must not exist")
	}
}

func TestAddDuplicateAnyCase(t *testing.T) {
	for _, name := range []string{"dev", "Dev"} {
		s, _ := newStore(t)
		mustAdd(t, s, "dev", "https://a.io")
		before, _ := os.ReadFile(Path(s.dir))
		_, err := s.Add(name, "https://b.io")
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
	s := NewProfileStore(dirWith(t, "v0-old.yaml"), &recCreds{})
	r := mustAdd(t, s, "zzz", "https://z.io")
	if !r.Upgraded {
		t.Fatalf("want upgraded: %+v", r)
	}
}

func TestAddFileErrorPropagates(t *testing.T) {
	s := NewProfileStore(dirWith(t, "malformed.yaml"), &recCreds{})
	_, err := s.Add("a", "https://a.io")
	_ = wantErr(t, err, KindGeneral, ReasonFileMalformed)
}

func TestGet(t *testing.T) {
	s, _ := newStore(t)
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
	s, _ := newStore(t)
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

func TestRemove(t *testing.T) {
	ident := Identity{Kind: IdentitySaved, Name: "dev", Address: "https://a.io"}

	t.Run("current cleared and discarded once", func(t *testing.T) {
		s, c := newStore(t)
		mustAdd(t, s, "dev", "https://a.io")
		mustAdd(t, s, "prod", "https://b.io")
		r, err := s.Remove("Dev", false)
		if err != nil || !r.WasCurrent || r.Profile.Name != "dev" {
			t.Fatalf("Remove = %+v, %v", r, err)
		}
		if !reflect.DeepEqual(c.discards, []Identity{ident}) {
			t.Fatalf("discards = %+v", c.discards)
		}
		l, _ := s.List()
		if l.Current != "" || len(l.Profiles) != 1 {
			t.Fatalf("List = %+v", l)
		}
	})
	t.Run("non-current keeps current", func(t *testing.T) {
		s, _ := newStore(t)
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
	t.Run("dry run changes nothing", func(t *testing.T) {
		s, c := newStore(t)
		c.has = true
		mustAdd(t, s, "dev", "https://a.io")
		before, _ := os.ReadFile(Path(s.dir))
		r, err := s.Remove("dev", true)
		if err != nil || !r.DryRun || !r.CredentialsStored {
			t.Fatalf("Remove = %+v, %v", r, err)
		}
		after, _ := os.ReadFile(Path(s.dir))
		if string(before) != string(after) || len(c.discards) != 0 || len(c.hasCalls) != 1 {
			t.Fatalf("discards=%v has=%v", c.discards, c.hasCalls)
		}
	})
	t.Run("discard failure after write", func(t *testing.T) {
		s, c := newStore(t)
		c.discardErr = errors.New("keychain locked")
		mustAdd(t, s, "dev", "https://a.io")
		r, err := s.Remove("dev", false)
		_ = wantErr(t, err, KindGeneral, ReasonCredentialsNotDiscarded)
		if !errors.Is(err, c.discardErr) || r.Profile.Name != "dev" {
			t.Fatalf("err=%v r=%+v", err, r)
		}
		if l, _ := s.List(); len(l.Profiles) != 0 {
			t.Fatal("profile must be removed")
		}
	})
	t.Run("not found", func(t *testing.T) {
		s, c := newStore(t)
		_, err := s.Remove("qa", false)
		_ = wantErr(t, err, KindNotFound, ReasonNotFound)
		if len(c.discards) != 0 {
			t.Fatal("no discard")
		}
	})
}
