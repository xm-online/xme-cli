// Package cli builds the xme command tree. Each command group lives in a sub-package exposing
// NewCmd(deps) and is added in NewRootCmd; dependencies are injected, never global.
package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/output"
)

// BuildInfo is injected into the binary at build time.
type BuildInfo struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

// Deps are the dependencies shared by all commands.
type Deps struct {
	Streams output.Streams
	Build   BuildInfo
}

// GlobalOptions hold the values of the persistent root flags.
type GlobalOptions struct {
	Profile     string
	Output      string
	Interactive bool
	NoColor     bool
}

// Format returns the parsed --output value, defaulting to table if it is invalid.
func (g *GlobalOptions) Format() output.Format {
	f, err := output.ParseFormat(g.Output)
	if err != nil {
		return output.FormatTable
	}
	return f
}

// NewRootCmd builds the root command and wires every command group.
func NewRootCmd(deps Deps, g *GlobalOptions) *cobra.Command {
	root := &cobra.Command{
		Use:           "xme",
		Short:         "Command-line interface for XME platform APIs",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			if _, err := output.ParseFormat(g.Output); err != nil {
				return clierr.Usage("%w", err)
			}
			return nil
		},
	}
	root.SetIn(deps.Streams.In)
	root.SetOut(deps.Streams.Out)
	root.SetErr(deps.Streams.ErrOut)
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return clierr.Usage("%w", err)
	})

	pf := root.PersistentFlags()
	pf.StringVar(&g.Profile, "profile", "", "configuration profile to use (env XME_PROFILE)")
	pf.StringVarP(&g.Output, "output", "o", string(output.FormatTable), "output format: table|json")
	pf.BoolVar(&g.Interactive, "interactive", false, "prompt for missing input instead of failing")
	pf.BoolVar(&g.NoColor, "no-color", false, "disable colored output")

	root.AddCommand(newVersionCmd(deps, g))
	return root
}

// Execute runs the command tree with args. Errors are rendered to stderr (as JSON when
// --output json) and returned so the caller can map them to an exit code.
func Execute(ctx context.Context, args []string, deps Deps) error {
	g := &GlobalOptions{}
	root := NewRootCmd(deps, g)
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	if err != nil {
		output.Error(deps.Streams.ErrOut, g.Format(), clierr.Kind(err), clierr.Reason(err), err)
	}
	return err
}
