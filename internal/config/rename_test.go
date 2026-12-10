package config

import (
	"errors"
	"testing"
)

func TestRetryRename(t *testing.T) {
	busy := errors.New("busy")
	fatal := errors.New("fatal")
	retryable := func(err error) bool { return errors.Is(err, busy) }

	tests := []struct {
		name      string
		failures  []error
		wantErr   error
		wantCalls int
	}{
		{"first try", nil, nil, 1},
		{"busy then ok", []error{busy, busy}, nil, 3},
		{"not retryable", []error{fatal}, fatal, 1},
		{"busy until attempts run out", []error{busy, busy, busy, busy, busy}, busy, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			rename := func(_, _ string) error {
				calls++
				if calls <= len(tt.failures) {
					return tt.failures[calls-1]
				}
				return nil
			}
			err := retryRename(rename, retryable, 4, 0, "a", "b")
			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", calls, tt.wantCalls)
			}
		})
	}
}
