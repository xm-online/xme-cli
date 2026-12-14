package update_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/cli/update"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/selfupdate/releasetest"
)

const platform = "linux/arm64"

type env struct {
	srv *releasetest.Server
	exe string
}

// setup serves releases 0.0.5 and 0.0.6 (latest) and creates a fake installed xme.
func setup(t *testing.T, rels ...releasetest.Release) env {
	t.Helper()
	if len(rels) == 0 {
		rels = []releasetest.Release{releasetest.New("0.0.5"), releasetest.New("0.0.6")}
	}
	srv := releasetest.NewServer("/tag/v"+rels[len(rels)-1].Version, rels...)
	t.Cleanup(srv.Close)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "xme")
	if err := os.WriteFile(exe, []byte("installed"), 0o755); err != nil {
		t.Fatal(err)
	}
	return env{srv: srv, exe: exe}
}

type result struct {
	out, errOut string
	err         error
}

func (e env) run(t *testing.T, current string, format output.Format, args ...string) result {
	t.Helper()
	return e.runOn(t, current, platform, format, args...)
}

func (e env) runOn(t *testing.T, current, plat string, format output.Format, args ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := update.NewCmd(update.Deps{
		Streams:    output.Streams{Out: &out, ErrOut: &errOut},
		Version:    current,
		HTTPClient: e.srv.Client(),
		BaseURL:    e.srv.URL,
		Executable: func() (string, error) { return e.exe, nil },
		Platform:   plat,
		Format:     func() output.Format { return format },
	})
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	err := cmd.Execute()
	return result{out: out.String(), errOut: errOut.String(), err: err}
}

func (e env) installed(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(e.exe)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (e env) downloaded() bool {
	for _, p := range e.srv.Requests() {
		if strings.Contains(p, "/download/") {
			return true
		}
	}
	return false
}

func wantExit(t *testing.T, r result, code int, reason string) {
	t.Helper()
	if got := clierr.ExitCode(r.err); got != code {
		t.Fatalf("exit %d (err %v), want %d", got, r.err, code)
	}
	if reason != "" && clierr.Reason(r.err) != reason {
		t.Fatalf("reason %q, want %q (err %v)", clierr.Reason(r.err), reason, r.err)
	}
}

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, s)
	}
	return m
}

func TestRun_UpdatesToLatest(t *testing.T) {
	e := setup(t)
	r := e.run(t, "0.0.5", output.FormatTable)
	wantExit(t, r, 0, "")
	if got, want := e.installed(t), releasetest.Binary("0.0.6", "linux", "arm64"); got != want {
		t.Fatalf("installed %q, want %q", got, want)
	}
	if want := "updated xme 0.0.5 → 0.0.6 (" + e.exe + ")\n"; r.out != want {
		t.Fatalf("stdout %q, want %q", r.out, want)
	}
}

func TestRun_UpdatesJSON(t *testing.T) {
	e := setup(t)
	r := e.run(t, "0.0.5", output.FormatJSON)
	wantExit(t, r, 0, "")
	m := decode(t, r.out)
	if m["previous"] != "0.0.5" || m["current"] != "0.0.6" || m["path"] != e.exe || m["updated"] != true {
		t.Fatalf("json = %v", m)
	}
	if ws, ok := m["warnings"].([]any); !ok || len(ws) != 0 {
		t.Fatalf("warnings = %v, want []", m["warnings"])
	}
}

func TestRun_UpToDate(t *testing.T) {
	e := setup(t)
	r := e.run(t, "0.0.6", output.FormatTable)
	wantExit(t, r, 0, "")
	if r.out != "xme 0.0.6 is up to date\n" {
		t.Fatalf("stdout %q", r.out)
	}
	if e.installed(t) != "installed" || e.downloaded() {
		t.Fatal("binary changed or archive downloaded")
	}
	j := e.run(t, "0.0.6", output.FormatJSON)
	if m := decode(t, j.out); m["updated"] != false || m["current"] != "0.0.6" {
		t.Fatalf("json = %v", m)
	}
}

func TestRun_Downgrade(t *testing.T) {
	e := setup(t)
	r := e.run(t, "0.0.6", output.FormatTable, "--version", "0.0.5")
	wantExit(t, r, 0, "")
	if got, want := e.installed(t), releasetest.Binary("0.0.5", "linux", "arm64"); got != want {
		t.Fatalf("installed %q", got)
	}
	if !strings.Contains(r.errOut, "downgrading from 0.0.6 to 0.0.5") {
		t.Fatalf("stderr %q", r.errOut)
	}
	j := setup(t).run(t, "0.0.6", output.FormatJSON, "--version", "0.0.5")
	ws, _ := decode(t, j.out)["warnings"].([]any)
	if len(ws) != 1 || ws[0].(map[string]any)["code"] != "update.downgrade" {
		t.Fatalf("warnings = %v", ws)
	}
}

