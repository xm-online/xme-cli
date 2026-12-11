package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

// fixedNow is the injected clock of every harness store.
var fixedNow = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

const (
	// testKey is the key typed or piped at the key prompt; flagKey is the one given by --api-key.
	testKey = "zq81-Lm0Tx7vBd3Rk"
	flagKey = "fl4g-Ww9Hy2NcPe6u"
	keyTail = "d3Rk"
)

const keyNotSavedMsg = "API keys are saved only by `profile add --interactive`; --api-key was not saved"

type harness struct {
	out, errOut *bytes.Buffer
	dir         string
	// sources, when set, is what Deps.Sources returns (global flags and variables).
	sources *config.Sources
}

func (h *harness) run(t *testing.T, p prompt.Prompter, args ...string) error {
	t.Helper()
	h.out, h.errOut = &bytes.Buffer{}, &bytes.Buffer{}
	deps := Deps{
		Streams: output.Streams{In: strings.NewReader(""), Out: h.out, ErrOut: h.errOut},
		Store: func() *config.ProfileStore {
			return config.NewProfileStore(h.dir).WithClock(func() time.Time { return fixedNow })
		},
		Prompter: p,
	}
	if h.sources != nil {
		src := *h.sources
		deps.Sources = func() config.Sources { return src }
	}
	root := &cobra.Command{Use: "xme", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().StringP("output", "o", "table", "")
	root.PersistentFlags().Bool("interactive", false, "")
	root.PersistentFlags().String("base-url", "", "")
	root.AddCommand(NewCmd(deps))
	root.SetArgs(append([]string{"profile"}, args...))
	return root.Execute()
}

func reasonOf(err error) string {
	var ce *config.Error
	if errors.As(err, &ce) {
		return ce.Reason
	}
	return ""
}

func TestAddTable(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantOut    string
		wantErrOut string
	}{
		{"https", []string{"add", "dev", "https://dev.xme.example.test"},
			"Added profile \"dev\" (https://dev.xme.example.test), now current\n", ""},
		{"http warns", []string{"add", "dev", "http://dev.xme.example.test"},
			"Added profile \"dev\" (http://dev.xme.example.test), now current\n", "Warning: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &harness{dir: t.TempDir()}
			if err := h.run(t, nil, tt.args...); err != nil {
				t.Fatal(err)
			}
			if h.out.String() != tt.wantOut {
				t.Errorf("stdout = %q, want %q", h.out.String(), tt.wantOut)
			}
			if !strings.Contains(h.errOut.String(), tt.wantErrOut) || (tt.wantErrOut == "" && h.errOut.Len() > 0) {
				t.Errorf("stderr = %q, want containing %q", h.errOut.String(), tt.wantErrOut)
			}
		})
	}
}

func TestAddJSON(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	if err := h.run(t, nil, "-o", "json", "add", "dev", "http://dev.xme.example.test"); err != nil {
		t.Fatal(err)
	}
	if h.errOut.Len() != 0 {
		t.Errorf("stderr = %q, want empty", h.errOut.String())
	}
	var got struct {
		Profile  profileJSON      `json:"profile"`
		Warnings []output.Warning `json:"warnings"`
	}
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Profile != (profileJSON{Name: "dev", BaseURL: "http://dev.xme.example.test", Current: true, Key: keyJSON{State: "none"}}) {
		t.Errorf("profile = %+v", got.Profile)
	}
	if len(got.Warnings) != 1 || got.Warnings[0].Code != "profile.insecure_address" {
		t.Errorf("warnings = %v", got.Warnings)
	}
}

func TestAddErrors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantReason string
		wantMsg    []string
	}{
		{"no args", []string{"add"}, config.ReasonInputMissing, []string{"name", "base-url"}},
		{"only name", []string{"add", "dev"}, config.ReasonInputMissing, []string{"base-url"}},
		{"global base-url flag is not the address", []string{"--base-url", "https://x.example.test", "add", "dev"}, config.ReasonInputMissing, []string{"base-url"}},
		{"bad name", []string{"add", "bad name", "https://x.example.test"}, config.ReasonInvalidName, nil},
		{"bad address", []string{"add", "dev", "ftp://x"}, config.ReasonInvalidAddress, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &harness{dir: t.TempDir()}
			err := h.run(t, nil, tt.args...)
			if err == nil {
				t.Fatal("want error")
			}
			if got := reasonOf(err); got != tt.wantReason {
				t.Errorf("reason = %q, want %q", got, tt.wantReason)
			}
			for _, m := range tt.wantMsg {
				if !strings.Contains(err.Error(), m) {
					t.Errorf("error %q lacks %q", err, m)
				}
			}
		})
	}
}

