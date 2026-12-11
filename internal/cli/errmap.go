package cli

import (
	"errors"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

// mapError converts a config.Error into the matching clierr kind, keeping its reason.
// Other errors pass through unchanged.
func mapError(err error) error {
	if errors.Is(err, prompt.ErrRejected) {
		return clierr.WithReason(clierr.Usage("%w", err), prompt.ReasonRejected)
	}
	var ce *config.Error
	if err == nil || !errors.As(err, &ce) {
		return err
	}
	var out error
	switch ce.Kind {
	case config.KindUsage:
		out = clierr.Usage("%w", err)
	case config.KindNotFound:
		out = clierr.NotFound("%w", err)
	case config.KindConflict:
		out = clierr.Conflict("%w", err)
	default:
		out = &clierr.Error{Code: clierr.CodeGeneral, Kind: "error", Err: err}
	}
	return clierr.WithReason(out, ce.Reason)
}
