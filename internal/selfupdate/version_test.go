package selfupdate_test

import (
	"testing"

	"github.com/xme-digital/xme-cli/internal/selfupdate"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		in, want string
		wantErr  bool
	}{
		{"v1.2.3", "1.2.3", false},
		{"1.2.3", "1.2.3", false},
		{"1.0.0-rc.1", "1.0.0-rc.1", false},
		{"banana", "", true},
		{"1.2", "", true},
		{"", "", true},
	}
	for _, tt := range tests {
		got, err := selfupdate.Normalize(tt.in)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("Normalize(%q) = %q, %v; want %q, err=%v", tt.in, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestIsDev(t *testing.T) {
	tests := map[string]bool{
		"0.0.0-dev+abc":        true,
		"1.0.1-dev.3+abc":      true,
		"test":                 true,
		"":                     true,
		"0.0.5":                false,
		"1.0.0-rc.1":           false,
		"0.0.5+dirty":          true,
		"1.0.0-rc.1.dev.3+abc": true,
		"1.0.0+abc":            true,
	}
	for in, want := range tests {
		if got := selfupdate.IsDev(in); got != want {
			t.Errorf("IsDev(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"0.0.6", "0.0.5", 1},
		{"0.0.5", "0.0.5", 0},
		{"0.0.5", "0.0.6", -1},
		{"0.0.10", "0.0.9", 1},
		{"1.0.0", "1.0.0-rc.1", 1},
	}
	for _, tt := range tests {
		if got := selfupdate.Compare(tt.a, tt.b); got != tt.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
