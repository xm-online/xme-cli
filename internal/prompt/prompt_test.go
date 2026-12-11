package prompt_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

var (
	_ prompt.Prompter = (*prompt.Fake)(nil)
	_ prompt.Prompter = (*prompt.Huh)(nil)
)

func nonEmpty(s string) error {
	if s == "" {
		return errors.New("must not be empty")
	}
	return nil
}

func TestFakeText(t *testing.T) {
	tests := []struct {
		name      string
		answers   []string
		validate  func(string) error
		want      string
		wantErr   error
		wantRejec []string
	}{
		{name: "accepts valid", answers: []string{"dev"}, validate: nonEmpty, want: "dev"},
		{name: "nil validate", answers: []string{""}, want: ""},
		{name: "re-asks on reject", answers: []string{"", "dev"}, validate: nonEmpty, want: "dev", wantRejec: []string{"must not be empty"}},
		{name: "exhausted aborts", answers: nil, validate: nonEmpty, wantErr: prompt.ErrAborted},
		{name: "all rejected aborts", answers: []string{""}, validate: nonEmpty, wantErr: prompt.ErrAborted, wantRejec: []string{"must not be empty"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &prompt.Fake{Texts: tt.answers}
			got, err := f.Text("Name", tt.validate)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			if strings.Join(f.Rejections, "|") != strings.Join(tt.wantRejec, "|") {
				t.Fatalf("rejections = %v, want %v", f.Rejections, tt.wantRejec)
			}
		})
	}
}

func TestFakeSelect(t *testing.T) {
	f := &prompt.Fake{Selects: []string{"b", "zzz"}}
	if got, err := f.Select("Pick", []string{"a", "b"}); err != nil || got != "b" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := f.Select("Pick", []string{"a", "b"}); err == nil {
		t.Fatal("expected error for answer not in options")
	}
	if _, err := f.Select("Pick", []string{"a"}); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("err = %v, want ErrAborted", err)
	}
}

func TestFakeConfirm(t *testing.T) {
	f := &prompt.Fake{Confirms: []bool{true}}
	if got, err := f.Confirm("Sure?"); err != nil || !got {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := f.Confirm("Sure?"); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("err = %v, want ErrAborted", err)
	}
}

func TestFakeAbort(t *testing.T) {
	f := &prompt.Fake{Abort: true, Texts: []string{"x"}}
	if _, err := f.Text("t", nil); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("err = %v", err)
	}
}

func TestHuhSelectEmptyOptions(t *testing.T) {
	h := prompt.NewHuh(output.Streams{In: strings.NewReader(""), Out: &strings.Builder{}, ErrOut: &strings.Builder{}})
	if _, err := h.Select("Pick", nil); err == nil {
		t.Fatal("expected error for empty options")
	}
}

func noSpaces(s string) error {
	if s == "" {
		return errors.New("a key is one unbroken line of characters")
	}
	if strings.ContainsAny(s, " \t") {
		return errors.New("a key must not contain spaces")
	}
	return nil
}

func TestHuhSecretPiped(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		validate   func(string) error
		want       string
		wantErr    error
		wantErrOut []string // substrings that must appear on ErrOut
	}{
		{name: "one line", input: "abc123\n", validate: noSpaces, want: "abc123"},
		{name: "crlf trimmed", input: "abc123\r\n", validate: noSpaces, want: "abc123"},
		{name: "last line without newline", input: "abc123", validate: noSpaces, want: "abc123"},
		{name: "only first line is read", input: "first\nsecond\n", validate: noSpaces, want: "first"},
		{name: "nil validate", input: "abc\n", want: "abc"},
		{
			name: "blank then valid", input: "\nabc123\n", validate: noSpaces, want: "abc123",
			wantErrOut: []string{"a key is one unbroken line of characters"},
		},
		{
			name: "rejected then valid", input: "bad key\ngood\n", validate: noSpaces, want: "good",
			wantErrOut: []string{"a key must not contain spaces"},
		},
		{name: "empty input aborts", input: "", validate: noSpaces, wantErr: prompt.ErrAborted},
		{
			name: "ends before a valid key aborts", input: "\nbad key\n", validate: noSpaces, wantErr: prompt.ErrAborted,
			wantErrOut: []string{"a key is one unbroken line of characters", "a key must not contain spaces"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut strings.Builder
			h := prompt.NewHuh(output.Streams{In: strings.NewReader(tt.input), Out: &out, ErrOut: &errOut})
			got, err := h.Secret("API key (from XME Admin UI)", tt.validate)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			for _, s := range tt.wantErrOut {
				if !strings.Contains(errOut.String(), s) {
					t.Fatalf("ErrOut = %q, want it to contain %q", errOut.String(), s)
				}
			}
			// The secret value (accepted or rejected) is never written to any stream.
			for _, secret := range []string{"abc123", "good", "bad key", "first", "second"} {
				if strings.Contains(out.String(), secret) || strings.Contains(errOut.String(), secret) {
					t.Fatalf("secret %q leaked: Out=%q ErrOut=%q", secret, out.String(), errOut.String())
				}
			}
		})
	}
}

func TestFakeSecret(t *testing.T) {
	tests := []struct {
		name     string
		secrets  []string
		validate func(string) error
		want     string
		wantErr  error
	}{
		{name: "accepts valid", secrets: []string{"abc123"}, validate: noSpaces, want: "abc123"},
		{name: "nil validate", secrets: []string{""}, want: ""},
		{name: "re-asks on reject", secrets: []string{"", "bad key", "abc123"}, validate: noSpaces, want: "abc123"},
		{name: "exhausted aborts", secrets: nil, validate: noSpaces, wantErr: prompt.ErrAborted},
		{name: "all rejected aborts", secrets: []string{"", "bad key"}, validate: noSpaces, wantErr: prompt.ErrAborted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &prompt.Fake{Secrets: tt.secrets}
			got, err := f.Secret("API key", tt.validate)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFakeSecretConsumesInOrderAndAbort(t *testing.T) {
	f := &prompt.Fake{Secrets: []string{"one", "two"}}
	for _, want := range []string{"one", "two"} {
		if got, err := f.Secret("k", nil); err != nil || got != want {
			t.Fatalf("got %q, %v, want %q", got, err, want)
		}
	}
	if _, err := f.Secret("k", nil); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("err = %v, want ErrAborted", err)
	}
	a := &prompt.Fake{Abort: true, Secrets: []string{"x"}}
	if _, err := a.Secret("k", nil); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("err = %v, want ErrAborted", err)
	}
}
