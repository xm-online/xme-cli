package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

func seed(t *testing.T, h *harness) {
	t.Helper()
	s := config.NewProfileStore(h.dir)
	for _, p := range [][2]string{{"dev", "https://dev.xme.example.test"}, {"prod", "https://prod.xme.example.test"}} {
		if _, err := s.Add(p[0], p[1], ""); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListTable(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	seed(t, h)
	if err := h.run(t, nil, "list"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) != 3 || strings.Fields(lines[0])[0] != "CURRENT" {
		t.Fatalf("out = %q", h.out.String())
	}
	if f := strings.Fields(lines[1]); len(f) != 4 || f[0] != "*" || f[1] != "dev" {
		t.Errorf("row1 = %q", lines[1])
	}
	if f := strings.Fields(lines[2]); len(f) != 3 || f[0] != "prod" {
		t.Errorf("row2 = %q", lines[2])
	}
}

func TestListJSONAndEmpty(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	if err := h.run(t, nil, "-o", "json", "list"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), `"profiles": []`) {
		t.Errorf("out = %q", h.out.String())
	}
	seed(t, h)
	if err := h.run(t, nil, "-o", "json", "list"); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Profiles []profileJSON `json:"profiles"`
	}
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Profiles) != 2 || !got.Profiles[0].Current || got.Profiles[1].Current {
		t.Errorf("profiles = %+v", got.Profiles)
	}
}

func TestShow(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	seed(t, h)
	if err := h.run(t, nil, "show", "DEV"); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"dev", "https://dev.xme.example.test", "yes"} {
		if !strings.Contains(h.out.String(), w) {
			t.Errorf("out %q lacks %q", h.out.String(), w)
		}
	}
	err := h.run(t, nil, "show", "qa")
	if reasonOf(err) != config.ReasonNotFound || !strings.Contains(err.Error(), "qa") {
		t.Errorf("err = %v", err)
	}
	err = h.run(t, nil, "show")
	if reasonOf(err) != config.ReasonInputMissing {
		t.Errorf("err = %v", err)
	}
	if err := h.run(t, &prompt.Fake{Selects: []string{"prod"}}, "--interactive", "show"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), "prod") || !strings.Contains(h.out.String(), "no") {
		t.Errorf("out = %q", h.out.String())
	}
}

// Key fixtures: none of their 6-character windows may appear in any output; the 4-character
// tail is the only part allowed (AC-08).
const (
	keyLong  = "Zq7mNp3xK9vdev1" // 15 characters, tail "dev1"
	keyNine  = "abcde1234"       // 9 characters, tail "1234"
	keyEight = "abcd5678"        // 8 characters, no tail
)

