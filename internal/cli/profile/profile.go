// Package profile holds the `xme profile` command group.
package profile

import (
	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

// Deps are what profile commands need, supplied by the root command.
type Deps struct {
	Streams  output.Streams
	Store    func() *config.ProfileStore
	Prompter prompt.Prompter
	// Resolve returns the environment through the shared resolver, without the Target diagnostic.
	Resolve func(*cobra.Command) (config.Environment, error)
	// Sources returns the raw environment selectors from global flags and variables.
	Sources func() config.Sources
}

// NewCmd builds the profile command group; subcommands are added by later tasks.
func NewCmd(deps Deps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage saved environment profiles",
	}
	cmd.AddCommand(newAddCmd(deps), newListCmd(deps), newShowCmd(deps), newUseCmd(deps), newRemoveCmd(deps), newResolveCmd(deps))
	return cmd
}