func TestAddInteractive(t *testing.T) {
	t.Run("prompts for both and revalidates", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		f := &prompt.Fake{Texts: []string{"bad name", "dev", "ftp://x", "https://dev.xme.example.test"}, Secrets: []string{testKey}}
		if err := h.run(t, f, "--interactive", "add"); err != nil {
			t.Fatal(err)
		}
		if len(f.Rejections) != 2 {
			t.Errorf("rejections = %v, want 2", f.Rejections)
		}
		if !strings.Contains(h.out.String(), `Added profile "dev" (https://dev.xme.example.test)`) {
			t.Errorf("stdout = %q", h.out.String())
		}
	})
	t.Run("prompts only for empty fields", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		f := &prompt.Fake{Texts: []string{"https://dev.xme.example.test"}, Secrets: []string{testKey}}
		if err := h.run(t, f, "--interactive", "add", "dev"); err != nil {
			t.Fatal(err)
		}
		if len(f.Texts) != 0 {
			t.Errorf("unused answers: %v", f.Texts)
		}
	})
	t.Run("abort saves nothing", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		if err := h.run(t, &prompt.Fake{Abort: true}, "--interactive", "add"); err == nil {
			t.Fatal("want error")
		}
		l, err := config.NewProfileStore(h.dir).List()
		if err != nil || len(l.Profiles) != 0 {
			t.Errorf("profiles = %v, err = %v", l.Profiles, err)
		}
	})
}

// spyPrompter records the titles of key prompts.
type spyPrompter struct {
	*prompt.Fake
	secretTitles []string
}

func (s *spyPrompter) Secret(title string, validate func(string) error) (string, error) {
	s.secretTitles = append(s.secretTitles, title)
	return s.Fake.Secret(title, validate)
}

func (h *harness) file(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(h.dir, "config.yaml"))
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatal(err)
	}
	return string(b)
}

// noKeyLeak fails when any 6+ character piece of a key appears in stdout or stderr.
func (h *harness) noKeyLeak(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		for i := 0; i+6 <= len(k); i++ {
			piece := k[i : i+6]
			if strings.Contains(h.out.String(), piece) || strings.Contains(h.errOut.String(), piece) {
				t.Errorf("key piece %q leaked; stdout = %q, stderr = %q", piece, h.out.String(), h.errOut.String())
			}
		}
	}
}

