package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/output"
)

// versionOptions is the options struct of `xme version`; it has no input of its own.
type versionOptions struct {
	Format output.Format
}

func newVersionCmd(deps Deps, g *GlobalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the xme version, commit and build date",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return runVersion(deps, versionOptions{Format: g.Format()})
		},
	}
}

func runVersion(deps Deps, opts versionOptions) error {
	if opts.Format == output.FormatJSON {
		return output.JSON(deps.Streams.Out, deps.Build)
	}
	_, err := fmt.Fprintf(deps.Streams.Out, "xme %s\ncommit: %s\nbuilt:  %s\n",
		deps.Build.Version, deps.Build.Commit, deps.Build.Date)
	return err
}
