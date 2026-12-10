// Command xme is the XME command-line interface.
package main

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

// Injected at build time via -ldflags "-X main.version=... -X main.commit=... -X main.date=...".
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	streams := output.StdStreams()
	err := cli.Execute(ctx, os.Args[1:], cli.Deps{
		Streams:   streams,
		Build:     cli.BuildInfo{Version: version, Commit: commit, Date: date},
		Getenv:    os.Getenv,
		ConfigDir: configDir(),
		Prompter:  prompt.NewHuh(streams),
	})
	return clierr.ExitCode(err)
}

// configDir is <user config dir>/xme; empty when the user config dir is unknown.
func configDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "xme")
}
