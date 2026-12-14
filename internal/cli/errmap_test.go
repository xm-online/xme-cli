package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/cli/envkey"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

// errRun runs the real command line with a profile folder and environment and returns the
// exit code and the decoded JSON error envelope written to stderr. stdin feeds piped prompts.
func errRun(t *testing.T, stdin, dir string, env map[string]string, args ...string) (int, map[string]string) {
	t.Helper()
	var out, errOut bytes.Buffer
	streams := output.Streams{In: strings.NewReader(stdin), Out: &out, ErrOut: &errOut}
	err := Execute(context.Background(), append(args, "-o", "json"), Deps{
		Streams:   streams,
		Prompter:  prompt.NewHuh(streams),
		Getenv:    func(k string) string { return env[k] },
		ConfigDir: dir,
	})
	var body struct {
		Error map[string]string `json:"error"`
	}
	if jerr := json.Unmarshal(errOut.Bytes(), &body); jerr != nil {
		t.Fatalf("stderr is not the JSON error envelope: %q (%v)", errOut.String(), jerr)
	}
	return clierr.ExitCode(err), body.Error
}

func writeProfileFile(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

const oneProfile = "version: 1\ncurrent: dev\nprofiles:\n  - name: dev\n    base_url: https://dev.xme.example.test\n"

// TestReasonPinTable pins every reason of env-profiles and login contracts/cli.md §5 to the
// exit code and JSON `code` the user sees, driving the real command line.
func TestReasonPinTable(t *testing.T) {
	adhoc := func(addr, key string) map[string]string {
		m := map[string]string{"XME_BASE_URL": addr}
		if key != "" {
			m["XME_API_KEY"] = key
		}
		return m
	}
	tests := []struct {
		reason string
		exit   int
		code   string
		setup  func(t *testing.T) string // profile folder
		env    map[string]string
		stdin  string
		args   []string
	}{
		{reason: config.ReasonInputMissing, exit: 2, code: "usage", args: []string{"profile", "add"}},
		{reason: config.ReasonInvalidName, exit: 2, code: "usage", args: []string{"profile", "add", "bad name", "https://x.xme.example.test"}},
		{reason: config.ReasonInvalidAddress, exit: 2, code: "usage", args: []string{"profile", "add", "dev", "not-an-address"}},
		{reason: config.ReasonConfirmationRequired, exit: 2, code: "usage",
			setup: func(t *testing.T) string { return writeProfileFile(t, oneProfile) },
			args:  []string{"profile", "remove", "dev"}},
		{reason: config.ReasonEnvNotSelected, exit: 2, code: "usage", args: []string{"profile", "resolve"}},
		{reason: config.ReasonEnvAPIKeyMissing, exit: 2, code: "usage",
			env: adhoc("https://stage.xme.example.test", ""), args: []string{"profile", "resolve"}},
		{reason: config.ReasonEnvInvalidAddress, exit: 2, code: "usage",
			env: adhoc("ftp://stage.xme.example.test", "k1"), args: []string{"profile", "resolve"}},
		{reason: config.ReasonNotFound, exit: 4, code: "not_found", args: []string{"profile", "resolve", "--profile", "nope"}},
		{reason: config.ReasonNameTaken, exit: 5, code: "conflict",
			setup: func(t *testing.T) string { return writeProfileFile(t, oneProfile) },
			args:  []string{"profile", "add", "DEV", "https://other.xme.example.test"}},
		{reason: config.ReasonFileUnreadable, exit: 1, code: "error",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				if err := os.Mkdir(filepath.Join(dir, "config.yaml"), 0o700); err != nil {
					t.Fatal(err)
				}
				return dir
			},
			args: []string{"profile", "list"}},
		{reason: config.ReasonFileMalformed, exit: 1, code: "error",
			setup: func(t *testing.T) string { return writeProfileFile(t, "version: 1\nprofiles: [") },
			args:  []string{"profile", "list"}},
		{reason: config.ReasonFileVersionUnsupported, exit: 1, code: "error",
			setup: func(t *testing.T) string { return writeProfileFile(t, "version: 99\n") },
			args:  []string{"profile", "list"}},
		{reason: config.ReasonFileWriteFailed, exit: 1, code: "error",
			setup: func(t *testing.T) string {
				if os.Getuid() == 0 {
					t.Skip("read-only folder is writable for root")
				}
				dir := t.TempDir()
				if err := os.Chmod(dir, 0o500); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
				return dir
			},
			args: []string{"profile", "add", "dev", "https://dev.xme.example.test"}},
		{reason: prompt.ReasonRejected, exit: 2, code: "usage",
			stdin: "sk.live+abc/DEF=123456\n", args: []string{"profile", "add", "--interactive"}},
	}
	pinned := map[string]bool{}
	for _, tt := range tests {
		pinned[tt.reason] = true
		t.Run(tt.reason, func(t *testing.T) {
			dir := t.TempDir()
			if tt.setup != nil {
				dir = tt.setup(t)
			}
			exit, e := errRun(t, tt.stdin, dir, tt.env, tt.args...)
			if exit != tt.exit || e["code"] != tt.code || e["reason"] != tt.reason {
				t.Fatalf("exit %d code %q reason %q; want exit %d code %q reason %q",
					exit, e["code"], e["reason"], tt.exit, tt.code, tt.reason)
			}
		})
	}

	// login §5: auth reasons come from envkey.Require, which commands that call the environment use.
	saved := config.Identity{Kind: config.IdentitySaved, Name: "stage", Address: "https://stage.xme.example.test"}
	for _, tc := range []struct {
		reason string
		env    config.Environment
	}{
		{envkey.ReasonMissing, config.Environment{Identity: saved, KeyState: config.KeyNone}},
		{envkey.ReasonInvalid, config.Environment{Identity: saved, KeyState: config.KeyInvalid}},
	} {
		pinned[tc.reason] = true
		t.Run(tc.reason, func(t *testing.T) {
			err := envkey.Require(tc.env)
			var buf bytes.Buffer
			output.Error(&buf, output.FormatJSON, clierr.Kind(err), clierr.Reason(err), err)
			var body struct {
				Error map[string]string `json:"error"`
			}
			if jerr := json.Unmarshal(buf.Bytes(), &body); jerr != nil {
				t.Fatal(jerr)
			}
			if clierr.ExitCode(err) != 3 || body.Error["code"] != "auth" || body.Error["reason"] != tc.reason {
				t.Fatalf("exit %d, envelope %v; want exit 3, code auth, reason %q", clierr.ExitCode(err), body.Error, tc.reason)
			}
		})
	}

	// envkey.ReasonRejected: the environment answers 401 to a command calling it (xme info).
	pinned[envkey.ReasonRejected] = true
	t.Run(envkey.ReasonRejected, func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer srv.Close()
		exit, e := errRun(t, "", t.TempDir(), adhoc(srv.URL, "k1"), "info")
		if exit != 3 || e["code"] != "auth" || e["reason"] != envkey.ReasonRejected {
			t.Fatalf("exit %d code %q reason %q; want exit 3 code auth reason %q", exit, e["code"], e["reason"], envkey.ReasonRejected)
		}
	})

	// Every reason constant in the code must have a pin row; removed reasons must be gone.
	declared := declaredReasons(t, "../config/errors.go", "envkey/envkey.go", "../prompt/prompt.go")
	for _, r := range declared {
		if !pinned[r] {
			t.Errorf("reason %q is declared in code but has no pin row", r)
		}
	}
	for _, removed := range []string{"env.api_key_unused", "profile.credentials_not_discarded"} {
		for _, r := range declared {
			if r == removed {
				t.Errorf("removed reason %q is still declared", removed)
			}
		}
		if pinned[removed] {
			t.Errorf("removed reason %q must not be pinned", removed)
		}
	}
	for r := range pinned {
		found := false
		for _, d := range declared {
			found = found || d == r
		}
		if !found {
			t.Errorf("pinned reason %q is not declared by any Reason constant", r)
		}
	}
}

// declaredReasons returns the string values of every `Reason*` constant in the given files.
func declaredReasons(t *testing.T, files ...string) []string {
	t.Helper()
	var out []string
	for _, f := range files {
		file, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, s := range gd.Specs {
				vs := s.(*ast.ValueSpec)
				for i, n := range vs.Names {
					if !strings.HasPrefix(n.Name, "Reason") || i >= len(vs.Values) {
						continue
					}
					if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						v, _ := strconv.Unquote(lit.Value)
						out = append(out, v)
					}
				}
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("no Reason constants found")
	}
	return out
}
