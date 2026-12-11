package profile

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

func TestResolveKeyRowAndJSON(t *testing.T) {
	saved := config.Identity{Kind: config.IdentitySaved, Name: "dev", Address: "https://dev.xme.example.test"}
	adHoc := config.Identity{Kind: config.IdentityAdHoc, Address: "https://adhoc.xme.example.test"}
	tests := []struct {
		name       string
		env        config.Environment
		wantRow    []string // fields of the KEY row
		wantSource string
		wantState  string
		wantTail   string // "" means JSON null
	}{
		{"stored", config.Environment{Identity: saved, Source: config.SourceProfileFlag, APIKey: keyLong, KeySource: config.KeySourceStored, KeyState: config.KeyStored},
			[]string{"KEY", "stored", "…dev1"}, "stored", "stored", "dev1"},
		{"stored 8 chars", config.Environment{Identity: saved, Source: config.SourceProfileFlag, APIKey: keyEight, KeySource: config.KeySourceStored, KeyState: config.KeyStored},
			[]string{"KEY", "stored"}, "stored", "stored", ""},
		{"flag over stored", config.Environment{Identity: saved, Source: config.SourceProfileFlag, APIKey: keyNine, KeySource: config.KeySourceFlag, KeyState: config.KeyStored},
			[]string{"KEY", "flag", "…1234"}, "flag", "stored", "1234"},
		{"flag over invalid", config.Environment{Identity: saved, Source: config.SourceProfileFlag, APIKey: keyNine, KeySource: config.KeySourceFlag, KeyState: config.KeyInvalid},
			[]string{"KEY", "flag", "…1234"}, "flag", "invalid", "1234"},
		{"env on profile without key", config.Environment{Identity: saved, Source: config.SourceProfileFlag, APIKey: keyLong, KeySource: config.KeySourceEnv, KeyState: config.KeyNone},
			[]string{"KEY", "XME_API_KEY", "…dev1"}, "env", "none", "dev1"},
		{"env 8 chars", config.Environment{Identity: saved, Source: config.SourceProfileFlag, APIKey: keyEight, KeySource: config.KeySourceEnv, KeyState: config.KeyNone},
			[]string{"KEY", "XME_API_KEY"}, "env", "none", ""},
		{"none", config.Environment{Identity: saved, Source: config.SourceProfileFlag, KeySource: config.KeySourceNone, KeyState: config.KeyNone},
			[]string{"KEY", "none"}, "none", "none", ""},
		{"invalid, no flag", config.Environment{Identity: saved, Source: config.SourceProfileFlag, KeySource: config.KeySourceNone, KeyState: config.KeyInvalid},
			[]string{"KEY", "none", "(stored", "key", "invalid)"}, "none", "invalid", ""},
		{"ad-hoc flag", config.Environment{Identity: adHoc, Source: config.SourceAddressFlag, APIKey: keyLong, KeySource: config.KeySourceFlag, KeyState: config.KeyNone},
			[]string{"KEY", "flag", "…dev1"}, "flag", "none", "dev1"},
		{"ad-hoc env", config.Environment{Identity: adHoc, Source: config.SourceAddressEnv, APIKey: keyNine, KeySource: config.KeySourceEnv, KeyState: config.KeyNone},
			[]string{"KEY", "XME_API_KEY", "…1234"}, "env", "none", "1234"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			deps := Deps{Streams: output.Streams{In: strings.NewReader(""), Out: &out, ErrOut: &errOut}}
			if err := runResolve(deps, resolveOptions{Format: output.FormatTable}, tt.env); err != nil {
				t.Fatal(err)
			}
			var row []string
			for _, l := range strings.Split(out.String(), "\n") {
				if f := strings.Fields(l); len(f) > 0 && f[0] == "KEY" {
					row = f
				}
			}
			if !slices.Equal(row, tt.wantRow) {
				t.Errorf("KEY row = %q, want %q; out = %q", row, tt.wantRow, out.String())
			}
			assertNoKey(t, tt.env.APIKey, out.String(), errOut.String())

			out.Reset()
			errOut.Reset()
			if err := runResolve(deps, resolveOptions{Format: output.FormatJSON}, tt.env); err != nil {
				t.Fatal(err)
			}
			var got struct {
				Environment struct {
					Key *struct {
						Source string  `json:"source"`
						State  string  `json:"state"`
						Tail   *string `json:"tail"`
					} `json:"key"`
				} `json:"environment"`
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			k := got.Environment.Key
			if k == nil {
				t.Fatalf("no environment.key in %s", out.String())
			}
			if k.Source != tt.wantSource || k.State != tt.wantState {
				t.Errorf("key = %+v, want source %q state %q", k, tt.wantSource, tt.wantState)
			}
			if (tt.wantTail == "") != (k.Tail == nil) || (k.Tail != nil && *k.Tail != tt.wantTail) {
				t.Errorf("tail = %v, want %q", k.Tail, tt.wantTail)
			}
			if tt.wantTail == "" && !strings.Contains(out.String(), `"tail": null`) {
				t.Errorf("tail must be an explicit null: %s", out.String())
			}
			assertNoKey(t, tt.env.APIKey, out.String(), errOut.String())
			if strings.Contains(out.String(), "profile.key_unused") || strings.Contains(errOut.String(), "profile.key_unused") {
				t.Errorf("resolve must never warn key_unused")
			}
		})
	}
}
