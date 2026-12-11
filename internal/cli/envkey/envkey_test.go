package envkey

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/config"
)

func TestRequire(t *testing.T) {
	saved := config.Identity{Kind: config.IdentitySaved, Name: "stage", Address: "https://stage.xme.example.test"}
	adhoc := config.Identity{Kind: config.IdentityAdHoc, Address: "https://adhoc.xme.example.test"}
	tests := []struct {
		name       string
		env        config.Environment
		wantReason string   // empty: Require must return nil
		wantInMsg  []string // all must appear in the message
	}{
		{
			name:       "saved profile, no key",
			env:        config.Environment{Identity: saved, KeySource: config.KeySourceNone, KeyState: config.KeyNone},
			wantReason: "auth.key_missing",
			wantInMsg:  []string{"stage", "--interactive", "--api-key", "XME_API_KEY"},
		},
		{
			name:       "stored key invalid, no flag",
			env:        config.Environment{Identity: saved, KeySource: config.KeySourceNone, KeyState: config.KeyInvalid},
			wantReason: "auth.key_invalid",
			wantInMsg:  []string{"stage", "invalid", "--interactive", "--api-key"},
		},
		{
			name: "stored key invalid, flag wins",
			env:  config.Environment{Identity: saved, APIKey: "flagvalue1", KeySource: config.KeySourceFlag, KeyState: config.KeyInvalid},
		},
		{
			name: "env var key",
			env:  config.Environment{Identity: saved, APIKey: "envvalue1", KeySource: config.KeySourceEnv, KeyState: config.KeyNone},
		},
		{
			name: "stored key usable",
			env:  config.Environment{Identity: saved, APIKey: "storedvalue1", KeySource: config.KeySourceStored, KeyState: config.KeyStored},
		},
		{
			name: "ad-hoc with key",
			env:  config.Environment{Identity: adhoc, APIKey: "adhocvalue1", KeySource: config.KeySourceFlag, KeyState: config.KeyNone},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Require(tt.env)
			if tt.wantReason == "" {
				if err != nil {
					t.Fatalf("Require = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Require = nil, want auth error")
			}
			if got := clierr.ExitCode(err); got != 3 {
				t.Fatalf("exit code = %d, want 3", got)
			}
			if got := clierr.Kind(err); got != "auth" {
				t.Fatalf("kind = %q, want auth", got)
			}
			if got := clierr.Reason(err); got != tt.wantReason {
				t.Fatalf("reason = %q, want %q", got, tt.wantReason)
			}
			for _, s := range tt.wantInMsg {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("message %q lacks %q", err.Error(), s)
				}
			}
		})
	}
}

func TestReasonsPinned(t *testing.T) {
	if ReasonMissing != "auth.key_missing" || ReasonInvalid != "auth.key_invalid" {
		t.Fatalf("reasons changed: %q %q", ReasonMissing, ReasonInvalid)
	}
}

// The key_missing message must not claim the stored key is invalid, and key_invalid must not
// offer XME_API_KEY (it cannot fill in over an invalid stored key).
func TestRequireMessagesDistinct(t *testing.T) {
	id := config.Identity{Kind: config.IdentitySaved, Name: "stage", Address: "https://stage.xme.example.test"}
	missing := Require(config.Environment{Identity: id, KeyState: config.KeyNone})
	invalid := Require(config.Environment{Identity: id, KeyState: config.KeyInvalid})
	if missing == nil || invalid == nil {
		t.Fatalf("want both errors, got %v / %v", missing, invalid)
	}
	if strings.Contains(missing.Error(), "invalid") {
		t.Errorf("key_missing message mentions invalid: %q", missing)
	}
	if strings.Contains(invalid.Error(), "XME_API_KEY") {
		t.Errorf("key_invalid message offers XME_API_KEY: %q", invalid)
	}
}

// envkey is a leaf: groups import it, so it must not depend on internal/cli or any group.
func TestLeafPackage(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "github.com/xme-digital/xme-cli/internal/cli"
	for _, dep := range strings.Fields(string(out)) {
		if strings.HasPrefix(dep, prefix) &&
			dep != prefix+"/clierr" && dep != prefix+"/envkey" {
			t.Errorf("envkey depends on %s", dep)
		}
	}
}
