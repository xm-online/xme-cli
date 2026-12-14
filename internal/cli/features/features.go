// Package features implements `xme features`: the features of the target environment, from
// GET /config/api/features, called with that environment's API key.
package features

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/api"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/cli/envkey"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

const requestTimeout = 10 * time.Second

// Deps are the dependencies of the features command.
type Deps struct {
	Streams output.Streams
	// Target resolves the environment (cli.ResolveTarget).
	Target func(*cobra.Command) (config.Environment, error)
	// HTTPClient calls the environment; nil means a client with a 10 s timeout.
	HTTPClient *http.Client
}

type options struct {
	Format output.Format
}

type featureJSON struct {
	Key         string  `json:"key"`
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	CreateDate  *string `json:"create_date"`
	Description string  `json:"description"`
}

type resultJSON struct {
	Features []featureJSON    `json:"features"`
	Warnings []output.Warning `json:"warnings"`
}

// NewCmd builds `xme features`.
func NewCmd(deps Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "features",
		Short: "List the features of the environment",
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
			return runFeatures(cmd.Context(), deps, env, options{Format: output.Format(f)})
		},
	}
}

func runFeatures(ctx context.Context, deps Deps, env config.Environment, opts options) error {
	hc := deps.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: requestTimeout}
	}
	list, code, err := api.ConfigFeatures(ctx, hc, env.Identity.Address, env.APIKey)
	if err != nil {
		return mapError(code, err)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Key < list[j].Key })

	if opts.Format == output.FormatJSON {
		rows := make([]featureJSON, len(list))
		for i, f := range list {
			rows[i] = featureJSON{Key: f.Key, Name: f.Name, Version: f.Version, Description: f.Description}
			if f.CreateDate != nil {
				d := f.CreateDate.Format(time.RFC3339)
				rows[i].CreateDate = &d
			}
		}
		return output.JSON(deps.Streams.Out, resultJSON{Features: rows, Warnings: output.NonNil(nil)})
	}
	tw := tabwriter.NewWriter(deps.Streams.Out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "KEY\tNAME\tVERSION\tCREATE_DATE\tDESCRIPTION")
	for _, f := range list {
		created := ""
		if f.CreateDate != nil {
			created = f.CreateDate.Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", f.Key, f.Name, f.Version, created, f.Description)
	}
	return tw.Flush()
}

// mapError types a failed call by its HTTP code: 401/403 → Auth (key rejected), 404 → NotFound,
// anything else (other codes, transport, decode) → untyped.
func mapError(code int, err error) error {
	switch code {
	case http.StatusUnauthorized, http.StatusForbidden:
		return clierr.WithReason(clierr.Auth("%w", err), envkey.ReasonRejected)
	case http.StatusNotFound:
		return clierr.NotFound("%w", err)
	}
	return err
}
