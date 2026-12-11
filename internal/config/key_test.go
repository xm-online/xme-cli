package config

import (
	"strings"
	"testing"
)

func TestStoredKey(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantKey   string
		wantState KeyState
	}{
		{"plain", "abc123", "abc123", KeyStored},
		{"all printable punctuation", "!~-_=+/.:@#$%^&*()", "!~-_=+/.:@#$%^&*()", KeyStored},
		{"surrounding spaces trimmed", "  abc123  ", "abc123", KeyStored},
		{"trailing newline trimmed", "abc123\n", "abc123", KeyStored},
		{"surrounding CRLF and tabs trimmed", "\t\r\nabc123\r\n\t", "abc123", KeyStored},
		{"empty is none", "", "", KeyNone},
		{"spaces only is none", "   ", "", KeyNone},
		{"whitespace and newlines only is none", " \t\r\n ", "", KeyNone},
		{"inner space invalid", "abc 123", "", KeyInvalid},
		{"inner tab invalid", "abc\t123", "", KeyInvalid},
		{"inner newline invalid", "abc\n123", "", KeyInvalid},
		{"inner CR invalid", "abc\r123", "", KeyInvalid},
		{"NUL invalid", "abc\x00123", "", KeyInvalid},
		{"control char invalid", "abc\x1f123", "", KeyInvalid},
		{"DEL invalid", "abc\x7f123", "", KeyInvalid},
		{"non-ASCII invalid", "abcé123", "", KeyInvalid},
		{"non-ASCII only invalid", "ключ", "", KeyInvalid},
		{"invalid after trim still invalid", "  ab cd  ", "", KeyInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, state := StoredKey(tt.raw)
			if state != tt.wantState || key != tt.wantKey {
				t.Errorf("StoredKey(%q) = (%q, %q), want (%q, %q)", tt.raw, key, state, tt.wantKey, tt.wantState)
			}
		})
	}
}

func TestKeyStateValues(t *testing.T) {
	if KeyStored != "stored" || KeyInvalid != "invalid" || KeyNone != "none" {
		t.Errorf("states = %q %q %q, want stored invalid none", KeyStored, KeyInvalid, KeyNone)
	}
}

func TestValidateStoredKey(t *testing.T) {
	const msg = "an API key is one unbroken line of printable characters"
	tests := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{"valid", "abc123", false},
		{"valid with surrounding whitespace", "  abc123\n", false},
		{"blank", "", true},
		{"spaces only", "   ", true},
		{"newline only", "\n", true},
		{"inner space", "abc 123", true},
		{"inner newline", "abc\n123", true},
		{"inner tab", "abc\t123", true},
		{"NUL", "abc\x00", true},
		{"non-ASCII", "abcé", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStoredKey(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateStoredKey(%q) = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), msg) {
				t.Errorf("error = %q, want it to contain %q", err.Error(), msg)
			}
		})
	}
}

func TestTail(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want string
	}{
		{"empty", "", ""},
		{"short", "abc", ""},
		{"exactly 4", "abcd", ""},
		{"exactly 8", "12345678", ""},
		{"9 characters", "123456789", "6789"},
		{"long", "sk-live-abcdef0123456789", "6789"},
		{"8 runes non-ASCII per-run key", "абвгґдеє", ""},
		{"9 runes non-ASCII per-run key", "абвгґдеєж", "деєж"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Tail(tt.key); got != tt.want {
				t.Errorf("Tail(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}
