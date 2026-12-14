// Package envkey holds the key hand-off for commands that call the environment. It is a leaf
// package (imports only config and clierr) so command groups under internal/cli can use it
// without an import cycle.
package envkey

import (
	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/config"
)

// Machine reasons for a command that calls the environment without a usable key.
const (
	ReasonMissing = "auth.key_missing"
	ReasonInvalid = "auth.key_invalid"
	// ReasonRejected: the environment answered 401/403 to a call made with the key.
	ReasonRejected = "auth.key_rejected"
)

// Require is called by commands that call the environment. It returns nil when env carries
// a key, otherwise an Auth error naming the profile and the remedies. Commands that do not call
// the environment must not call it.
func Require(env config.Environment) error {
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
			ReasonInvalid)
	}
	return clierr.WithReason(clierr.Auth(
		"no API key for profile %q: re-add the profile with `--interactive`, pass `--api-key`, or set XME_API_KEY", name),
		ReasonMissing)
}
