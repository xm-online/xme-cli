package cli_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/output"
)

// TestMain registers the in-process `xme` binary for testscript scripts.
func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"xme": func() {
			err := cli.Execute(context.Background(), os.Args[1:], cli.Deps{
				Streams:   output.StdStreams(),
				Build:     cli.BuildInfo{Version: "test", Commit: "testcommit", Date: "testdate"},
				Getenv:    os.Getenv,
				ConfigDir: filepath.Join(os.Getenv("HOME"), ".config", "xme"),
			})
			os.Exit(clierr.ExitCode(err))
		},
	})
}

// TestScripts runs the end-to-end CLI scripts in testdata/script.
func TestScripts(t *testing.T) {
	testscript.Run(t, testscript.Params{Dir: "testdata/script"})
}
