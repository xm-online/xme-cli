package cli_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rogpeppe/go-internal/testscript"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
	"github.com/xme-digital/xme-cli/internal/selfupdate/releasetest"
)

// TestMain registers the in-process `xme` binary for testscript scripts.
func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"xme": func() {
			streams := output.StdStreams()
			err := cli.Execute(context.Background(), os.Args[1:], cli.Deps{
				Streams:   streams,
				Prompter:  prompt.NewHuh(streams),
				Now:       func() time.Time { return time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC) },
				Build:     cli.BuildInfo{Version: "test", Commit: "testcommit", Date: "testdate"},
				Getenv:    os.Getenv,
				ConfigDir: filepath.Join(os.Getenv("HOME"), ".xme-cli"),
				// Fake releases page for `xme update`; the build version "test" is a dev build.
				ReleaseBaseURL: os.Getenv("FAKE_RELEASES_URL"),
			})
			os.Exit(clierr.ExitCode(err))
		},
	})
}

// TestScripts runs the end-to-end CLI scripts in testdata/script.
func TestScripts(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir:   "testdata/script",
		Setup: setupFakeXME,
		Cmds: map[string]func(ts *testscript.TestScript, neg bool, args []string){
			"keyleak":  cmdKeyLeak,
			"dirfiles": cmdDirFiles,
			"agefile":  cmdAgeFile,
			"dirmode":  cmdDirMode,
		},
	})
}

// cmdDirFiles implements `dirfiles <dir> <name>...`: it fails unless dir holds exactly the
// named entries, hidden ones included (e.g. a leftover .config-*.tmp from an atomic save).
func cmdDirFiles(ts *testscript.TestScript, neg bool, args []string) {
	if len(args) == 0 {
		ts.Fatalf("usage: dirfiles dir name...")
	}
	entries, err := os.ReadDir(ts.MkAbs(args[0]))
	ts.Check(err)
	got := make([]string, 0, len(entries))
	for _, e := range entries {
		got = append(got, e.Name())
	}
	want := slices.Clone(args[1:])
	slices.Sort(want)
	same := slices.Equal(got, want) // ReadDir returns entries sorted by name
	if same == neg {
		ts.Fatalf("%s holds %v; want exactly %v (negated: %v)", args[0], got, want, neg)
	}
}

// cmdDirMode implements `dirmode <dir> <octal>`: it fails unless the folder's permission
// bits equal the mode. It is a no-op on Windows, where POSIX bits are not meaningful.
func cmdDirMode(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 2 {
		ts.Fatalf("usage: dirmode dir octal")
	}
	if runtime.GOOS == "windows" {
		return
	}
	want, err := strconv.ParseUint(args[1], 8, 32)
	ts.Check(err)
	fi, err := os.Stat(ts.MkAbs(args[0]))
	ts.Check(err)
	if got := fi.Mode().Perm(); got != os.FileMode(want) {
		ts.Fatalf("%s mode = %04o, want %04o", args[0], got, want)
	}
}

// cmdAgeFile implements `agefile <path> <duration>`: it sets the file's modification time
// that far in the past, e.g. to seed a temp file left by a killed save.
func cmdAgeFile(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 2 {
		ts.Fatalf("usage: agefile path duration")
	}
	d, err := time.ParseDuration(args[1])
	ts.Check(err)
	old := time.Now().Add(-d)
	ts.Check(os.Chtimes(ts.MkAbs(args[0]), old, old))
}

// minLeakLen is the shortest key fragment that counts as a leak; the 4-character
// tail shown in list, show and resolve stays below it (login spec AC-08, NFR key leakage).
const minLeakLen = 6

// cmdKeyLeak implements `keyleak <key>...`: it fails when any substring of
// minLeakLen or more characters of a key is in the last stdout or stderr.
// `! keyleak` inverts it and is used only to self-test the scan.
func cmdKeyLeak(ts *testscript.TestScript, neg bool, args []string) {
	if len(args) == 0 {
		ts.Fatalf("usage: keyleak key...")
	}
	var found []string
	for _, name := range []string{"stdout", "stderr"} {
		out := ts.ReadFile(name)
		for _, key := range args {
			if frag := leakedFragment(out, key); frag != "" {
				found = append(found, name+" contains a "+strconv.Itoa(len(frag))+"-character fragment of a key")
			}
		}
	}
	if neg {
		if len(found) == 0 {
			ts.Fatalf("keyleak: expected a leak, found none")
		}
		return
	}
	if len(found) > 0 {
		ts.Fatalf("keyleak: %s", strings.Join(found, "; "))
	}
}

// leakedFragment returns a substring of key, at least minLeakLen long, present
// in out, or "". Checking every window of minLeakLen suffices: any longer
// shared substring contains one.
func leakedFragment(out, key string) string {
	for i := 0; i+minLeakLen <= len(key); i++ {
		if frag := key[i : i+minLeakLen]; strings.Contains(out, frag) {
			return frag
		}
	}
	return ""
}

// fakeGoodKey is the only API key the fake XME server accepts.
const fakeGoodKey = "Gk7pLm2QxR9tVb4Nw8Zc"

// setupFakeXME starts a fake XME server for scripts and exposes its address as $FAKE_URL:
// profile-info, features and profile/refresh answer 200 for fakeGoodKey and 401 otherwise.
func setupFakeXME(env *testscript.Env) error {
	bodies := map[string]string{
		"/uaa/api/profile-info":       `{"activeProfiles":["prod","swagger","no-liquibase"]}`,
		"/config/api/profile-info":    `{"activeProfiles":["prod","swagger"]}`,
		"/config/api/profile/refresh": `{}`,
		"/config/api/features": `[{"feature":{"key":"function_mng","version":"v1","params":{"createDate":1782221263405}},` +
			`"featureSpec":{"featureDefinition":{"metadata":{"name":"Function Management","description":"UI for functions"}}}}]`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := bodies[r.URL.Path]
		switch {
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		case r.Header.Get("X-Api-Key") != fakeGoodKey:
			w.WriteHeader(http.StatusUnauthorized)
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		}
	}))
	env.Defer(srv.Close)
	env.Setenv("FAKE_URL", srv.URL)
	rel := releasetest.NewServer("/tag/v1.2.3", releasetest.New("1.2.3"))
	env.Defer(rel.Close)
	env.Setenv("FAKE_RELEASES_URL", rel.URL)
	env.Setenv("FAKE_GOOD_KEY", fakeGoodKey)
	return nil
}
