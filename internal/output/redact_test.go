package output_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/output"
)

func TestRedactorRedact(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		in   string
		want string
	}{
		{"no keys leaves text", nil, "plain text", "plain text"},
		{"single key", []string{"kq83mzv1wx"}, "bad key kq83mzv1wx here", "bad key [redacted] here"},
		{"key twice", []string{"kq83mzv1wx"}, "kq83mzv1wx and kq83mzv1wx", "[redacted] and [redacted]"},
		{"empty key ignored", []string{"", "kq83mzv1wx"}, "a b c kq83mzv1wx", "a b c [redacted]"},
		{"several keys", []string{"kq83mzv1wx", "pd40ytr7ne"}, "kq83mzv1wx pd40ytr7ne", "[redacted] [redacted]"},
		{"substring key longest first", []string{"kq83mzv1wx", "kq83mzv1wxZZQQ"}, "got kq83mzv1wxZZQQ end", "got [redacted] end"},
		{"substring key longest first, reverse add", []string{"kq83mzv1wxZZQQ", "kq83mzv1wx"}, "got kq83mzv1wxZZQQ end", "got [redacted] end"},
		{"key with inner space (invalid stored key)", []string{"ab cd efgh1"}, `key "ab cd efgh1" rejected`, `key "[redacted]" rejected`},
		{"blank key ignored", []string{"   ", "\t"}, "a b  c\td", "a b  c\td"},
		{"key inside the mark", []string{"dact", "kq83mzv1wx"}, "kq83mzv1wx dact", "[redacted] [redacted]"},
		{"key red inside the mark", []string{"red", "kq83mzv1wx"}, "kq83mzv1wx red", "[redacted] [redacted]"},
		{"partial echo not removed", []string{"kq83mzv1wx"}, "kq83mz", "kq83mz"},
		{"Go-quoted backslash form", []string{`ab\cdefgh12xyz`}, `profile "ab\\cdefgh12xyz" not found`, `profile "[redacted]" not found`},
		{"Go-quoted double-quote form", []string{`ab"cdefgh12xyz`}, `profile "ab\"cdefgh12xyz" not found`, `profile "[redacted]" not found`},
		{"JSON-escaped HTML form", []string{`ab<cdefgh12xyz`}, `{"m":"ab\u003ccdefgh12xyz"}`, `{"m":"[redacted]"}`},
		{"raw form still removed", []string{`ab"cdefgh12xyz`}, `key ab"cdefgh12xyz`, `key [redacted]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := output.NewRedactor()
			for _, k := range tt.keys {
				r.Add(k)
			}
			if got := r.Redact(tt.in); got != tt.want {
				t.Fatalf("Redact(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRedactorWriterRedactsLines(t *testing.T) {
	r := output.NewRedactor()
	r.Add("kq83mzv1wx")
	var buf bytes.Buffer
	w := r.Writer(&buf)

	// The key arrives split across two writes; only the full line is safe to judge.
	_, _ = w.Write([]byte("Warning: echoed kq83"))
	if strings.Contains(buf.String(), "kq83") {
		t.Fatalf("partial line flushed before newline: %q", buf.String())
	}
	_, _ = w.Write([]byte("mzv1wx\nsecond kq83mzv1wx line\n"))

	want := "Warning: echoed [redacted]\nsecond [redacted] line\n"
	if got := buf.String(); got != want {
		t.Fatalf("writer output = %q, want %q", got, want)
	}
}
