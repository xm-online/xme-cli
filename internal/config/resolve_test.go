package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

type fakeLoader struct {
	opens int
	file  *File
	err   error
}

func (l *fakeLoader) load() (*File, error) {
	l.opens++
	return l.file, l.err
}

func testFile() *File {
	return &File{Version: 1, Current: "cur", Profiles: []Profile{
		{Name: "pf", BaseURL: "https://pf.example.com"},
		{Name: "pe", BaseURL: "https://pe.example.com"},
		{Name: "cur", BaseURL: "https://cur.example.com"},
	}}
}

func reasonOf(t *testing.T, err error) (Kind, string) {
	t.Helper()
	var ce *Error
	if !errors.As(err, &ce) {
		t.Fatalf("want *Error, got %T %v", err, err)
	}
	return ce.Kind, ce.Reason
}

func TestResolveAllCombinations(t *testing.T) {
	for mask := 0; mask < 32; mask++ {
		has := func(bit int) bool { return mask&(1<<bit) != 0 }
		var s Sources
		var want Source
		var wantAddr, wantName string
		if has(0) {
			s.ProfileFlag = "pf"
		}
		if has(1) {
			s.BaseURLFlag = "https://af.example.com"
		}
		if has(2) {
			s.BaseURLEnv = "https://ae.example.com"
		}
		if has(3) {
			s.ProfileEnv = "pe"
		}
		current := has(4)
		switch {
		case has(0):
			want, wantName, wantAddr = SourceProfileFlag, "pf", "https://pf.example.com"
		case has(1):
			want, wantAddr = SourceAddressFlag, "https://af.example.com"
		case has(2):
			want, wantAddr = SourceAddressEnv, "https://ae.example.com"
		case has(3):
			want, wantName, wantAddr = SourceProfileEnv, "pe", "https://pe.example.com"
		case current:
			want, wantName, wantAddr = SourceCurrentProfile, "cur", "https://cur.example.com"
		}
		adhoc := want == SourceAddressFlag || want == SourceAddressEnv
		if adhoc {
			s.APIKeyEnv = "k"
		}
		t.Run(fmt.Sprintf("mask%02d", mask), func(t *testing.T) {
			f := testFile()
			if !current {
				f.Current = ""
			}
			l := &fakeLoader{file: f}
			env, err := NewResolver(s, l.load).Resolve()
			if want == "" {
				k, r := reasonOf(t, err)
				if k != KindUsage || r != ReasonEnvNotSelected {
					t.Fatalf("got %v %v", k, r)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if env.Source != want || env.Identity.Address != wantAddr {
				t.Fatalf("got %v %v want %v %v", env.Source, env.Identity.Address, want, wantAddr)
			}
			if adhoc {
				if l.opens != 0 {
					t.Fatalf("file opened %d times on ad-hoc win", l.opens)
				}
				if env.Identity.Kind != IdentityAdHoc || env.Identity.Name != "" || env.APIKey != "k" {
					t.Fatalf("bad ad-hoc env %+v", env)
				}
				if env.KeySource != KeySourceEnv || env.KeyState != KeyNone {
					t.Fatalf("ad-hoc key source/state = %v/%v", env.KeySource, env.KeyState)
				}
			} else {
				if l.opens != 1 {
					t.Fatalf("opens=%d", l.opens)
				}
				if env.Identity.Kind != IdentitySaved || env.Identity.Name != wantName || env.APIKey != "" {
					t.Fatalf("bad saved env %+v", env)
				}
				if env.KeySource != KeySourceNone || env.KeyState != KeyNone {
					t.Fatalf("saved key source/state = %v/%v", env.KeySource, env.KeyState)
				}
			}
		})
	}
}

func TestResolveErrors(t *testing.T) {
	cases := []struct {
		name   string
		s      Sources
		file   *File
		lerr   error
		kind   Kind
		reason string
		in     []string
		opens  int
	}{
		{"missing key flag", Sources{BaseURLFlag: "https://a.example.com"}, testFile(), nil, KindUsage, ReasonEnvAPIKeyMissing, []string{"--base-url", "--api-key", "XME_API_KEY"}, 0},
		{"missing key env", Sources{BaseURLEnv: "https://a.example.com"}, testFile(), nil, KindUsage, ReasonEnvAPIKeyMissing, []string{"XME_BASE_URL", "--api-key", "XME_API_KEY"}, 0},
		{"invalid flag addr", Sources{BaseURLFlag: "ftp://x", APIKeyFlag: "k"}, testFile(), nil, KindUsage, ReasonEnvInvalidAddress, []string{"--base-url"}, 0},
		{"invalid env addr", Sources{BaseURLEnv: "nope", APIKeyEnv: "k"}, testFile(), nil, KindUsage, ReasonEnvInvalidAddress, []string{"XME_BASE_URL"}, 0},
		{"profile flag missing no fallback", Sources{ProfileFlag: "qa"}, testFile(), nil, KindNotFound, ReasonNotFound, []string{"qa", "--profile"}, 1},
		{"profile env missing", Sources{ProfileEnv: "qa"}, testFile(), nil, KindNotFound, ReasonNotFound, []string{"qa", "XME_PROFILE"}, 1},
		{"dangling current", Sources{}, &File{Version: 1, Current: "gone"}, nil, KindNotFound, ReasonNotFound, []string{"gone", "current"}, 1},
		{"unreadable", Sources{ProfileFlag: "pf"}, nil, &Error{Kind: KindGeneral, Reason: ReasonFileUnreadable, Msg: "x"}, KindGeneral, ReasonFileUnreadable, nil, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := &fakeLoader{file: tc.file, err: tc.lerr}
			_, err := NewResolver(tc.s, l.load).Resolve()
			if err == nil {
				t.Fatal("want error")
			}
			k, r := reasonOf(t, err)
			if k != tc.kind || r != tc.reason {
				t.Fatalf("got %v %v", k, r)
			}
			for _, sub := range tc.in {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("%q missing %q", err.Error(), sub)
				}
			}
			if strings.Contains(err.Error(), "sekret") {
				t.Error("api key leaked")
			}
			if l.opens != tc.opens {
				t.Errorf("opens=%d want %d", l.opens, tc.opens)
			}
		})
	}
}