func TestAddInteractiveKey(t *testing.T) {
	const wantTable = "Added profile \"dev\" (https://dev.xme.example.test) with a stored key, now current\n"

	t.Run("key typed after name and address is saved with create_date", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		f := &spyPrompter{Fake: &prompt.Fake{Texts: []string{"dev", "https://dev.xme.example.test"}, Secrets: []string{testKey}}}
		if err := h.run(t, f, "--interactive", "add"); err != nil {
			t.Fatal(err)
		}
		if h.out.String() != wantTable {
			t.Errorf("stdout = %q, want %q", h.out.String(), wantTable)
		}
		if h.errOut.Len() != 0 {
			t.Errorf("stderr = %q, want empty", h.errOut.String())
		}
		if len(f.secretTitles) != 1 || f.secretTitles[0] != "API key (from XME Admin UI)" {
			t.Errorf("key prompts = %q", f.secretTitles)
		}
		file := h.file(t)
		for _, want := range []string{"name: dev", "base_url: https://dev.xme.example.test", "api_key: " + testKey, "create_date: 2026-12-11T10:00:00Z"} {
			if !strings.Contains(file, want) {
				t.Errorf("file lacks %q:\n%s", want, file)
			}
		}
		h.noKeyLeak(t, testKey)
	})
	t.Run("key prompt is shown when name and address are arguments", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		f := &spyPrompter{Fake: &prompt.Fake{Secrets: []string{testKey}}}
		if err := h.run(t, f, "--interactive", "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		if len(f.secretTitles) != 1 {
			t.Errorf("key prompts = %q, want 1", f.secretTitles)
		}
		if !strings.Contains(h.file(t), "api_key: "+testKey) {
			t.Errorf("key not saved:\n%s", h.file(t))
		}
	})
	t.Run("blank and broken keys are asked again, accepted key is trimmed", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		f := &prompt.Fake{Secrets: []string{"", "   ", "two words", "tab\there", "line\nbreak", "  " + testKey + "\n"}}
		if err := h.run(t, f, "--interactive", "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		if len(f.Secrets) != 0 {
			t.Errorf("unused answers: %q", f.Secrets)
		}
		file := h.file(t)
		if !strings.Contains(file, "api_key: "+testKey+"\n") {
			t.Errorf("trimmed key not saved:\n%s", file)
		}
		h.noKeyLeak(t, testKey)
	})
	t.Run("json shows state and tail, never the key", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		f := &prompt.Fake{Secrets: []string{testKey}}
		if err := h.run(t, f, "-o", "json", "--interactive", "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		var got addResultJSON
		if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		tail := keyTail
		if got.Profile.Key.State != "stored" || got.Profile.Key.Tail == nil || *got.Profile.Key.Tail != tail {
			t.Errorf("key = %+v, want stored with tail %s", got.Profile.Key, tail)
		}
		if len(got.Warnings) != 0 || h.errOut.Len() != 0 {
			t.Errorf("warnings = %v, stderr = %q", got.Warnings, h.errOut.String())
		}
		if strings.Contains(h.out.String(), testKey[:len(testKey)-4]) {
			t.Errorf("stdout shows more than the tail: %q", h.out.String())
		}
	})
	t.Run("checks run before the key prompt", func(t *testing.T) {
		tests := []struct {
			name       string
			args       []string
			seed       bool
			wantReason string
		}{
			{"duplicate name in any case", []string{"--interactive", "add", "DEV", "https://other.xme.example.test"}, true, config.ReasonNameTaken},
			{"duplicate name typed at the prompt", []string{"--interactive", "add"}, true, config.ReasonNameTaken},
			{"invalid name argument", []string{"--interactive", "add", "bad name", "https://x.example.test"}, false, config.ReasonInvalidName},
			{"invalid address argument", []string{"--interactive", "add", "dev", "ftp://x"}, false, config.ReasonInvalidAddress},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				h := &harness{dir: t.TempDir()}
				if tt.seed {
					if err := h.run(t, nil, "add", "dev", "https://dev.xme.example.test"); err != nil {
						t.Fatal(err)
					}
				}
				f := &spyPrompter{Fake: &prompt.Fake{Texts: []string{"dev", "https://other.xme.example.test"}, Secrets: []string{testKey}}}
				err := h.run(t, f, tt.args...)
				if got := reasonOf(err); got != tt.wantReason {
					t.Fatalf("reason = %q (err %v), want %q", got, err, tt.wantReason)
				}
				if len(f.secretTitles) != 0 {
					t.Errorf("key was asked: %q", f.secretTitles)
				}
				if strings.Contains(h.file(t), testKey) {
					t.Error("key saved")
				}
			})
		}
	})
	t.Run("unreadable profile file stops before the key prompt", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		if err := os.WriteFile(filepath.Join(h.dir, "config.yaml"), []byte("version: [\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		f := &spyPrompter{Fake: &prompt.Fake{Secrets: []string{testKey}}}
		if err := h.run(t, f, "--interactive", "add", "dev", "https://dev.xme.example.test"); err == nil {
			t.Fatal("want error")
		}
		if len(f.secretTitles) != 0 {
			t.Errorf("key was asked: %q", f.secretTitles)
		}
	})
	t.Run("abort or end of input at the key step saves nothing", func(t *testing.T) {
		tests := []struct {
			name string
			f    *prompt.Fake
		}{
			{"end of input", &prompt.Fake{}},
			{"only broken answers then end", &prompt.Fake{Secrets: []string{"", "two words"}}},
			{"abort", &prompt.Fake{Abort: true}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				h := &harness{dir: t.TempDir()}
				err := h.run(t, tt.f, "--interactive", "add", "dev", "https://dev.xme.example.test")
				if err == nil {
					t.Fatal("want error")
				}
				if !errors.Is(err, prompt.ErrAborted) || reasonOf(err) != "" {
					t.Errorf("err = %v, want untyped prompt.ErrAborted", err)
				}
				if h.out.Len() != 0 {
					t.Errorf("stdout = %q, want empty", h.out.String())
				}
				if file := h.file(t); strings.Contains(file, "dev") {
					t.Errorf("profile saved:\n%s", file)
				}
				entries, _ := os.ReadDir(h.dir)
				for _, e := range entries {
					if e.Name() != "config.yaml" {
						t.Errorf("leftover file %s", e.Name())
					}
				}
			})
		}
	})
	t.Run("--api-key with --interactive is ignored and warned", func(t *testing.T) {
		h := &harness{dir: t.TempDir(), sources: &config.Sources{APIKeyFlag: flagKey}}
		f := &spyPrompter{Fake: &prompt.Fake{Secrets: []string{testKey}}}
		if err := h.run(t, f, "--interactive", "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		if len(f.secretTitles) != 1 {
			t.Errorf("key prompts = %q, want 1", f.secretTitles)
		}
		file := h.file(t)
		if !strings.Contains(file, "api_key: "+testKey) || strings.Contains(file, flagKey) {
			t.Errorf("file must hold the prompted key only:\n%s", file)
		}
		if h.out.String() != wantTable {
			t.Errorf("stdout = %q, want %q", h.out.String(), wantTable)
		}
		if want := "Warning: " + keyNotSavedMsg + "\n"; h.errOut.String() != want {
			t.Errorf("stderr = %q, want %q", h.errOut.String(), want)
		}
		h.noKeyLeak(t, testKey, flagKey)
	})
	t.Run("--api-key with --interactive, json warning", func(t *testing.T) {
		h := &harness{dir: t.TempDir(), sources: &config.Sources{APIKeyFlag: flagKey}}
		f := &prompt.Fake{Secrets: []string{testKey}}
		if err := h.run(t, f, "-o", "json", "--interactive", "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		var got addResultJSON
		if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Warnings) != 1 || got.Warnings[0].Code != "profile.key_not_saved" || got.Warnings[0].Message != keyNotSavedMsg {
			t.Errorf("warnings = %+v", got.Warnings)
		}
		if got.Profile.Key.State != "stored" {
			t.Errorf("key = %+v, want stored", got.Profile.Key)
		}
		h.noKeyLeak(t, testKey, flagKey)
	})
}

