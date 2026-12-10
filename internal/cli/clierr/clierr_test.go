package clierr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, clierr.CodeOK},
		{"untyped", errors.New("boom"), clierr.CodeGeneral},
		{"usage", clierr.Usage("bad flag"), clierr.CodeUsage},
		{"auth", clierr.Auth("expired"), clierr.CodeAuth},
		{"not found", clierr.NotFound("tenant %q", "x"), clierr.CodeNotFound},
		{"conflict", clierr.Conflict("exists"), clierr.CodeConflict},
		{"wrapped", fmt.Errorf("ctx: %w", clierr.Auth("expired")), clierr.CodeAuth},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := clierr.ExitCode(tt.err); got != tt.want {
				t.Errorf("ExitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestReason(t *testing.T) {
	base := clierr.WithReason(clierr.NotFound("profile %q not found", "qa"), "profile.not_found")
	tests := []struct {
		name     string
		err      error
		want     string
		wantCode int
		wantKind string
	}{
		{"nil", nil, "", clierr.CodeOK, "error"},
		{"untyped", errors.New("boom"), "", clierr.CodeGeneral, "error"},
		{"typed without reason", clierr.Usage("bad"), "", clierr.CodeUsage, "usage"},
		{"with reason", base, "profile.not_found", clierr.CodeNotFound, "not_found"},
		{"wrapped", fmt.Errorf("ctx: %w", base), "profile.not_found", clierr.CodeNotFound, "not_found"},
		{"untyped with reason stays untyped", clierr.WithReason(errors.New("x"), "r"), "", clierr.CodeGeneral, "error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := clierr.Reason(tt.err); got != tt.want {
				t.Errorf("Reason() = %q, want %q", got, tt.want)
			}
			if got := clierr.ExitCode(tt.err); got != tt.wantCode {
				t.Errorf("ExitCode() = %d, want %d", got, tt.wantCode)
			}
			if got := clierr.Kind(tt.err); got != tt.wantKind {
				t.Errorf("Kind() = %q, want %q", got, tt.wantKind)
			}
		})
	}
}

func TestWithReasonNil(t *testing.T) {
	if clierr.WithReason(nil, "r") != nil {
		t.Error("WithReason(nil) must be nil")
	}
}