func TestResolveEdgeCases(t *testing.T) {
	t.Run("flag wins, env address not validated", func(t *testing.T) {
		l := &fakeLoader{err: errors.New("boom")}
		env, err := NewResolver(Sources{BaseURLFlag: "https://a.example.com/", BaseURLEnv: "garbage", APIKeyEnv: "k"}, l.load).Resolve()
		if err != nil || env.Identity.Address != "https://a.example.com" {
			t.Fatalf("%v %+v", err, env)
		}
	})
	t.Run("env key fills in for saved winner without stored key", func(t *testing.T) {
		l := &fakeLoader{file: testFile()}
		env, err := NewResolver(Sources{ProfileEnv: "pe", APIKeyEnv: "k"}, l.load).Resolve()
		if err != nil || env.APIKey != "k" || env.KeySource != KeySourceEnv || env.KeyState != KeyNone {
			t.Fatalf("%v %+v", err, env)
		}
	})
	t.Run("flag key with saved winner is valid", func(t *testing.T) {
		l := &fakeLoader{file: testFile()}
		env, err := NewResolver(Sources{ProfileFlag: "pf", APIKeyFlag: "a b"}, l.load).Resolve()
		if err != nil || env.APIKey != "a b" || env.KeySource != KeySourceFlag {
			t.Fatalf("%v %+v", err, env)
		}
	})
	t.Run("profile name case-insensitive", func(t *testing.T) {
		l := &fakeLoader{file: testFile()}
		env, err := NewResolver(Sources{ProfileFlag: "PF"}, l.load).Resolve()
		if err != nil || env.Identity.Name != "pf" {
			t.Fatalf("%v %+v", err, env)
		}
	})
	t.Run("flag key beats env key", func(t *testing.T) {
		env, err := NewResolver(Sources{BaseURLEnv: "https://a.example.com", APIKeyFlag: "f", APIKeyEnv: "e"}, (&fakeLoader{}).load).Resolve()
		if err != nil || env.APIKey != "f" {
			t.Fatalf("%v %+v", err, env)
		}
	})
}

