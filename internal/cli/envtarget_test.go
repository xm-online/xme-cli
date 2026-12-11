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

func TestRequireKey(t *testing.T) {
	saved := config.Identity{Kind: config.IdentitySaved, Name: "stage", Address: "https://stage.xme.example.test"}
	adhoc := config.Identity{Kind: config.IdentityAdHoc, Address: "https://adhoc.xme.example.test"}
	tests := []struct {
		name       string
		env        config.Environment
		wantReason string   // empty: RequireKey must return nil
		wantInMsg  []string // all must appear in the message
	}{
		{
			name:       "saved profile, no key",
			env:        config.Environment{Identity: saved, KeySource: config.KeySourceNone, KeyState: config.KeyNone},
			wantReason: "auth.key_missing",
			wantInMsg:  []string{"stage", "--interactive", "--api-key", "XME_API_KEY"},
		},
		{
			name:       "stored key invalid, no flag",
			env:        config.Environment{Identity: saved, KeySource: config.KeySourceNone, KeyState: config.KeyInvalid},
			wantReason: "auth.key_invalid",
			wantInMsg:  []string{"stage", "invalid", "--interactive", "--api-key"},
		},
		{
			name: "stored key invalid, flag wins",
			env:  config.Environment{Identity: saved, APIKey: "flagvalue1", KeySource: config.KeySourceFlag, KeyState: config.KeyInvalid},
		},
		{
			name: "env var key",
			env:  config.Environment{Identity: saved, APIKey: "envvalue1", KeySource: config.KeySourceEnv, KeyState: config.KeyNone},
		},
		{
			name: "stored key usable",
			env:  config.Environment{Identity: saved, APIKey: "storedvalue1", KeySource: config.KeySourceStored, KeyState: config.KeyStored},
		},
		{
			name: "ad-hoc with key",
			env:  config.Environment{Identity: adhoc, APIKey: "adhocvalue1", KeySource: config.KeySourceFlag, KeyState: config.KeyNone},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RequireKey(tt.env)
			if tt.wantReason == "" {
				if err != nil {
					t.Fatalf("RequireKey = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("RequireKey = nil, want auth error")
			}
			if got := clierr.ExitCode(err); got != 3 {
				t.Fatalf("exit code = %d, want 3", got)
			}
			if got := clierr.Kind(err); got != "auth" {
				t.Fatalf("kind = %q, want auth", got)
			}
			if got := clierr.Reason(err); got != tt.wantReason {
				t.Fatalf("reason = %q, want %q", got, tt.wantReason)
			}
			for _, s := range tt.wantInMsg {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("message %q lacks %q", err.Error(), s)
				}
			}
		})
	}
}

// The key_missing message must not claim the stored key is invalid, and key_invalid must not
// offer XME_API_KEY (it cannot fill in over an invalid stored key).
func TestRequireKeyMessagesDistinct(t *testing.T) {
	id := config.Identity{Kind: config.IdentitySaved, Name: "stage", Address: "https://stage.xme.example.test"}
	missing := RequireKey(config.Environment{Identity: id, KeyState: config.KeyNone})
	invalid := RequireKey(config.Environment{Identity: id, KeyState: config.KeyInvalid})
	if missing == nil || invalid == nil {
		t.Fatalf("want both errors, got %v / %v", missing, invalid)
	}
	if strings.Contains(missing.Error(), "invalid") {
		t.Errorf("key_missing message mentions invalid: %q", missing)
	}
	if strings.Contains(invalid.Error(), "XME_API_KEY") {
		t.Errorf("key_invalid message offers XME_API_KEY: %q", invalid)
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
