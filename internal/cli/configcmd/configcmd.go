// Package configcmd implements `xme config`: commands on the tenant config of the target
// environment. `xme config refresh` reloads it via POST /config/api/profile/refresh.
package configcmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/api"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/cli/envkey"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

// refreshTimeout bounds the synchronous refresh call.
const refreshTimeout = 60 * time.Second

// Deps are the dependencies of the config commands.
type Deps struct {
	Streams output.Streams
	// Target resolves the environment (cli.ResolveTarget).
	Target func(*cobra.Command) (config.Environment, error)
	// HTTPClient calls the environment; nil means http.DefaultClient (the call is bounded by Timeout).
	HTTPClient *http.Client
	// Timeout bounds the refresh call; 0 means 60 s.
	Timeout time.Duration
}

type options struct {
	Format output.Format
}

type refreshJSON struct {
	Status   string           `json:"status"`
	Warnings []output.Warning `json:"warnings"`
}

// NewCmd builds `xme config` with its subcommands.
func NewCmd(deps Deps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage the environment's tenant config",
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "refresh",
		Short: "Reload the tenant config",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := deps.Target(cmd)
			if err != nil {
				return err
			}
			if err := envkey.Require(env); err != nil {
				return err
			}
			f, _ := cmd.Flags().GetString("output")
			return runRefresh(cmd.Context(), deps, env, options{Format: output.Format(f)})
		},
	})
	return cmd
}

func runRefresh(ctx context.Context, deps Deps, env config.Environment, opts options) error {
	hc := deps.HTTPClient
	if hc == nil {
		hc = http.DefaultClient
	}
	timeout := deps.Timeout
	if timeout == 0 {
		timeout = refreshTimeout
	}
	if opts.Format != output.FormatJSON {
		_, _ = fmt.Fprintln(deps.Streams.ErrOut, "In Progress...")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	code, err := api.ConfigRefresh(ctx, hc, env.Identity.Address, env.APIKey)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("refresh timed out after %s: %w", formatTimeout(timeout), err)
		}
		return mapError(code, err)
	}
	if opts.Format == output.FormatJSON {
		return output.JSON(deps.Streams.Out, refreshJSON{Status: "done", Warnings: output.NonNil(nil)})
	}
	_, err = fmt.Fprintln(deps.Streams.Out, "DONE")
	return err
}

// formatTimeout prints whole seconds as "60s" (not Go's "1m0s"), anything else as Duration.String.
func formatTimeout(d time.Duration) string {
	if d%time.Second == 0 {
		return fmt.Sprintf("%ds", d/time.Second)
	}
	return d.String()
}

// mapError types a failed call by its HTTP code: 401/403 → Auth (key rejected), 404 → NotFound,
// anything else (other codes, transport) → untyped.
func mapError(code int, err error) error {
	switch code {
	case http.StatusUnauthorized, http.StatusForbidden:
		return clierr.WithReason(clierr.Auth("%w", err), envkey.ReasonRejected)
	case http.StatusNotFound:
		return clierr.NotFound("%w", err)
	}
	return err
}
