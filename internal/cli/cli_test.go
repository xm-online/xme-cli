package cli_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rogpeppe/go-internal/testscript"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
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
			})
			os.Exit(clierr.ExitCode(err))
		},
	})
}

// TestScripts runs the end-to-end CLI scripts in testdata/script.
func TestScripts(t *testing.T) {
	testscript.Run(t, testscript.Params{Dir: "testdata/script"})
}