func TestEnvironmentRedactsKey(t *testing.T) {
	env := Environment{Identity: Identity{Kind: IdentityAdHoc, Address: "https://a.example.com"}, Source: SourceAddressEnv, APIKey: "sekret"}
	for _, out := range []string{env.String(), fmt.Sprintf("%v", env), fmt.Sprintf("%+v", env), fmt.Sprintf("%#v", env), fmt.Sprint(&env)} {
		if strings.Contains(out, "sekret") {
			t.Errorf("leak: %s", out)
		}
	}
}

func TestHighestActive(t *testing.T) {
	if _, ok := (Sources{APIKeyFlag: "k", APIKeyEnv: "k"}).HighestActive(); ok {
		t.Fatal("api keys are not selectors")
	}
	got, ok := (Sources{BaseURLEnv: "x", ProfileEnv: "y"}).HighestActive()
	if !ok || got != SourceAddressEnv {
		t.Fatalf("%v %v", got, ok)
	}
}

func BenchmarkResolve(b *testing.B) {
	l := &fakeLoader{file: testFile()}
	r := NewResolver(Sources{ProfileEnv: "pe"}, l.load)
	for i := 0; i < b.N; i++ {
		if _, err := r.Resolve(); err != nil {
			b.Fatal(err)
		}
	}
}

// Resolution overhead NFR (spec §6): p95 <= 20 ms with a 50-profile file, >= 1,000 runs.
const (
	resolveRuns   = 1000
	resolveBudget = 20 * time.Millisecond
)

func TestResolveOverheadP95(t *testing.T) {
	dir := t.TempDir()
	f := &File{}
	for i := range 50 {
		f.Profiles = append(f.Profiles, Profile{Name: fmt.Sprintf("p%02d", i), BaseURL: fmt.Sprintf("https://p%02d.xme.example.test", i)})
	}
	f.Current = "p49"
	if _, err := Save(dir, f); err != nil {
		t.Fatal(err)
	}
	r := NewResolver(Sources{}, func() (*File, error) { return Load(dir) })
	ds := make([]time.Duration, resolveRuns)
	for i := range ds {
		start := time.Now()
		if _, err := r.Resolve(); err != nil {
			t.Fatal(err)
		}
		ds[i] = time.Since(start)
	}
	slices.Sort(ds)
	if got := ds[len(ds)*95/100-1]; got > resolveBudget {
		t.Errorf("resolution p95 = %v, want <= %v", got, resolveBudget)
	}
}

// Resolution overhead across winner kinds (spec §6): 20-profile file with keyed, blank and
// invalid entries; saved keyed, keyless, invalid and ad-hoc winners rotate over the runs.
func TestResolveOverheadP95KeyWinners(t *testing.T) {
	dir := t.TempDir()
	f := &File{Version: 1}
	for i := range 20 {
		p := Profile{Name: fmt.Sprintf("p%02d", i), BaseURL: fmt.Sprintf("https://p%02d.xme.example.test", i)}
		switch i % 4 {
		case 0:
			p.APIKey = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: fmt.Sprintf("stored-key-%04d", i)}
		case 2:
			p.APIKey = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "two words"}
		case 3:
			p.APIKey = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "   "}
		}
		f.Profiles = append(f.Profiles, p)
	}
	f.Current = "p01"
	if _, err := Save(dir, f); err != nil {
		t.Fatal(err)
	}
	winners := []Sources{
		{ProfileFlag: "p00"},
		{ProfileFlag: "p01", APIKeyEnv: "env-key-1"},
		{ProfileFlag: "p02", APIKeyEnv: "env-key-1"},
		{BaseURLFlag: "https://adhoc.xme.example.test", APIKeyFlag: "flag-key-1"},
	}
	wantState := []KeyState{KeyStored, KeyNone, KeyInvalid, KeyNone}
	ds := make([]time.Duration, resolveRuns)
	for i := range ds {
		r := NewResolver(winners[i%len(winners)], func() (*File, error) { return Load(dir) })
		start := time.Now()
		env, err := r.Resolve()
		ds[i] = time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
		if env.KeyState != wantState[i%len(winners)] {
			t.Fatalf("run %d: state %v, want %v", i, env.KeyState, wantState[i%len(winners)])
		}
	}
	slices.Sort(ds)
	if got := ds[len(ds)*95/100-1]; got > resolveBudget {
		t.Errorf("resolution p95 = %v, want <= %v", got, resolveBudget)
	}
}

