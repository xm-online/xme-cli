package profile

import (
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/config"
)

func TestOverrideMessage(t *testing.T) {
	tests := []struct {
		name string
		src  config.Sources
		want string
	}{
		{"profile flag", config.Sources{ProfileFlag: "dev"}, "--profile dev overrides the current profile for this command"},
		{"address flag", config.Sources{BaseURLFlag: "https://x"}, "--base-url https://x overrides the current profile for this command"},
		{"address env", config.Sources{BaseURLEnv: "https://x"}, "XME_BASE_URL=https://x overrides the current profile for commands in this shell"},
		{"profile env", config.Sources{ProfileEnv: "dev"}, "XME_PROFILE=dev overrides the current profile for commands in this shell"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, ok := tt.src.HighestActive()
			if !ok {
				t.Fatal("no active source")
			}
			if got := overrideMessage(src, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOverrideMessageHidesCredentials(t *testing.T) {
	for _, s := range []config.Sources{
		{BaseURLFlag: "https://u:s3cret@a.example.test", BaseURLEnv: "https://u:s3cret@b.example.test"},
		{BaseURLFlag: "https://u:p#s3cret@a.example.test", BaseURLEnv: "https://u:p?s3cret@b.example.test"},
	} {
		assertOverrideHidesCredentials(t, s)
	}
}

func assertOverrideHidesCredentials(t *testing.T, s config.Sources) {
	t.Helper()
	for _, src := range []config.Source{config.SourceAddressFlag, config.SourceAddressEnv} {
		msg := overrideMessage(src, s)
		if strings.Contains(msg, "s3cret") {
			t.Errorf("%s: message leaks credentials: %s", src, msg)
		}
	}
}
