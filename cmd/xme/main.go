// Command xme is the XME command-line interface.
package main

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

// Injected at build time via -ldflags "-X main.version=... -X main.commit=... -X main.date=...".
var (
	version = "0.0.0-dev"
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
		Now:       time.Now,
	})
	return clierr.ExitCode(err)
}

// configDir is ~/.xme-cli on every OS (env-profiles ADR-0003). It is empty when the home dir is
// unknown; config.Load and config.Save then refuse instead of using the working directory.
func configDir() string {
	d, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, ".xme-cli")
}
