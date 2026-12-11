package cli

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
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
	if _, err := st.Add("keyed", "https://keyed.xme.example.test", "storedkey123"); err != nil {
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
		wantKey string // chosen API key
		wantSrc config.KeySource
	}{
		{
			name: "saved via flag",
			g:    GlobalOptions{Profile: "dev", Output: "table"},
			want: "Target: dev (https://dev.xme.example.test) via --profile\n",

			wantSrc: config.KeySourceNone,
		},
		{
			name:    "key from flag wins over stored",
			g:       GlobalOptions{Profile: "keyed", APIKey: "flagkey123", Output: "table"},
			want:    "Target: keyed (https://keyed.xme.example.test) via --profile\n",
			wantKey: "flagkey123",
			wantSrc: config.KeySourceFlag,
		},
		{
			name:    "key stored",
			g:       GlobalOptions{Profile: "keyed", Output: "table"},
			want:    "Target: keyed (https://keyed.xme.example.test) via --profile\n",
			wantKey: "storedkey123",
			wantSrc: config.KeySourceStored,
		},
		{
			name:    "key from env",
			env:     map[string]string{"XME_API_KEY": "envkey12345"},
			g:       GlobalOptions{Profile: "dev", Output: "table"},
			want:    "Target: dev (https://dev.xme.example.test) via --profile\n",
			wantKey: "envkey12345",
			wantSrc: config.KeySourceEnv,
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

			wantKey: "sekret",
			wantSrc: config.KeySourceEnv,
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
			if tt.wantSrc == "" {
				tt.wantSrc = config.KeySourceNone
			}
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
			case env.APIKey != tt.wantKey || env.KeySource != tt.wantSrc:
				t.Fatalf("key %q source %q, want %q source %q", env.APIKey, env.KeySource, tt.wantKey, tt.wantSrc)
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

// TestSingleSelectionReader pins AC-13: the environment selection sources (flags, variables, file)
// are read in one place. Only internal/cli/envtarget.go builds the resolver, and nothing under
// internal/ reads the process environment directly.
func TestSingleSelectionReader(t *testing.T) {
	var resolverCalls []string
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if perr != nil {
			return perr
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				x, _ := fn.X.(*ast.Ident)
				switch {
				case fn.Sel.Name == "NewResolver":
					resolverCalls = append(resolverCalls, filepath.ToSlash(path))
				case x != nil && x.Name == "os" && (fn.Sel.Name == "Getenv" || fn.Sel.Name == "LookupEnv"):
					t.Errorf("%s reads the process environment directly; use Deps.Getenv", path)
				}
			case *ast.Ident:
				if fn.Name == "NewResolver" {
					resolverCalls = append(resolverCalls, filepath.ToSlash(path))
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resolverCalls) != 1 || resolverCalls[0] != "../cli/envtarget.go" {
		t.Fatalf("config.NewResolver must be called only from internal/cli/envtarget.go, got %v", resolverCalls)
	}
}
