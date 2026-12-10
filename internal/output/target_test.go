package output_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/output"
)

func TestInsecureAddressWarning(t *testing.T) {
	tests := []struct {
		name    string
		address string
		warn    bool
	}{
		{"http warns", "http://example.test", true},
		{"uppercase scheme warns", "HTTP://example.test", true},
		{"https silent", "https://example.test", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, ok := output.InsecureAddressWarning(tt.address)
			if ok != tt.warn {
				t.Fatalf("ok = %v, want %v", ok, tt.warn)
			}
			if ok && w.Code != "profile.insecure_address" {
				t.Fatalf("code = %q, want profile.insecure_address", w.Code)
			}
		})
	}
}

func TestTargetWarnsOnHTTP(t *testing.T) {
	var buf bytes.Buffer
	output.Target(&buf, output.FormatTable, "p", "http://example.test", "profile")
	if !strings.Contains(buf.String(), "Warning: ") {
		t.Fatalf("no warning in %q", buf.String())
	}
}