// seedKeys writes dev (long key, current), nine, eight, bare (no key) and bad (invalid key).
func seedKeys(t *testing.T, h *harness) {
	t.Helper()
	s := config.NewProfileStore(h.dir)
	for _, p := range [][3]string{
		{"dev", "https://dev.xme.example.test", keyLong},
		{"nine", "https://nine.xme.example.test", keyNine},
		{"eight", "https://eight.xme.example.test", keyEight},
		{"bare", "https://bare.xme.example.test", ""},
	} {
		if _, err := s.Add(p[0], p[1], p[2]); err != nil {
			t.Fatal(err)
		}
	}
	f := filepath.Join(h.dir, "config.yaml")
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, "    - name: bad\n      base_url: https://bad.xme.example.test\n      api_key: \"has space\"\n"...)
	if err := os.WriteFile(f, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// assertNoKey fails when key, or any 6-character window of it, appears in any output.
func assertNoKey(t *testing.T, key string, outs ...string) {
	t.Helper()
	for _, o := range outs {
		for i := 0; i+6 <= len(key); i++ {
			if strings.Contains(o, key[i:i+6]) {
				t.Errorf("output leaks key fragment %q of the test key: %q", key[i:i+6], o)
			}
		}
	}
}

func assertNoFixtureKeys(t *testing.T, h *harness) {
	t.Helper()
	for _, k := range []string{keyLong, keyNine, keyEight} {
		assertNoKey(t, k, h.out.String(), h.errOut.String())
	}
}

func TestListTableKeyColumn(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	seedKeys(t, h)
	if err := h.run(t, nil, "list"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("out = %q", h.out.String())
	}
	if got := strings.Fields(lines[0]); !slices.Equal(got, []string{"CURRENT", "NAME", "BASE", "URL", "KEY"}) {
		t.Errorf("header = %q", lines[0])
	}
	want := [][]string{
		{"*", "dev", "https://dev.xme.example.test", "stored", "…dev1"},
		{"nine", "https://nine.xme.example.test", "stored", "…1234"},
		{"eight", "https://eight.xme.example.test", "stored"},
		{"bare", "https://bare.xme.example.test", "none"},
		{"bad", "https://bad.xme.example.test", "invalid"},
	}
	for i, w := range want {
		if got := strings.Fields(lines[i+1]); !slices.Equal(got, w) {
			t.Errorf("row %d = %q, want fields %q", i+1, lines[i+1], w)
		}
	}
	if h.errOut.Len() != 0 {
		t.Errorf("stderr = %q, want empty", h.errOut.String())
	}
	assertNoFixtureKeys(t, h)
}

// keyView is the contract shape of Profile.key (contracts/cli.md §4); tail is null or 4 chars.
type keyView struct {
	State string  `json:"state"`
	Tail  *string `json:"tail"`
}

func TestListJSONKey(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	seedKeys(t, h)
	if err := h.run(t, nil, "-o", "json", "list"); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Profiles []struct {
			Name string          `json:"name"`
			Key  json.RawMessage `json:"key"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	tail := func(s string) *string { return &s }
	want := map[string]keyView{
		"dev":   {"stored", tail("dev1")},
		"nine":  {"stored", tail("1234")},
		"eight": {"stored", nil},
		"bare":  {"none", nil},
		"bad":   {"invalid", nil},
	}
	if len(got.Profiles) != len(want) {
		t.Fatalf("profiles = %s", h.out.String())
	}
	for _, p := range got.Profiles {
		if len(p.Key) == 0 {
			t.Errorf("%s: no key field in %s", p.Name, h.out.String())
			continue
		}
		var kv keyView
		if err := json.Unmarshal(p.Key, &kv); err != nil {
			t.Fatal(err)
		}
		w := want[p.Name]
		if kv.State != w.State || (kv.Tail == nil) != (w.Tail == nil) || (kv.Tail != nil && *kv.Tail != *w.Tail) {
			t.Errorf("%s: key = %s, want %+v", p.Name, p.Key, w)
		}
		if w.Tail == nil && !strings.Contains(string(p.Key), `"tail": null`) && !strings.Contains(string(p.Key), `"tail":null`) {
			t.Errorf("%s: tail must be an explicit null: %s", p.Name, p.Key)
		}
	}
	if strings.Contains(h.out.String(), "create_date") {
		t.Errorf("create_date must not be shown: %s", h.out.String())
	}
	assertNoFixtureKeys(t, h)
}

func TestShowKey(t *testing.T) {
	tests := []struct {
		name      string
		wantTable []string // fields of the KEY row
		wantState string
		wantTail  string
	}{
		{"dev", []string{"KEY", "stored", "…dev1"}, "stored", "dev1"},
		{"nine", []string{"KEY", "stored", "…1234"}, "stored", "1234"},
		{"eight", []string{"KEY", "stored"}, "stored", ""},
		{"bare", []string{"KEY", "none"}, "none", ""},
		{"bad", []string{"KEY", "invalid"}, "invalid", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &harness{dir: t.TempDir()}
			seedKeys(t, h)
			if err := h.run(t, nil, "show", tt.name); err != nil {
				t.Fatal(err)
			}
			var row []string
			for _, l := range strings.Split(h.out.String(), "\n") {
				if f := strings.Fields(l); len(f) > 0 && f[0] == "KEY" {
					row = f
				}
			}
			if !slices.Equal(row, tt.wantTable) {
				t.Errorf("KEY row = %q, want %q; out = %q", row, tt.wantTable, h.out.String())
			}
			assertNoFixtureKeys(t, h)

			if err := h.run(t, nil, "-o", "json", "show", tt.name); err != nil {
				t.Fatal(err)
			}
			var got struct {
				Profile struct {
					Key *keyView `json:"key"`
				} `json:"profile"`
			}
			if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			k := got.Profile.Key
			if k == nil || k.State != tt.wantState {
				t.Fatalf("key = %+v in %s, want state %q", k, h.out.String(), tt.wantState)
			}
			if (tt.wantTail == "") != (k.Tail == nil) || (k.Tail != nil && *k.Tail != tt.wantTail) {
				t.Errorf("tail = %v, want %q", k.Tail, tt.wantTail)
			}
			assertNoFixtureKeys(t, h)
		})
	}
}