func TestAddFlagsOnlyKey(t *testing.T) {
	t.Run("saves without a key but with create_date", func(t *testing.T) {
		h := &harness{dir: t.TempDir()}
		if err := h.run(t, nil, "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		file := h.file(t)
		if strings.Contains(file, "api_key") || !strings.Contains(file, "create_date: 2026-12-11T10:00:00Z") {
			t.Errorf("file:\n%s", file)
		}
	})
	t.Run("--api-key succeeds, is not saved, warns in table", func(t *testing.T) {
		h := &harness{dir: t.TempDir(), sources: &config.Sources{APIKeyFlag: flagKey}}
		if err := h.run(t, nil, "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		if want := "Added profile \"dev\" (https://dev.xme.example.test), now current\n"; h.out.String() != want {
			t.Errorf("stdout = %q, want %q", h.out.String(), want)
		}
		if want := "Warning: " + keyNotSavedMsg + "\n"; h.errOut.String() != want {
			t.Errorf("stderr = %q, want %q", h.errOut.String(), want)
		}
		if strings.Contains(h.file(t), "api_key") || strings.Contains(h.file(t), flagKey) {
			t.Errorf("key saved:\n%s", h.file(t))
		}
		h.noKeyLeak(t, flagKey)
	})
	t.Run("--api-key warns in json, key state none", func(t *testing.T) {
		h := &harness{dir: t.TempDir(), sources: &config.Sources{APIKeyFlag: flagKey}}
		if err := h.run(t, nil, "-o", "json", "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		var got addResultJSON
		if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Warnings) != 1 || got.Warnings[0].Code != "profile.key_not_saved" || got.Warnings[0].Message != keyNotSavedMsg {
			t.Errorf("warnings = %+v", got.Warnings)
		}
		if got.Profile.Key.State != "none" || got.Profile.Key.Tail != nil {
			t.Errorf("key = %+v, want none", got.Profile.Key)
		}
		if h.errOut.Len() != 0 {
			t.Errorf("stderr = %q, want empty in json", h.errOut.String())
		}
		h.noKeyLeak(t, flagKey)
	})
	t.Run("XME_API_KEY set gives no warning", func(t *testing.T) {
		h := &harness{dir: t.TempDir(), sources: &config.Sources{APIKeyEnv: flagKey}}
		if err := h.run(t, nil, "add", "dev", "https://dev.xme.example.test"); err != nil {
			t.Fatal(err)
		}
		if h.errOut.Len() != 0 {
			t.Errorf("stderr = %q, want empty", h.errOut.String())
		}
		if strings.Contains(h.file(t), "api_key") {
			t.Errorf("key saved:\n%s", h.file(t))
		}
	})
}

// A profile removed and re-added flags-only starts without a key (env-profiles AC-10, now: key state none).
func TestReAddedProfileStartsWithoutKey(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	f := &spyPrompter{Fake: &prompt.Fake{Secrets: []string{testKey}}}
	if err := h.run(t, f, "--interactive", "add", "dev", "https://dev.xme.example.test"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.file(t), "api_key: "+testKey) {
		t.Fatalf("setup: key not stored:\n%s", h.file(t))
	}
	if err := h.run(t, nil, "remove", "dev", "--yes"); err != nil {
		t.Fatal(err)
	}
	if err := h.run(t, nil, "-o", "json", "add", "dev", "https://dev.xme.example.test"); err != nil {
		t.Fatal(err)
	}
	var got addResultJSON
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Profile.Key.State != "none" || got.Profile.Key.Tail != nil {
		t.Errorf("key = %+v, want state none and no tail", got.Profile.Key)
	}
	if strings.Contains(h.file(t), "api_key") || strings.Contains(h.file(t), testKey) {
		t.Errorf("re-added profile kept the old key:\n%s", h.file(t))
	}
}
