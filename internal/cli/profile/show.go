package profile

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

type showOptions struct {
	Name        string
	Interactive bool
	Format      output.Format
}

type showResultJSON struct {
	Profile  profileJSON      `json:"profile"`
	Warnings []output.Warning `json:"warnings"`
}

func newShowCmd(deps Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: "Show one saved environment profile",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := showOptions{Format: formatOf(cmd)}
			if len(args) > 0 {
				opts.Name = args[0]
			}
			opts.Interactive, _ = cmd.Flags().GetBool("interactive")
			return runShow(deps, opts)
		},
	}
}

func runShow(deps Deps, opts showOptions) error {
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
	if opts.Name == "" {
		return &config.Error{
			Kind:   config.KindUsage,
			Reason: config.ReasonInputMissing,
			Msg:    "missing required argument: name; usage: xme profile show <name> (or use --interactive)",
		}
	}
	res, err := store.Get(opts.Name)
	if err != nil {
		return err
	}
	pj := profileJSON{Name: res.Profile.Name, BaseURL: res.Profile.BaseURL, Current: res.Current, Key: newKeyJSON(res.Profile)}
	warnings := keyUnusedWarnings(deps)
	if opts.Format == output.FormatJSON {
		return output.JSON(deps.Streams.Out, showResultJSON{Profile: pj, Warnings: output.NonNil(warnings)})
	}
	cur := "no"
	if pj.Current {
		cur = "yes"
	}
	tw := tabwriter.NewWriter(deps.Streams.Out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintf(tw, "NAME\t%s\nBASE URL\t%s\nCURRENT\t%s\nKEY\t%s\n", pj.Name, pj.BaseURL, cur, keyCell(pj.Key))
	if err := tw.Flush(); err != nil {
		return err
	}
	output.Warnings(deps.Streams.ErrOut, opts.Format, warnings)
	return nil
}
