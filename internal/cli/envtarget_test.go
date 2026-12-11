package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

func targetDeps(t *testing.T, env map[string]string) (Deps, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	st := config.NewProfileStore(dir)
	if _, err := st.Add("dev", "https://dev.xme.example.test", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Add("plain", "http://plain.xme.example.test", ""); err != nil {
		t.Fatal(err)
	}
	var errOut bytes.Buffer
	return Deps{
		Streams:   output.Streams{In: strings.NewReader(""), Out: &bytes.Buffer{}, ErrOut: &errOut},
		Getenv:    func(k string) string { return env[k] },
		ConfigDir: dir,
	}, &errOut
}

func TestResolveTarget(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		g       GlobalOptions
		want    string // exact stderr
		wantErr string // reason, when resolution must fail
		wantEnv string // identity address
	}{
		{
			name: "saved via flag",
			g:    GlobalOptions{Profile: "dev", Output: "table"},
			want: "Target: dev (https://dev.xme.example.test) via --profile\n",
		},
		{
			name: "current profile",
			g:    GlobalOptions{Output: "table"},
			want: "Target: dev (https://dev.xme.example.test) via current profile\n",
		},
		{
			name: "ad-hoc from env never shows key",
			env:  map[string]string{"XME_BASE_URL": "https://stage.xme.example.test/gw", "XME_API_KEY": "sekret"},
			g:    GlobalOptions{Output: "table"},
			want: "Target: ad-hoc (https://stage.xme.example.test/gw) via XME_BASE_URL\n",
		},
		{
			name: "http warns",
			g:    GlobalOptions{Profile: "plain", Output: "table"},
			want: "Target: plain (http://plain.xme.example.test) via --profile\n" +
				"Warning: http://plain.xme.example.test is not encrypted; credentials sent to it travel in plain text\n",
		},
		{
			name: "json is silent",
			g:    GlobalOptions{Profile: "plain", Output: "json"},
			want: "",
		},
		{
			name:    "failure prints no target",
			g:       GlobalOptions{Profile: "nope", Output: "table"},
			want:    "",
			wantErr: config.ReasonNotFound,
		},
		{
			name: "profile from env",
			env:  map[string]string{"XME_PROFILE": "dev"},
			g:    GlobalOptions{Output: "table"},
			want: "Target: dev (https://dev.xme.example.test) via XME_PROFILE\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps, errOut := targetDeps(t, tt.env)
			g := tt.g
			env, err := ResolveTarget(&cobra.Command{}, deps, &g)
			switch {
			case tt.wantErr != "":
				if clierr.Reason(err) != tt.wantErr || clierr.ExitCode(err) != clierr.CodeNotFound {
					t.Fatalf("err = %v reason %q", err, clierr.Reason(err))
				}
			case err != nil:
				t.Fatal(err)
			case env.Identity.Address == "":
				t.Fatal("empty environment")
			}
			if got := errOut.String(); got != tt.want {
				t.Fatalf("stderr = %q, want %q", got, tt.want)
			}
			if strings.Contains(errOut.String(), "sekret") {
				t.Fatal("api key leaked")
			}
		})
	}
}

func TestMapConfigError(t *testing.T) {
	tests := []struct {
		kind config.Kind
		code int
	}{
		{config.KindUsage, clierr.CodeUsage},
		{config.KindNotFound, clierr.CodeNotFound},
		{config.KindConflict, clierr.CodeConflict},
		{config.KindGeneral, clierr.CodeGeneral},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			in := &config.Error{Kind: tt.kind, Reason: "x.y", Msg: "boom"}
			got := mapError(in)
			if clierr.ExitCode(got) != tt.code || clierr.Reason(got) != "x.y" || got.Error() != "boom" {
				t.Fatalf("got %v code %d reason %q", got, clierr.ExitCode(got), clierr.Reason(got))
			}
		})
	}
	plain := errors.New("plain")
	if !errors.Is(mapError(plain), plain) {
		t.Fatal("untyped error must pass through")
	}
	if mapError(nil) != nil {
		t.Fatal("nil must stay nil")
	}
}
