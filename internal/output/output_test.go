package output_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/xme-digital/xme-cli/internal/output"
)

func TestError(t *testing.T) {
	tests := []struct {
		name   string
		f      output.Format
		reason string
		want   string
	}{
		{"table", output.FormatTable, "", "Error: boom\n"},
		{"table with reason unchanged", output.FormatTable, "x.y", "Error: boom\n"},
		{"json no reason", output.FormatJSON, "", "{\n  \"error\": {\n    \"code\": \"usage\",\n    \"message\": \"boom\"\n  }\n}\n"},
		{"json reason", output.FormatJSON, "x.y", "{\n  \"error\": {\n    \"code\": \"usage\",\n    \"reason\": \"x.y\",\n    \"message\": \"boom\"\n  }\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			output.Error(&buf, tt.f, "usage", tt.reason, errors.New("boom"))
			if buf.String() != tt.want {
				t.Errorf("got %q, want %q", buf.String(), tt.want)
			}
		})
	}
}

func TestWarnings(t *testing.T) {
	ws := []output.Warning{{Code: "a.b", Message: "first"}, {Code: "c.d", Message: "second"}}
	var buf bytes.Buffer
	output.Warnings(&buf, output.FormatTable, ws)
	if got, want := buf.String(), "Warning: first\nWarning: second\n"; got != want {
		t.Errorf("table: got %q, want %q", got, want)
	}

	buf.Reset()
	output.Warnings(&buf, output.FormatJSON, ws)
	if buf.Len() != 0 {
		t.Errorf("json mode must print nothing, got %q", buf.String())
	}

	buf.Reset()
	output.Warnings(&buf, output.FormatTable, nil)
	if buf.Len() != 0 {
		t.Errorf("empty must print nothing, got %q", buf.String())
	}
}

func TestWarningJSON(t *testing.T) {
	b, err := json.Marshal(output.Warning{Code: "a.b", Message: "m"})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"code":"a.b","message":"m"}`; string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}
}

func TestNonNil(t *testing.T) {
	b, _ := json.Marshal(struct {
		W []output.Warning `json:"warnings"`
	}{output.NonNil(nil)})
	if want := `{"warnings":[]}`; string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}
}
