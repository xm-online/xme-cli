package cli

import (
	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

// Environment variables that select the target environment.
const (
	envProfile = "XME_PROFILE"
	envBaseURL = "XME_BASE_URL"
	envAPIKey  = "XME_API_KEY"
)

// Sources collects the raw environment selectors from global flags and environment variables.
func (d Deps) sources(g *GlobalOptions) config.Sources {
	return config.Sources{
		ProfileFlag: g.Profile,
		BaseURLFlag: g.BaseURL,
		APIKeyFlag:  g.APIKey,
		BaseURLEnv:  d.getenv(envBaseURL),
		ProfileEnv:  d.getenv(envProfile),
		APIKeyEnv:   d.getenv(envAPIKey),
	}
}

func (d Deps) getenv(k string) string {
	if d.Getenv == nil {
		return ""
	}
	return d.Getenv(k)
}

// ResolveTarget is the one way a command obtains its environment. It resolves once, and in
// table mode writes the Target diagnostic line (and http warning) to stderr before any data.
func ResolveTarget(cmd *cobra.Command, deps Deps, g *GlobalOptions) (config.Environment, error) {
	env, err := resolveEnv(cmd, deps, g)
	if err != nil {
		return config.Environment{}, err
	}
	label := env.Source.Label()
	if env.Source == config.SourceCurrentProfile {
		label = "current profile"
	}
	name := ""
	if env.Identity.Kind == config.IdentitySaved {
		name = env.Identity.Name
	}
	output.Target(deps.Streams.ErrOut, g.Format(), name, env.Identity.Address, label)
	return env, nil
}

// resolveEnv runs the resolver with no output; ResolveTarget and `profile resolve` share it.
func resolveEnv(_ *cobra.Command, deps Deps, g *GlobalOptions) (config.Environment, error) {
	r := config.NewResolver(deps.sources(g), deps.loadFile)
	env, err := r.Resolve()
	if err != nil {
		return config.Environment{}, mapError(err)
	}
	return env, nil
}

// Machine reasons for a command that calls the environment without a usable key.
const (
	ReasonKeyMissing = "auth.key_missing"
	ReasonKeyInvalid = "auth.key_invalid"
)

// RequireKey is called by commands that call the environment. It returns nil when env carries
// a key, otherwise an Auth error naming the profile and the remedies. Commands that do not call
// the environment must not call it.
func RequireKey(env config.Environment) error {
	if env.APIKey != "" {
		return nil
	}
	name := env.Identity.Name
	if name == "" {
		name = env.Identity.Address
	}
	if env.KeyState == config.KeyInvalid {
		return clierr.WithReason(clierr.Auth(
			"the stored API key of profile %q is invalid: re-add the profile with `--interactive`, or pass `--api-key`", name),
			ReasonKeyInvalid)
	}
	return clierr.WithReason(clierr.Auth(
		"no API key for profile %q: re-add the profile with `--interactive`, pass `--api-key`, or set XME_API_KEY", name),
		ReasonKeyMissing)
}
