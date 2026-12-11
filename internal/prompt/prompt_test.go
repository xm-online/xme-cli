package prompt_test

import (
	"errors"
	"fmt"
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
		wantErrMsg string // substring of the error; piped rejections are never written to ErrOut
	}{
		{name: "one line", input: "abc123\n", validate: noSpaces, want: "abc123"},
		{name: "crlf trimmed", input: "abc123\r\n", validate: noSpaces, want: "abc123"},
		{name: "last line without newline", input: "abc123", validate: noSpaces, want: "abc123"},
		{name: "only first line is read", input: "first\nsecond\n", validate: noSpaces, want: "first"},
		{name: "nil validate", input: "abc\n", want: "abc"},
		{name: "blank then valid", input: "\nabc123\n", validate: noSpaces, want: "abc123"},
		{name: "rejected then valid", input: "bad key\ngood\n", validate: noSpaces, want: "good"},
		{name: "empty input aborts", input: "", validate: noSpaces, wantErr: prompt.ErrAborted},
		{
			name: "ends before a valid key aborts with the last rule", input: "\nbad key\n", validate: noSpaces,
			wantErr: prompt.ErrAborted, wantErrMsg: "a key must not contain spaces",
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
			if tt.wantErrMsg != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErrMsg)) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.wantErrMsg)
			}
			// A piped rejection is never printed: stderr stays clean for -o json (review-2026-12-11-3 S3).
			if errOut.Len() != 0 {
				t.Fatalf("ErrOut = %q, want empty", errOut.String())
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

func pipedHuh(input string) (*prompt.Huh, *strings.Builder, *strings.Builder) {
	var out, errOut strings.Builder
	return prompt.NewHuh(output.Streams{In: strings.NewReader(input), Out: &out, ErrOut: &errOut}), &out, &errOut
}

func TestHuhPipedSharedReader(t *testing.T) {
	h, out, errOut := pipedHuh("dev\nhttps://dev.example.test\nbeta\nYES\nSecretKey123\n")
	name, err := h.Text("Profile name", nonEmpty)
	if err != nil || name != "dev" {
		t.Fatalf("name = %q, %v", name, err)
	}
	addr, err := h.Text("Address", nil)
	if err != nil || addr != "https://dev.example.test" {
		t.Fatalf("addr = %q, %v", addr, err)
	}
	sel, err := h.Select("Profile", []string{"alpha", "beta"})
	if err != nil || sel != "beta" {
		t.Fatalf("select = %q, %v", sel, err)
	}
	ok, err := h.Confirm("Sure?")
	if err != nil || !ok {
		t.Fatalf("confirm = %v, %v", ok, err)
	}
	key, err := h.Secret("API key", noSpaces)
	if err != nil || key != "SecretKey123" {
		t.Fatalf("key = %q, %v", key, err)
	}
	for _, v := range []string{"dev", "https://dev.example.test", "beta", "SecretKey123"} {
		if strings.Contains(out.String(), v) || strings.Contains(errOut.String(), v) {
			t.Fatalf("answer %q echoed: Out=%q ErrOut=%q", v, out.String(), errOut.String())
		}
	}
}

// A rejected piped Text/Select/Confirm answer fails at once with ErrRejected; nothing is
// printed and the error names the prompt, never the value or the validator's text (R1).
func TestHuhPipedRejectFailsWithoutValue(t *testing.T) {
	const val = "sk.live+abc/DEF=123456"
	quoting := func(s string) error { return fmt.Errorf("invalid profile name %q", s) }
	calls := map[string]func(h *prompt.Huh) error{
		"text": func(h *prompt.Huh) error {
			_, err := h.Text("Profile name", quoting)
			return err
		},
		"select": func(h *prompt.Huh) error {
			_, err := h.Select("Profile", []string{"alpha", "beta"})
			return err
		},
		"confirm": func(h *prompt.Huh) error {
			_, err := h.Confirm("Sure?")
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			h, out, errOut := pipedHuh(val + "\nalpha\ny\n")
			err := call(h)
			if !errors.Is(err, prompt.ErrRejected) {
				t.Fatalf("err = %v; want ErrRejected", err)
			}
			if strings.Contains(err.Error(), "sk.live") || strings.Contains(err.Error(), "invalid profile name") {
				t.Fatalf("error quotes the value or validator text: %q", err)
			}
			if out.Len() != 0 || errOut.Len() != 0 {
				t.Fatalf("prompter printed: Out=%q ErrOut=%q", out.String(), errOut.String())
			}
		})
	}
	h, _, _ := pipedHuh("x\n")
	_, err := h.Text("Profile name", quoting)
	if err == nil || !strings.Contains(err.Error(), "Profile name") {
		t.Fatalf("error does not name the prompt: %v", err)
	}
}

func TestHuhPipedConfirm(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{{"y\n", true}, {"Yes\n", true}, {"n\n", false}, {"NO\n", false}}
	for _, tt := range tests {
		h, _, _ := pipedHuh(tt.input)
		got, err := h.Confirm("Sure?")
		if err != nil || got != tt.want {
			t.Fatalf("%q: got %v, %v", tt.input, got, err)
		}
	}
}

func TestHuhPipedEOFAborts(t *testing.T) {
	h, _, _ := pipedHuh("")
	if _, err := h.Text("Name", nil); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("Text err = %v", err)
	}
	if _, err := h.Select("P", []string{"a"}); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("Select err = %v", err)
	}
	if _, err := h.Confirm("?"); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("Confirm err = %v", err)
	}
	h, _, _ = pipedHuh("bad\n")
	if _, err := h.Secret("Key", func(string) error { return errors.New("no") }); !errors.Is(err, prompt.ErrAborted) {
		t.Fatalf("Secret rejected then EOF err = %v", err)
	}
}

func TestHuhPipedLineTooLong(t *testing.T) {
	long := strings.Repeat("k", 4097)
	for name, call := range map[string]func(h *prompt.Huh) error{
		"secret": func(h *prompt.Huh) error { _, err := h.Secret("K", nil); return err },
		"text":   func(h *prompt.Huh) error { _, err := h.Text("T", nil); return err },
	} {
		h, out, errOut := pipedHuh(long + "\n")
		err := call(h)
		if !errors.Is(err, prompt.ErrLineTooLong) {
			t.Fatalf("%s: err = %v", name, err)
		}
		if strings.Contains(err.Error(), "kkkk") || strings.Contains(out.String()+errOut.String(), "kkkk") {
			t.Fatalf("%s: line content leaked", name)
		}
	}
	h, _, _ := pipedHuh(strings.Repeat("k", 4096) + "\n")
	if got, err := h.Text("T", nil); err != nil || len(got) != 4096 {
		t.Fatalf("exactly at cap: len=%d err=%v", len(got), err)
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
