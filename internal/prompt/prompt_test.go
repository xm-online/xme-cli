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