func TestRun_VersionNormalized(t *testing.T) {
	e := setup(t)
	r := e.run(t, "0.0.5", output.FormatTable, "--version", "v0.0.6")
	wantExit(t, r, 0, "")
	if got, want := e.installed(t), releasetest.Binary("0.0.6", "linux", "arm64"); got != want {
		t.Fatalf("installed %q", got)
	}
}

func TestRun_BadVersion(t *testing.T) {
	e := setup(t)
	r := e.run(t, "0.0.5", output.FormatTable, "--version", "banana")
	wantExit(t, r, 2, "")
	if n := len(e.srv.Requests()); n != 0 {
		t.Fatalf("%d requests, want none", n)
	}
}

func TestRun_CheckWithVersion(t *testing.T) {
	e := setup(t)
	wantExit(t, e.run(t, "0.0.5", output.FormatTable, "--check", "--version", "0.0.6"), 2, "")
}

func TestRun_Check(t *testing.T) {
	e := setup(t)
	r := e.run(t, "0.0.5", output.FormatTable, "--check")
	wantExit(t, r, 0, "")
	if r.out != "current 0.0.5, latest 0.0.6 (update available)\n" {
		t.Fatalf("stdout %q", r.out)
	}
	r = e.run(t, "0.0.6", output.FormatTable, "--check")
	if r.out != "xme 0.0.6 is up to date\n" {
		t.Fatalf("stdout %q", r.out)
	}
	m := decode(t, e.run(t, "0.0.5", output.FormatJSON, "--check").out)
	if m["current"] != "0.0.5" || m["latest"] != "0.0.6" || m["update_available"] != true {
		t.Fatalf("json = %v", m)
	}
	if e.installed(t) != "installed" || e.downloaded() {
		t.Fatal("--check changed the binary or downloaded an archive")
	}
}

func TestRun_CheckDevBuild(t *testing.T) {
	e := setup(t)
	r := e.run(t, "0.0.0-dev+abc", output.FormatJSON, "--check")
	wantExit(t, r, 0, "")
	m := decode(t, r.out)
	if m["current"] != "0.0.0-dev+abc" || m["latest"] != "0.0.6" || m["update_available"] != false {
		t.Fatalf("json = %v", m)
	}
	tr := e.run(t, "0.0.0-dev+abc", output.FormatTable, "--check")
	if tr.out != "current 0.0.0-dev+abc (development build), latest 0.0.6\n" {
		t.Fatalf("stdout %q", tr.out)
	}
}

func TestRun_DevBuildRefused(t *testing.T) {
	e := setup(t)
	wantExit(t, e.run(t, "0.0.0-dev+abc", output.FormatTable), 5, "update.dev_build")
	if e.installed(t) != "installed" {
		t.Fatal("binary changed")
	}
}

func TestRun_UnsupportedPlatform(t *testing.T) {
	e := setup(t)
	wantExit(t, e.runOn(t, "0.0.5", "windows/amd64", output.FormatTable), 5, "update.unsupported_platform")
}

func TestRun_VersionNotFound(t *testing.T) {
	e := setup(t)
	wantExit(t, e.run(t, "0.0.5", output.FormatTable, "--version", "9.9.9"), 4, "update.version_not_found")
}

func TestRun_ChecksumMismatch(t *testing.T) {
	rel := releasetest.New("0.0.6")
	name := releasetest.ArchiveName("0.0.6", "linux", "arm64")
	rel.EditChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+name) {
			return strings.Repeat("0", 64) + "  " + name
		}
		return l
	})
	e := setup(t, rel)
	wantExit(t, e.run(t, "0.0.5", output.FormatTable), 5, "update.checksum_mismatch")
	if e.installed(t) != "installed" {
		t.Fatal("binary changed")
	}
}

func TestRun_NoPermission(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write any directory")
	}
	e := setup(t)
	dir := filepath.Dir(e.exe)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	r := e.run(t, "0.0.5", output.FormatTable)
	wantExit(t, r, 5, "update.no_permission")
	if msg := r.err.Error(); !strings.Contains(msg, e.exe) || !strings.Contains(msg, "run: sudo xme update") {
		t.Fatalf("message %q", msg)
	}
}
