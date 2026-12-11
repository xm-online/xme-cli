package profile

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

func TestOverrideMessage(t *testing.T) {
	tests := []struct {
		name string
		src  config.Sources
		want string
	}{
		{"profile flag", config.Sources{ProfileFlag: "dev"}, "--profile dev overrides the current profile for this command"},
		{"address flag", config.Sources{BaseURLFlag: "https://x"}, "--base-url https://x overrides the current profile for this command"},
		{"address env", config.Sources{BaseURLEnv: "https://x"}, "XME_BASE_URL=https://x overrides the current profile for commands in this shell"},
		{"profile env", config.Sources{ProfileEnv: "dev"}, "XME_PROFILE=dev overrides the current profile for commands in this shell"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, ok := tt.src.HighestActive()
			if !ok {
				t.Fatal("no active source")
			}
			if got := overrideMessage(src, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOverrideMessageHidesCredentials(t *testing.T) {
	for _, s := range []config.Sources{
		{BaseURLFlag: "https://u:s3cret@a.example.test", BaseURLEnv: "https://u:s3cret@b.example.test"},
		{BaseURLFlag: "https://u:p#s3cret@a.example.test", BaseURLEnv: "https://u:p?s3cret@b.example.test"},
	} {
		assertOverrideHidesCredentials(t, s)
	}
}

func assertOverrideHidesCredentials(t *testing.T, s config.Sources) {
	t.Helper()
	for _, src := range []config.Source{config.SourceAddressFlag, config.SourceAddressEnv} {
		msg := overrideMessage(src, s)
		if strings.Contains(msg, "s3cret") {
			t.Errorf("%s: message leaks credentials: %s", src, msg)
		}
	}
}

// profile.key_unused: list, show, use and remove warn when --api-key is given; the exit is unchanged.
func TestKeyUnusedWarning(t *testing.T) {
	const wantMsg = "--api-key is not used by this command"
	flagKey := config.Sources{APIKeyFlag: "Fq2Lw8RtYu5Hn4Jc"}
	cmds := map[string][]string{
		"list":   {"list"},
		"show":   {"show", "dev"},
		"use":    {"use", "prod"},
		"remove": {"remove", "prod", "--yes"},
	}
	for name, args := range cmds {
		t.Run(name+" table", func(t *testing.T) {
			h := &harness{dir: t.TempDir(), sources: &flagKey}
			seedKeys(t, h)
			if _, err := config.NewProfileStore(h.dir).Add("prod", "https://prod.xme.example.test", ""); err != nil {
				t.Fatal(err)
			}
			if err := h.run(t, nil, args...); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(h.errOut.String(), "Warning: "+wantMsg) {
				t.Errorf("stderr = %q, want warning %q", h.errOut.String(), wantMsg)
			}
			if strings.Contains(h.out.String(), wantMsg) {
				t.Errorf("warning leaked to stdout: %q", h.out.String())
			}
			assertNoKey(t, flagKey.APIKeyFlag, h.out.String(), h.errOut.String())
		})
		t.Run(name+" json", func(t *testing.T) {
			h := &harness{dir: t.TempDir(), sources: &flagKey}
			seedKeys(t, h)
			if _, err := config.NewProfileStore(h.dir).Add("prod", "https://prod.xme.example.test", ""); err != nil {
				t.Fatal(err)
			}
			if err := h.run(t, nil, append([]string{"-o", "json"}, args...)...); err != nil {
				t.Fatal(err)
			}
			var got struct {
				Warnings []output.Warning `json:"warnings"`
			}
			if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, w := range got.Warnings {
				if w.Code == "profile.key_unused" {
					found = true
					if w.Message != wantMsg {
						t.Errorf("message = %q, want %q", w.Message, wantMsg)
					}
				}
			}
			if !found {
				t.Errorf("warnings = %+v, want profile.key_unused", got.Warnings)
			}
			assertNoKey(t, flagKey.APIKeyFlag, h.out.String(), h.errOut.String())
		})
	}
}

// Only the flag warns: XME_API_KEY (and no key at all) leaves the warnings untouched.
func TestKeyUnusedNotWarnedWithoutFlag(t *testing.T) {
	for _, tt := range []struct {
		name string
		src  config.Sources
	}{
		{"no key", config.Sources{}},
		{"env key only", config.Sources{APIKeyEnv: "Xv3Bn6Mk9Pq2Wd7Z"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := tt.src
			h := &harness{dir: t.TempDir(), sources: &src}
			seedKeys(t, h)
			for _, args := range [][]string{{"list"}, {"show", "dev"}, {"use", "bare"}, {"remove", "bare", "--yes"}} {
				if err := h.run(t, nil, append([]string{"-o", "json"}, args...)...); err != nil {
					t.Fatal(err)
				}
				if strings.Contains(h.out.String(), "profile.key_unused") || h.errOut.Len() != 0 {
					t.Errorf("%v: unexpected warning: out=%q err=%q", args, h.out.String(), h.errOut.String())
				}
			}
		})
	}
}
