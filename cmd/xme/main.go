// Command xme is the XME command-line interface.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/output"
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

	err := cli.Execute(ctx, os.Args[1:], cli.Deps{
		Streams: output.StdStreams(),
		Build:   cli.BuildInfo{Version: version, Commit: commit, Date: date},
	})
	return clierr.ExitCode(err)
}