func TestEnvironmentAPIKeyNotSerialized(t *testing.T) {
	const secret = "s3cr3t-api-key-value"
	env := Environment{
		Identity: Identity{Kind: IdentityAdHoc, Address: "https://adhoc.example.com"},
		Source:   SourceAddressFlag,
		APIKey:   secret,
	}
	tests := []struct {
		name    string
		marshal func(any) ([]byte, error)
	}{
		{"json", json.Marshal},
		{"yaml", yaml.Marshal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := tt.marshal(env)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if strings.Contains(string(out), secret) {
				t.Fatalf("API key leaked in %s output: %s", tt.name, out)
			}
		})
	}
}

const (
	tKeyFlag   = "flVal-6p3z"
	tKeyStored = "stVal-9x7q"
	tKeyEnv    = "enVal-4k2m"
)

func keyedFile(t *testing.T, apiKeyYAML string) *File {
	t.Helper()
	doc := "version: 1\nprofiles:\n  - name: dev\n    base_url: https://dev.example.com\n"
	if apiKeyYAML != "" {
		doc += "    api_key: " + apiKeyYAML + "\n"
	}
	doc += "  - name: other\n    base_url: https://other.example.com\n    api_key: other-key-1\n"
	var f File
	if err := yaml.Unmarshal([]byte(doc), &f); err != nil {
		t.Fatal(err)
	}
	return &f
}

// AC-04, AC-05, AC-06, AC-14: flag x stored key x XME_API_KEY, saved winners.
func TestResolveSavedKeyChoice(t *testing.T) {
	stored := []struct {
		name  string
		yaml  string
		state KeyState
		key   string
	}{
		{"absent", "", KeyNone, ""},
		{"valid", `"  ` + tKeyStored + `  "`, KeyStored, tKeyStored},
		{"blank", `"   "`, KeyNone, ""},
		{"null", "null", KeyNone, ""},
		{"inner-space", `"two words"`, KeyInvalid, ""},
		{"control-char", `"a\tb"`, KeyInvalid, ""},
		{"non-ascii", `"kлюч-1234"`, KeyInvalid, ""},
		{"non-text-int", "12345", KeyInvalid, ""},
		{"non-text-bool", "true", KeyInvalid, ""},
		{"hand-replaced-list", "[a, b]", KeyInvalid, ""},
		{"hand-replaced-map", "{a: b}", KeyInvalid, ""},
	}
	selectors := []struct {
		name string
		s    Sources
	}{
		{"profile-flag", Sources{ProfileFlag: "dev"}},
		{"profile-env", Sources{ProfileEnv: "dev"}},
		{"current", Sources{}},
	}
	for _, st := range stored {
		for _, sel := range selectors {
			for _, withFlag := range []bool{false, true} {
				for _, withEnv := range []bool{false, true} {
					name := fmt.Sprintf("%s/%s/flag=%t/env=%t", st.name, sel.name, withFlag, withEnv)
					t.Run(name, func(t *testing.T) {
						s := sel.s
						if withFlag {
							s.APIKeyFlag = tKeyFlag
						}
						if withEnv {
							s.APIKeyEnv = tKeyEnv
						}
						f := keyedFile(t, st.yaml)
						f.Current = "dev"
						env, err := NewResolver(s, (&fakeLoader{file: f}).load).Resolve()
						if err != nil {
							t.Fatal(err)
						}
						wantKey, wantSrc := "", KeySourceNone
						switch {
						case withFlag:
							wantKey, wantSrc = tKeyFlag, KeySourceFlag
						case st.state == KeyStored:
							wantKey, wantSrc = st.key, KeySourceStored
						case st.state == KeyNone && withEnv:
							wantKey, wantSrc = tKeyEnv, KeySourceEnv
						}
						if env.APIKey != wantKey || env.KeySource != wantSrc || env.KeyState != st.state {
							t.Fatalf("key/source/state = %q/%v/%v, want %q/%v/%v",
								env.APIKey, env.KeySource, env.KeyState, wantKey, wantSrc, st.state)
						}
						for _, out := range []string{env.String(), fmt.Sprintf("%v", env), fmt.Sprintf("%+v", env), fmt.Sprintf("%#v", env)} {
							for _, k := range []string{tKeyFlag, tKeyStored, tKeyEnv} {
								if strings.Contains(out, k) {
									t.Fatalf("environment output leaks key: %s", out)
								}
							}
						}
					})
				}
			}
		}
	}
}

