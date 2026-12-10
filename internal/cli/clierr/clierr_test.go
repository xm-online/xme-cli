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
