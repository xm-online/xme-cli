package profile

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

const warnCurrentCleared = "profile.current_cleared"

const currentClearedMessage = `no current profile; name one with --profile or run "xme profile use <name>"`

type removeOptions struct {
	Name        string
	Yes         bool
	DryRun      bool
	Interactive bool
	Format      output.Format
}

type removedJSON struct {
	Name       string `json:"name"`
	BaseURL    string `json:"base_url"`
	WasCurrent bool   `json:"was_current"`
}

type removeResultJSON struct {
	Removed           removedJSON      `json:"removed"`
	DryRun            bool             `json:"dry_run"`
	CredentialsStored *bool            `json:"credentials_stored"`
	Warnings          []output.Warning `json:"warnings"`
}

func newRemoveCmd(deps Deps) *cobra.Command {
	var yes, dryRun bool
	cmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a saved profile and its stored credentials",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := removeOptions{Yes: yes, DryRun: dryRun, Format: formatOf(cmd)}
			if len(args) > 0 {
				opts.Name = args[0]
			}
			opts.Interactive, _ = cmd.Flags().GetBool("interactive")
			return runRemove(deps, opts)
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "remove without asking for confirmation")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would be removed and change nothing")
	return cmd
}

func runRemove(deps Deps, opts removeOptions) error {
	store := deps.Store()
	if opts.Name == "" && opts.Interactive && deps.Prompter != nil {
		l, err := store.List()
		if err != nil {
			return err
		}
		names := make([]string, len(l.Profiles))
		for i, p := range l.Profiles {
			names[i] = p.Name
		}
		if len(names) > 0 {
			v, err := deps.Prompter.Select("Profile", names)
			if err != nil {
				return fmt.Errorf("ask profile: %w", err)
			}
			opts.Name = v
		}
	}
	if strings.TrimSpace(opts.Name) == "" {
		return &config.Error{
			Kind:   config.KindUsage,
			Reason: config.ReasonInputMissing,
			Msg:    "missing required argument: name; usage: xme profile remove <name> (or use --interactive)",
		}
	}
	interactive := opts.Interactive && deps.Prompter != nil
	if !opts.DryRun && !opts.Yes {
		if !interactive {
			return &config.Error{
				Kind:   config.KindUsage,
				Reason: config.ReasonConfirmationRequired,
				Msg:    fmt.Sprintf("removing profile %q needs confirmation; pass --yes to confirm, --dry-run to preview, or --interactive to be asked", opts.Name),
			}
		}
		g, err := store.Get(opts.Name)
		if err != nil {
			return err
		}
		ok, err := deps.Prompter.Confirm(fmt.Sprintf("Remove profile %q (%s)?", g.Profile.Name, g.Profile.BaseURL))
		if err != nil {
			return fmt.Errorf("ask confirmation: %w", err)
		}
		if !ok {
			return nil
		}
	}
	res, err := store.Remove(opts.Name, opts.DryRun)
	if err != nil && res.Profile.Name == "" {
		return err
	}
	if err != nil {
		// Profile removed but credentials were left behind: report the removal, then fail.
		_ = printRemoved(deps, opts, res)
		return err
	}
	return printRemoved(deps, opts, res)
}

func printRemoved(deps Deps, opts removeOptions, res config.RemoveResult) error {
	var warnings []output.Warning
	if res.WasCurrent && !res.DryRun {
		warnings = append(warnings, output.Warning{Code: warnCurrentCleared, Message: currentClearedMessage})
	}
	if res.Upgraded {
		warnings = append(warnings, fileUpgradedWarning)
	}
	if opts.Format == output.FormatJSON {
		out := removeResultJSON{
			Removed:  removedJSON{Name: res.Profile.Name, BaseURL: res.Profile.BaseURL, WasCurrent: res.WasCurrent},
			DryRun:   res.DryRun,
			Warnings: output.NonNil(warnings),
		}
		if res.DryRun {
			out.CredentialsStored = &res.CredentialsStored
		}
		return output.JSON(deps.Streams.Out, out)
	}
	if res.DryRun {
		msg := fmt.Sprintf("Would remove profile %q (%s)", res.Profile.Name, res.Profile.BaseURL)
		if res.CredentialsStored {
			msg += " and its stored credentials"
		}
		_, _ = fmt.Fprintln(deps.Streams.Out, msg)
		return nil
	}
	_, _ = fmt.Fprintf(deps.Streams.Out, "Removed profile %q (%s)\n", res.Profile.Name, res.Profile.BaseURL)
	output.Warnings(deps.Streams.ErrOut, opts.Format, warnings)
	return nil
}
