package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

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
		Streams:  output.Streams{In: strings.NewReader(""), Out: h.out, ErrOut: h.errOut},
		Store:    func() *config.ProfileStore { return config.NewProfileStore(h.dir) },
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
		f := &prompt.Fake{Texts: []string{"bad name", "dev", "ftp://x", "https://dev.xme.example.test"}}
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
		f := &prompt.Fake{Texts: []string{"https://dev.xme.example.test"}}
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
