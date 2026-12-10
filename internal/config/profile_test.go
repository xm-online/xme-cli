package config

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateName(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{"simple", "dev", false},
		{"mixed", "Dev_1-x", false},
		{"64 chars", strings.Repeat("a", 64), false},
		{"65 chars", strings.Repeat("a", 65), true},
		{"dot", "dev.prod", true},
		{"non ascii", "dév", true},
		{"empty", "", true},
		{"space", "a b", true},
		{"newline suffix", "dev\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateName(%q) err=%v wantErr=%v", tt.in, err, tt.wantErr)
			}
			if err == nil {
				return
			}
			var ce *Error
			if !errors.As(err, &ce) || ce.Kind != KindUsage || ce.Reason != ReasonInvalidName {
				t.Fatalf("want usage/%s, got %#v", ReasonInvalidName, err)
			}
			if !strings.Contains(ce.Msg, "A-Za-z0-9") {
				t.Errorf("message should state allowed form: %q", ce.Msg)
			}
		})
	}
}

func TestSameName(t *testing.T) {
	if !SameName("dev", "Dev") || SameName("dev", "prod") {
		t.Fatal("SameName case-insensitivity broken")
	}
}

func TestNormalizeAddress(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		want        string
		insecure    bool
		wantErr     bool
		errContains string
	}{
		{"upper scheme host default port slash", "HTTPS://Dev.Example.Test:443/", "https://dev.example.test", false, false, ""},
		{"http default port", "http://Dev.Example.Test:80", "http://dev.example.test", true, false, ""},
		{"non-default port kept", "https://dev.example.test:8443", "https://dev.example.test:8443", false, false, ""},
		{"http 443 kept", "http://dev.example.test:443", "http://dev.example.test:443", true, false, ""},
		{"path kept, trailing slash dropped", "https://dev.example.test/gw/", "https://dev.example.test/gw", false, false, ""},
		{"path case kept", "https://dev.example.test/GW", "https://dev.example.test/GW", false, false, ""},
		{"userinfo", "https://u:p@dev.example.test", "", false, true, "credentials"},
		{"user only", "https://u@dev.example.test", "", false, true, "credentials"},
		{"query", "https://dev.example.test?a=1", "", false, true, "query"},
		{"empty query marker", "https://dev.example.test/?", "", false, true, "query"},
		{"fragment", "https://dev.example.test#x", "", false, true, "fragment"},
		{"ftp", "ftp://dev.example.test", "", false, true, "http"},
		{"no scheme", "dev.example.test", "", false, true, "http"},
		{"empty host", "https://", "", false, true, "host"},
		{"empty", "", "", false, true, "http"},
		{"spaces trimmed", "  https://dev.example.test  ", "https://dev.example.test", false, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, insecure, err := NormalizeAddress(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tt.wantErr)
			}
			if tt.wantErr {
				var ce *Error
				if !errors.As(err, &ce) || ce.Kind != KindUsage || ce.Reason != ReasonInvalidAddress {
					t.Fatalf("want usage/%s, got %#v", ReasonInvalidAddress, err)
				}
				if !strings.Contains(ce.Msg, tt.errContains) {
					t.Errorf("msg %q lacks %q", ce.Msg, tt.errContains)
				}
				return
			}
			if got != tt.want || insecure != tt.insecure {
				t.Fatalf("got (%q,%v) want (%q,%v)", got, insecure, tt.want, tt.insecure)
			}
		})
	}
}

func TestNormalizeAddressEquivalence(t *testing.T) {
	a, _, _ := NormalizeAddress("HTTPS://Dev.Example.Test:443/")
	b, _, _ := NormalizeAddress("https://dev.example.test")
	if a != b {
		t.Fatalf("expected equal: %q %q", a, b)
	}
	c, _, _ := NormalizeAddress("https://dev.example.test/gw")
	d, _, _ := NormalizeAddress("https://dev.example.test/GW")
	if c == d || c == a {
		t.Fatalf("different paths must differ: %q %q %q", a, c, d)
	}
}

func TestErrorFormat(t *testing.T) {
	e := &Error{Kind: KindConflict, Reason: ReasonNameTaken, Msg: "boom"}
	if e.Error() != "boom" {
		t.Fatalf("got %q", e.Error())
	}
	inner := errors.New("inner")
	wrapped := &Error{Kind: KindGeneral, Msg: "x", Err: inner}
	if !errors.Is(wrapped, inner) {
		t.Fatal("Unwrap missing")
	}
}

func TestInvalidAddressMessageHidesCredentials(t *testing.T) {
	for _, raw := range []string{"https://u:s3cret@h.example.test", "ftp://s3cret@h.example.test", "https://u:s3cret@h.example.test/?q#f", "u:s3cret@h.example.test", "https://u:p#s3cret@h.example.test", "https://u:p/s3cret@h.example.test"} {
		_, _, err := NormalizeAddress(raw)
		if err == nil {
			t.Fatalf("%s accepted", raw)
		}
		if strings.Contains(err.Error(), "s3cret") {
			t.Errorf("message leaks credentials: %s", err)
		}
		if !strings.Contains(err.Error(), "h.example.test") {
			t.Errorf("message must still name the host: %s", err)
		}
	}
}

func TestRedactAddress(t *testing.T) {
	tests := map[string]string{
		"https://u:s3cret@h.example.test/p?x=a@b": "https://***@h.example.test/p?x=a@b",
		"https://h.example.test/a@b":              "https://h.example.test/a@b",
		"https://h.example.test":                  "https://h.example.test",
		"u:s3cret@h.example.test":                 "***@h.example.test",
		"":                                        "",
		// A password holding / ? or # (re-review R1) must still be hidden.
		"https://u:p#s3cret@h.example.test":        "https://***@h.example.test",
		"https://u:p?s3cret@h.example.test/gw":     "https://***@h.example.test/gw",
		"https://u:p/s3cret@h.example.test":        "https://***@h.example.test",
		"https://u:/s3cret@h.example.test":         "https://***@h.example.test",
		"https://u:p/a@b#s3cret@h.example.test/gw": "https://***@h.example.test/gw",
		"https://u#s3cret@h.example.test":          "https://***@h.example.test",
		"https://h.example.test:8443/a@b":          "https://h.example.test:8443/a@b",
		"https://[::1]/a@b":                        "https://[::1]/a@b",
		"https://[::1]:8443/a@b":                   "https://[::1]:8443/a@b",
	}
	for in, want := range tests {
		if got := RedactAddress(in); got != want {
			t.Errorf("RedactAddress(%q) = %q, want %q", in, got, want)
		}
	}
}
