package profile

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

const warnCurrentOverridden = "profile.current_overridden"

type useOptions struct {
	Name        string
	Interactive bool
	Format      output.Format
}

type useResultJSON struct {
	Profile      profileJSON      `json:"profile"`
	OverriddenBy *config.Source   `json:"overridden_by"`
	Warnings     []output.Warning `json:"warnings"`
}

func newUseCmd(deps Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "use <name>",
		Short: "Make a saved profile the current one",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := useOptions{Format: formatOf(cmd)}
			if len(args) > 0 {
				opts.Name = args[0]
			}
			opts.Interactive, _ = cmd.Flags().GetBool("interactive")
			return runUse(deps, opts)
		},
	}
}

// overrideMessage names the active higher-priority source and its value.
func overrideMessage(src config.Source, s config.Sources) string {
	switch src {
	case config.SourceProfileFlag:
		return fmt.Sprintf("--profile %s overrides the current profile for this command", s.ProfileFlag)
	case config.SourceAddressFlag:
		return fmt.Sprintf("--base-url %s overrides the current profile for this command", config.RedactAddress(s.BaseURLFlag))
	case config.SourceAddressEnv:
		return fmt.Sprintf("XME_BASE_URL=%s overrides the current profile for commands in this shell", config.RedactAddress(s.BaseURLEnv))
	case config.SourceProfileEnv:
		return fmt.Sprintf("XME_PROFILE=%s overrides the current profile for commands in this shell", s.ProfileEnv)
	}
	return src.Label() + " overrides the current profile"
}

func runUse(deps Deps, opts useOptions) error {
	if opts.Name == "" && opts.Interactive && deps.Prompter != nil {
		l, err := deps.Store().List()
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
			Msg:    "missing required argument: name; usage: xme profile use <name> (or use --interactive)",
		}
	}
	res, err := deps.Store().SetCurrent(opts.Name)
	if err != nil {
		return err
	}
	p := res.Profile
	var (
		warnings []output.Warning
		by       *config.Source
	)
	if res.Upgraded {
		warnings = append(warnings, fileUpgradedWarning)
	}
	warnings = append(warnings, keyUnusedWarnings(deps)...)
	if deps.Sources != nil {
		srcs := deps.Sources()
		if src, ok := srcs.HighestActive(); ok {
			by = &src
			warnings = append(warnings, output.Warning{Code: warnCurrentOverridden, Message: overrideMessage(src, srcs)})
		}
	}
	if opts.Format == output.FormatJSON {
		return output.JSON(deps.Streams.Out, useResultJSON{
			Profile:      profileJSON{Name: p.Name, BaseURL: p.BaseURL, Current: true, Key: newKeyJSON(p)},
			OverriddenBy: by,
			Warnings:     output.NonNil(warnings),
		})
	}
	_, _ = fmt.Fprintf(deps.Streams.Out, "Current profile is now %q\n", p.Name)
	output.Warnings(deps.Streams.ErrOut, opts.Format, warnings)
	return nil
}
