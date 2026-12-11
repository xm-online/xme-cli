package profile

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

type listOptions struct {
	Format output.Format
}

type listResultJSON struct {
	Profiles []profileJSON    `json:"profiles"`
	Warnings []output.Warning `json:"warnings"`
}

func formatOf(cmd *cobra.Command) output.Format {
	out, _ := cmd.Flags().GetString("output")
	return output.Format(out)
}

func newListCmd(deps Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List saved environment profiles",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runList(deps, listOptions{Format: formatOf(cmd)})
		},
	}
}

func runList(deps Deps, opts listOptions) error {
	res, err := deps.Store().List()
	if err != nil {
		return err
	}
	rows := make([]profileJSON, 0, len(res.Profiles))
	for _, p := range res.Profiles {
		rows = append(rows, profileJSON{Name: p.Name, BaseURL: p.BaseURL, Current: config.SameName(res.Current, p.Name), Key: newKeyJSON(p)})
	}
	warnings := keyUnusedWarnings(deps)
	if opts.Format == output.FormatJSON {
		return output.JSON(deps.Streams.Out, listResultJSON{Profiles: rows, Warnings: output.NonNil(warnings)})
	}
	tw := tabwriter.NewWriter(deps.Streams.Out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "CURRENT\tNAME\tBASE URL\tKEY")
	for _, r := range rows {
		mark := ""
		if r.Current {
			mark = "*"
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", mark, r.Name, r.BaseURL, keyCell(r.Key))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	output.Warnings(deps.Streams.ErrOut, opts.Format, warnings)
	return nil
}
