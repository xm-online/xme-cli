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
	warnFileUpgraded = "profile.file_upgraded"
	warnKeyUnused    = "profile.key_unused"
	warnKeyNotSaved  = "profile.key_not_saved"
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
	// key is filled only by the interactive key prompt, never by a flag.
	key string
}

// profileJSON is the profile shape shared by profile command results.
type profileJSON struct {
	Name    string  `json:"name"`
	BaseURL string  `json:"base_url"`
	Current bool    `json:"current"`
	Key     keyJSON `json:"key"`
}

// keyJSON is the key view of a profile: its state and, for a stored key, the last 4 characters.
type keyJSON struct {
	State string  `json:"state"`
	Tail  *string `json:"tail"`
}

// newKeyJSON builds the key view of a profile entry; the key itself never leaves this function.
func newKeyJSON(p config.Profile) keyJSON {
	key, state := p.Key()
	return keyJSON{State: string(state), Tail: tailPtr(key)}
}

// tailPtr is the 4-character tail of key, or nil when the key is too short to show one.
func tailPtr(key string) *string {
	t := config.Tail(key)
	if t == "" {
		return nil
	}
	return &t
}

// keyCell renders a key view for a table: `stored …tail`, `stored`, `invalid` or `none`.
func keyCell(k keyJSON) string {
	if k.Tail == nil {
		return k.State
	}
	return k.State + " …" + *k.Tail
}

// keyUnusedWarnings returns profile.key_unused when --api-key was given to a command that ignores it.
func keyUnusedWarnings(deps Deps) []output.Warning {
	if deps.Sources == nil || deps.Sources().APIKeyFlag == "" {
		return nil
	}
	return []output.Warning{{Code: warnKeyUnused, Message: "--api-key is not used by this command"}}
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
func fillInteractive(p prompt.Prompter, store *config.ProfileStore, opts *addOptions) error {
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
	if err := store.CheckAdd(opts.Name, opts.BaseURL); err != nil {
		return err
	}
	key, err := p.Secret("API key (from XME Admin UI)", config.ValidateStoredKey)
	if err != nil {
		return fmt.Errorf("ask API key: %w", err)
	}
	opts.key = strings.TrimSpace(key)
	return nil
}

func runAdd(deps Deps, opts addOptions) error {
	if opts.Interactive && deps.Prompter != nil {
		if err := fillInteractive(deps.Prompter, deps.Store(), &opts); err != nil {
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
	res, err := deps.Store().Add(opts.Name, opts.BaseURL, opts.key)
	if err != nil {
		return err
	}
	var warnings []output.Warning
	if res.Insecure {
		warnings = append(warnings, output.Warning{
			Code:    output.WarnInsecureAddress,
			Message: res.Profile.BaseURL + " is not encrypted; credentials sent to it travel in plain text",
		})
	}
	if res.Upgraded {
		warnings = append(warnings, fileUpgradedWarning)
	}
	if deps.Sources != nil && deps.Sources().APIKeyFlag != "" {
		warnings = append(warnings, output.Warning{
			Code:    warnKeyNotSaved,
			Message: "API keys are saved only by `profile add --interactive`; --api-key was not saved",
		})
	}
	if opts.Format == output.FormatJSON {
		return output.JSON(deps.Streams.Out, addResultJSON{
			Profile:  profileJSON{Name: res.Profile.Name, BaseURL: res.Profile.BaseURL, Current: res.BecameCurrent, Key: newKeyJSON(res.Profile)},
			Warnings: output.NonNil(warnings),
		})
	}
	withKey := ""
	if opts.key != "" {
		withKey = " with a stored key"
	}
	suffix := ""
	if res.BecameCurrent {
		suffix = ", now current"
	}
	_, _ = fmt.Fprintf(deps.Streams.Out, "Added profile %q (%s)%s%s\n", res.Profile.Name, res.Profile.BaseURL, withKey, suffix)
	output.Warnings(deps.Streams.ErrOut, opts.Format, warnings)
	return nil
}
