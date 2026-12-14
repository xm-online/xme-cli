// Package cli builds the xme command tree. Each command group lives in a sub-package exposing
// NewCmd(deps) and is added in NewRootCmd; dependencies are injected, never global.
package cli

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/cli/configcmd"
	"github.com/xme-digital/xme-cli/internal/cli/features"
	"github.com/xme-digital/xme-cli/internal/cli/info"
	"github.com/xme-digital/xme-cli/internal/cli/profile"
	"github.com/xme-digital/xme-cli/internal/cli/update"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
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
	// Getenv reads environment variables (os.Getenv in production).
	Getenv func(string) string
	// ConfigDir is the directory holding the profile file.
	ConfigDir string
	// Prompter asks for input under --interactive.
	Prompter prompt.Prompter
	// Now is the clock for create_date (time.Now in production; nil means time.Now).
	Now func() time.Time
	// HTTPClient calls XME APIs (nil means each command's default client).
	HTTPClient *http.Client
	// ReleaseBaseURL is the xme releases page for `xme update` (empty means GitHub).
	ReleaseBaseURL string
	// Executable returns the running binary path for `xme update` (nil means os.Executable).
	Executable func() (string, error)

	// onLoad sees every profile file a command loads (set by Execute for redaction).
	onLoad func(*config.File)
}

// loadFile loads the profile file and reports it to the load hook.
func (d Deps) loadFile() (*config.File, error) {
	f, err := config.Load(d.ConfigDir)
	if err == nil && d.onLoad != nil {
		d.onLoad(f)
	}
	return f, err
}

// GlobalOptions hold the values of the persistent root flags.
type GlobalOptions struct {
	Profile     string
	BaseURL     string
	APIKey      string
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
	pf.StringVar(&g.Profile, "profile", "", "saved profile to use (env XME_PROFILE)")
	pf.StringVar(&g.BaseURL, "base-url", "", "ad-hoc environment address, needs an API key (env XME_BASE_URL)")
	pf.StringVar(&g.APIKey, "api-key", "", "API key for this run only; overrides a stored key. Prefer XME_API_KEY for profiles without a stored key: the flag is visible in shell history and process lists")
	pf.StringVarP(&g.Output, "output", "o", string(output.FormatTable), "output format: table|json")
	pf.BoolVar(&g.Interactive, "interactive", false, "prompt for missing input instead of failing")
	pf.BoolVar(&g.NoColor, "no-color", false, "disable colored output")

	root.AddCommand(newVersionCmd(deps, g))
	root.AddCommand(features.NewCmd(features.Deps{
		Streams: deps.Streams,
		Target: func(cmd *cobra.Command) (config.Environment, error) {
			return ResolveTarget(cmd, deps, g)
		},
		HTTPClient: deps.HTTPClient,
	}))
	root.AddCommand(configcmd.NewCmd(configcmd.Deps{
		Streams: deps.Streams,
		Target: func(cmd *cobra.Command) (config.Environment, error) {
			return ResolveTarget(cmd, deps, g)
		},
		HTTPClient: deps.HTTPClient,
	}))
	root.AddCommand(info.NewCmd(info.Deps{
		Streams: deps.Streams,
		Target: func(cmd *cobra.Command) (config.Environment, error) {
			return ResolveTarget(cmd, deps, g)
		},
		HTTPClient: deps.HTTPClient,
	}))
	root.AddCommand(update.NewCmd(update.Deps{
		Streams:    deps.Streams,
		Version:    deps.Build.Version,
		HTTPClient: deps.HTTPClient,
		BaseURL:    deps.ReleaseBaseURL,
		Executable: deps.Executable,
		Format:     g.Format,
	}))
	root.AddCommand(profile.NewCmd(profile.Deps{
		Streams: deps.Streams,
		Store: func() *config.ProfileStore {
			return config.NewProfileStore(deps.ConfigDir).OnLoad(deps.onLoad).WithClock(deps.Now)
		},
		Prompter: deps.Prompter,
		Resolve: func(cmd *cobra.Command) (config.Environment, error) {
			return resolveEnv(cmd, deps, g)
		},
		Sources: func() config.Sources { return deps.sources(g) },
	}))
	return root
}

// Execute runs the command tree with args. Errors are rendered to stderr (as JSON when
// --output json) and returned so the caller can map them to an exit code.
func Execute(ctx context.Context, args []string, deps Deps) error {
	g := &GlobalOptions{}
	red := output.NewRedactor()
	red.Add(deps.getenv(envAPIKey))
	// Errors, warnings and diagnostics go through the redactor. deps.Prompter keeps the raw
	// stream it was built with: prompts have no trailing newline, so a line-buffered wrapper
	// would hide them, and huh needs the real terminal file.
	rawErrOut := deps.Streams.ErrOut
	errOut := red.Writer(rawErrOut)
	deps.Streams.ErrOut = errOut
	// JSON results carry warnings that can quote a key: their messages are redacted. Data
	// passes through unchanged (it never holds a full key), so a short key cannot corrupt it.
	deps.Streams.Out = red.Out(deps.Streams.Out)
	deps.onLoad = func(f *config.File) {
		for _, k := range f.RawKeys() {
			red.Add(k)
		}
	}
	if deps.ConfigDir != "" {
		config.Housekeep(deps.ConfigDir)
	}
	root := NewRootCmd(deps, g)
	inner := root.PersistentPreRunE
	root.PersistentPreRunE = func(cmd *cobra.Command, a []string) error {
		red.Add(g.APIKey)
		return inner(cmd, a)
	}
	// Cobra rejects an unknown command before parsing flags, so scan args for the key too.
	red.Add(apiKeyArg(args))
	root.SetArgs(args)
	err := mapError(root.ExecuteContext(ctx))
	red.Add(g.APIKey)
	_ = errOut.Flush()
	if err != nil {
		// Redacted exactly once, then written to the raw stream: a second pass over the
		// rendered text would rescan the mark and corrupt the JSON envelope.
		shown := errors.New(red.Redact(err.Error()))
		output.Error(rawErrOut, g.Format(), clierr.Kind(err), clierr.Reason(err), shown)
	}
	return err
}

// apiKeyArg returns the value of --api-key in args (`--api-key v` or `--api-key=v`), or "".
func apiKeyArg(args []string) string {
	for i, a := range args {
		if a == "--" {
			return ""
		}
		if v, ok := strings.CutPrefix(a, "--api-key="); ok {
			return v
		}
		if a == "--api-key" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}
