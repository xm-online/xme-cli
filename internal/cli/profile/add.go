package profile

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

// Warning codes carried in the result's warnings array.
const (
	warnInsecureAddress = "profile.insecure_address"
	warnFileUpgraded    = "profile.file_upgraded"
)

// fileUpgradedWarning is emitted by every command that rewrote an older-format file (AC-05b).
var fileUpgradedWarning = output.Warning{
	Code:    warnFileUpgraded,
	Message: "the profile file was saved in the current format",
}

type addOptions struct {
	Name        string
	BaseURL     string
	Interactive bool
	Format      output.Format
}

// profileJSON is the profile shape shared by profile command results.
type profileJSON struct {
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Current bool   `json:"current"`
}

type addResultJSON struct {
	Profile  profileJSON      `json:"profile"`
	Warnings []output.Warning `json:"warnings"`
}

func newAddCmd(deps Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "add <name> <base-url>",
		Short: "Add a named environment profile",
		Args:  cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := addOptions{}
			if len(args) > 0 {
				opts.Name = args[0]
			}
			if len(args) > 1 {
				opts.BaseURL = args[1]
			}
			opts.Interactive, _ = cmd.Flags().GetBool("interactive")
			out, _ := cmd.Flags().GetString("output")
			opts.Format = output.Format(out)
			return runAdd(deps, opts)
		},
	}
}

// fillInteractive prompts for each empty field, validating like the flags path.
func fillInteractive(p prompt.Prompter, opts *addOptions) error {
	if opts.Name == "" {
		v, err := p.Text("Profile name", config.ValidateName)
		if err != nil {
			return fmt.Errorf("ask profile name: %w", err)
		}
		opts.Name = v
	}
	if opts.BaseURL == "" {
		v, err := p.Text("Gateway base URL", func(s string) error {
			_, _, err := config.NormalizeAddress(s)
			return err
		})
		if err != nil {
			return fmt.Errorf("ask base URL: %w", err)
		}
		opts.BaseURL = v
	}
	return nil
}

func runAdd(deps Deps, opts addOptions) error {
	if opts.Interactive && deps.Prompter != nil {
		if err := fillInteractive(deps.Prompter, &opts); err != nil {
			return err
		}
	}
	var missing []string
	if opts.Name == "" {
		missing = append(missing, "name")
	}
	if opts.BaseURL == "" {
		missing = append(missing, "base-url")
	}
	if len(missing) > 0 {
		return &config.Error{
			Kind:   config.KindUsage,
			Reason: config.ReasonInputMissing,
			Msg: "missing required argument(s): " + strings.Join(missing, ", ") +
				"; usage: xme profile add <name> <base-url> (or use --interactive)",
		}
	}
	res, err := deps.Store().Add(opts.Name, opts.BaseURL)
	if err != nil {
		return err
	}
	var warnings []output.Warning
	if res.Insecure {
		warnings = append(warnings, output.Warning{
			Code:    warnInsecureAddress,
			Message: res.Profile.BaseURL + " is not encrypted; credentials sent to it travel in plain text",
		})
	}
	if res.Upgraded {
		warnings = append(warnings, fileUpgradedWarning)
	}
	if opts.Format == output.FormatJSON {
		return output.JSON(deps.Streams.Out, addResultJSON{
			Profile:  profileJSON{Name: res.Profile.Name, BaseURL: res.Profile.BaseURL, Current: res.BecameCurrent},
			Warnings: output.NonNil(warnings),
		})
	}
	suffix := ""
	if res.BecameCurrent {
		suffix = ", now current"
	}
	_, _ = fmt.Fprintf(deps.Streams.Out, "Added profile %q (%s)%s\n", res.Profile.Name, res.Profile.BaseURL, suffix)
	output.Warnings(deps.Streams.ErrOut, opts.Format, warnings)
	return nil
}
