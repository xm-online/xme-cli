package profile

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

type resolveOptions struct {
	Format output.Format
}

type environmentJSON struct {
	Kind    string     `json:"kind"`
	Name    *string    `json:"name"`
	Address string     `json:"address"`
	Source  string     `json:"source"`
	Key     envKeyJSON `json:"key"`
}

type envKeyJSON struct {
	Source string  `json:"source"`
	State  string  `json:"state"`
	Tail   *string `json:"tail"`
}

// keyRow renders the KEY row of the table: the source label and the tail, or none.
func keyRow(env config.Environment) string {
	tail := config.Tail(env.APIKey)
	switch {
	case env.KeySource == config.KeySourceNone && env.KeyState == config.KeyInvalid:
		return "none (stored key invalid)"
	case env.KeySource == config.KeySourceNone:
		return "none"
	}
	label := string(env.KeySource)
	if env.KeySource == config.KeySourceEnv {
		label = "XME_API_KEY"
	}
	if tail == "" {
		return label
	}
	return label + " …" + tail
}

type resolveResultJSON struct {
	Environment environmentJSON  `json:"environment"`
	Warnings    []output.Warning `json:"warnings"`
}

func newResolveCmd(deps Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "resolve",
		Short: "Show the environment commands would target, without calling it",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := deps.Resolve(cmd)
			if err != nil {
				return err
			}
			return runResolve(deps, resolveOptions{Format: formatOf(cmd)}, env)
		},
	}
}

func runResolve(deps Deps, opts resolveOptions, env config.Environment) error {
	var warnings []output.Warning
	if warn, ok := output.InsecureAddressWarning(env.Identity.Address); ok {
		warnings = append(warnings, warn)
	}
	if opts.Format == output.FormatJSON {
		var name *string
		kind := "ad_hoc"
		if env.Identity.Kind == config.IdentitySaved {
			n := env.Identity.Name
			name = &n
			kind = "saved"
		}
		return output.JSON(deps.Streams.Out, resolveResultJSON{
			Environment: environmentJSON{Kind: kind, Name: name, Address: env.Identity.Address, Source: string(env.Source),
				Key: envKeyJSON{Source: string(env.KeySource), State: string(env.KeyState), Tail: tailPtr(env.APIKey)}},
			Warnings: output.NonNil(warnings),
		})
	}
	output.Warnings(deps.Streams.ErrOut, opts.Format, warnings)
	name := "ad-hoc"
	if env.Identity.Kind == config.IdentitySaved {
		name = env.Identity.Name
	}
	tw := tabwriter.NewWriter(deps.Streams.Out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintf(tw, "PROFILE\t%s\nADDRESS\t%s\nSOURCE\t%s\nKEY\t%s\n", name, env.Identity.Address, sourceLabel(env.Source), keyRow(env))
	return tw.Flush()
}

func sourceLabel(s config.Source) string {
	if s == config.SourceCurrentProfile {
		return "current profile"
	}
	return s.Label()
}