// AC-05, AC-06: flag and env keys with inner spaces are used as given when a saved profile wins.
func TestResolveSavedKeyInnerSpacesAsGiven(t *testing.T) {
	cases := []struct {
		name      string
		yaml      string
		flag, env string
		wantKey   string
		wantSrc   KeySource
	}{
		{"flag-over-stored", `"` + tKeyStored + `"`, "ab cd", "", "ab cd", KeySourceFlag},
		{"flag-over-keyless", "", "ab cd", "", "ab cd", KeySourceFlag},
		{"env-keyless", "", "", "ab cd", "ab cd", KeySourceEnv},
		{"env-blank-stored", `"   "`, "", "ab cd", "ab cd", KeySourceEnv},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := keyedFile(t, tc.yaml)
			env, err := NewResolver(Sources{ProfileFlag: "dev", APIKeyFlag: tc.flag, APIKeyEnv: tc.env}, (&fakeLoader{file: f}).load).Resolve()
			if err != nil {
				t.Fatal(err)
			}
			if env.APIKey != tc.wantKey || env.KeySource != tc.wantSrc {
				t.Fatalf("key/source = %q/%v, want %q/%v", env.APIKey, env.KeySource, tc.wantKey, tc.wantSrc)
			}
		})
	}
}

// Other profiles keep working: the key chosen belongs to the winner only.
func TestResolveSavedKeyOtherProfileUntouched(t *testing.T) {
	f := keyedFile(t, `"two words"`)
	env, err := NewResolver(Sources{ProfileFlag: "other", APIKeyEnv: tKeyEnv}, (&fakeLoader{file: f}).load).Resolve()
	if err != nil {
		t.Fatal(err)
	}
	if env.APIKey != "other-key-1" || env.KeySource != KeySourceStored || env.KeyState != KeyStored {
		t.Fatalf("%+v", env)
	}
}

// AC-05, AC-06: ad-hoc winners; flag as given, env as given, state none always.
func TestResolveAdHocKeyChoice(t *testing.T) {
	cases := []struct {
		name      string
		flag, env string
		wantKey   string
		wantSrc   KeySource
	}{
		{"flag-only", "a flag key", "", "a flag key", KeySourceFlag},
		{"env-only", "", "an env key", "an env key", KeySourceEnv},
		{"both", "fl-key-77", "en-key-88", "fl-key-77", KeySourceFlag},
	}
	for _, tc := range cases {
		for _, sel := range []Sources{{BaseURLFlag: "https://a.example.com"}, {BaseURLEnv: "https://a.example.com"}} {
			s := sel
			s.APIKeyFlag, s.APIKeyEnv = tc.flag, tc.env
			t.Run(tc.name, func(t *testing.T) {
				env, err := NewResolver(s, (&fakeLoader{}).load).Resolve()
				if err != nil {
					t.Fatal(err)
				}
				if env.APIKey != tc.wantKey || env.KeySource != tc.wantSrc || env.KeyState != KeyNone {
					t.Fatalf("%+v", env)
				}
			})
		}
	}
}
