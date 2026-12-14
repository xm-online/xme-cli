// Package info implements `xme info`: active profiles of the platform services of the target
// environment, called with that environment's API key.
package info

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/api"
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/cli/envkey"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

// ReasonKeyRejected is the machine reason when a service answers 401 or 403.
const ReasonKeyRejected = "auth.key_rejected"

const requestTimeout = 10 * time.Second

// Deps are the dependencies of the info command.
type Deps struct {
	Streams output.Streams
	// Target resolves the environment (cli.ResolveTarget).
	Target func(*cobra.Command) (config.Environment, error)
	// HTTPClient calls the services; nil means a client with a 10 s timeout.
	HTTPClient *http.Client
}

type options struct {
	Format output.Format
}

type service struct {
	label string // table name
	key   string // JSON name
	call  func(context.Context, *http.Client, string, string) (api.ProfileInfo, error)
}

var services = []service{
	{"UAA", "uaa", api.UAAProfileInfo},
	{"CONFIG", "config", api.ConfigProfileInfo},
}

type serviceJSON struct {
	Service        string   `json:"service"`
	ActiveProfiles []string `json:"active_profiles"`
	Version        *string  `json:"version"`
	HTTPCode       *int     `json:"http_code"`
	Error          *string  `json:"error"` // null on success
}

type resultJSON struct {
	Services []serviceJSON    `json:"services"`
	Warnings []output.Warning `json:"warnings"`
}

type result struct {
	info api.ProfileInfo
	err  error
}

// NewCmd builds `xme info`.
func NewCmd(deps Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Show active profiles of the environment's platform services",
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
			return runInfo(cmd.Context(), deps, env, options{Format: output.Format(f)})
		},
	}
}

func runInfo(ctx context.Context, deps Deps, env config.Environment, opts options) error {
	hc := deps.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: requestTimeout}
	}
	results := make([]result, len(services))
	var wg sync.WaitGroup
	for i, s := range services {
		wg.Add(1)
		go func() {
			defer wg.Done()
			info, err := s.call(ctx, hc, env.Identity.Address, env.APIKey)
			results[i] = result{info, err}
		}()
	}
	wg.Wait()

	if err := write(deps.Streams, opts.Format, results); err != nil {
		return err
	}
	return failure(results)
}

func write(st output.Streams, f output.Format, results []result) error {
	if f == output.FormatJSON {
		rows := make([]serviceJSON, len(services))
		for i, s := range services {
			r := results[i]
			row := serviceJSON{Service: s.key, ActiveProfiles: []string{}}
			if r.info.HTTPCode != 0 {
				code := r.info.HTTPCode
				row.HTTPCode = &code
			}
			if r.err != nil {
				msg := r.err.Error()
				row.Error = &msg
			} else if r.info.ActiveProfiles != nil {
				row.ActiveProfiles = r.info.ActiveProfiles
			}
			rows[i] = row
		}
		return output.JSON(st.Out, resultJSON{Services: rows, Warnings: output.NonNil(nil)})
	}
	tw := tabwriter.NewWriter(st.Out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "SERVICE\tACTIVE-PROFILES\tVERSION\tHTTP-CODE")
	for i, s := range services {
		r := results[i]
		profiles, version, code := "", "", "-"
		if r.err == nil {
			quoted := make([]string, len(r.info.ActiveProfiles))
			for j, p := range r.info.ActiveProfiles {
				quoted[j] = strconv.Quote(p)
			}
			profiles, version = strings.Join(quoted, ","), "TODO"
		}
		if r.info.HTTPCode != 0 {
			code = strconv.Itoa(r.info.HTTPCode)
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", s.label, profiles, version, code)
	}
	return tw.Flush()
}

// failure builds the error for failed services: Auth (key rejected) if any answered 401/403,
// untyped otherwise; nil when all succeeded.
func failure(results []result) error {
	var errs joinedErr
	rejected := false
	for i, r := range results {
		if r.err == nil {
			continue
		}
		errs = append(errs, fmt.Errorf("%s: %w", services[i].label, r.err))
		if c := r.info.HTTPCode; c == http.StatusUnauthorized || c == http.StatusForbidden {
			rejected = true
		}
	}
	if len(errs) == 0 {
		return nil
	}
	if rejected {
		return clierr.WithReason(clierr.Auth("service check failed: %w", errs), ReasonKeyRejected)
	}
	return fmt.Errorf("service check failed: %w", errs)
}

// joinedErr is errors.Join on one line: messages separated by "; ".
type joinedErr []error

func (e joinedErr) Error() string {
	msgs := make([]string, len(e))
	for i, err := range e {
		msgs[i] = err.Error()
	}
	return strings.Join(msgs, "; ")
}

func (e joinedErr) Unwrap() []error { return e }
