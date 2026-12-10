package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

type fakeCreds struct {
	has        bool
	hasErr     error
	discardErr error
	discarded  []config.Identity
}

func (f *fakeCreds) Has(config.Identity) (bool, error) { return f.has, f.hasErr }
func (f *fakeCreds) Discard(i config.Identity) error {
	f.discarded = append(f.discarded, i)
	return f.discardErr
}

type confirmPrompter struct {
	prompt.Prompter
	answer bool
	asked  string
}

func (c *confirmPrompter) Confirm(title string) (bool, error) {
	c.asked = title
	return c.answer, nil
}

func runRemoveCmd(t *testing.T, dir string, creds config.CredentialStore, p prompt.Prompter, args ...string) (string, string, error) {
	t.Helper()
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	deps := Deps{
		Streams:  output.Streams{In: strings.NewReader(""), Out: out, ErrOut: errOut},
		Store:    func() *config.ProfileStore { return config.NewProfileStore(dir, creds) },
		Prompter: p,
	}
	root := &cobra.Command{Use: "xme", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().StringP("output", "o", "table", "")
	root.PersistentFlags().Bool("interactive", false, "")
	root.AddCommand(NewCmd(deps))
	root.SetArgs(append([]string{"profile"}, args...))
	err := root.Execute()
	return out.String(), errOut.String(), err
}

func seedRemove(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	s := config.NewProfileStore(dir, nil)
	for _, a := range [][2]string{{"dev", "https://dev.xme.example.test"}, {"old", "https://old.xme.example.test"}} {
		if _, err := s.Add(a[0], a[1]); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	l, err := config.NewProfileStore(dir, nil).List()
	if err != nil {
		t.Fatal(err)
	}
	var n []string
	for _, p := range l.Profiles {
		n = append(n, p.Name)
	}
	return n
}

func TestRemoveRequiresConfirmation(t *testing.T) {
	dir := seedRemove(t)
	_, _, err := runRemoveCmd(t, dir, nil, nil, "remove", "old")
	if reasonOf(err) != config.ReasonConfirmationRequired {
		t.Fatalf("reason = %q, err = %v", reasonOf(err), err)
	}
	if !strings.Contains(err.Error(), "--yes") {
		t.Errorf("message should explain --yes: %v", err)
	}
	if got := names(t, dir); len(got) != 2 {
		t.Errorf("profiles changed: %v", got)
	}
}

func TestRemoveYes(t *testing.T) {
	dir := seedRemove(t)
	creds := &fakeCreds{}
	out, errOut, err := runRemoveCmd(t, dir, creds, nil, "remove", "old", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	if out != "Removed profile \"old\" (https://old.xme.example.test)\n" || errOut != "" {
		t.Errorf("out=%q err=%q", out, errOut)
	}
	if got := names(t, dir); len(got) != 1 || got[0] != "dev" {
		t.Errorf("profiles = %v", got)
	}
	if len(creds.discarded) != 1 || creds.discarded[0].Name != "old" {
		t.Errorf("discarded = %v", creds.discarded)
	}
}

func TestRemoveCurrentWarns(t *testing.T) {
	dir := seedRemove(t)
	out, errOut, err := runRemoveCmd(t, dir, nil, nil, "remove", "dev", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `Removed profile "dev"`) {
		t.Errorf("out=%q", out)
	}
	want := "Warning: no current profile; name one with --profile or run \"xme profile use <name>\"\n"
	if errOut != want {
		t.Errorf("errOut=%q", errOut)
	}
	l, _ := config.NewProfileStore(dir, nil).List()
	if l.Current != "" {
		t.Errorf("current = %q", l.Current)
	}
}

func TestRemoveDryRun(t *testing.T) {
	tests := []struct {
		name string
		has  bool
		args []string
		want string
	}{
		{"no creds", false, []string{"--dry-run"}, "Would remove profile \"old\" (https://old.xme.example.test)\n"},
		{"creds", true, []string{"--dry-run"}, "Would remove profile \"old\" (https://old.xme.example.test) and its stored credentials\n"},
		{"wins over yes", true, []string{"--dry-run", "--yes"}, "Would remove profile \"old\" (https://old.xme.example.test) and its stored credentials\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := seedRemove(t)
			before, _ := os.ReadFile(filepath.Join(dir, "config.yaml"))
			creds := &fakeCreds{has: tt.has}
			out, _, err := runRemoveCmd(t, dir, creds, nil, append([]string{"remove", "old"}, tt.args...)...)
			if err != nil {
				t.Fatal(err)
			}
			if out != tt.want {
				t.Errorf("out=%q want %q", out, tt.want)
			}
			if got := names(t, dir); len(got) != 2 {
				t.Errorf("profiles changed: %v", got)
			}
			after, _ := os.ReadFile(filepath.Join(dir, "config.yaml"))
			if !bytes.Equal(before, after) {
				t.Error("file bytes changed")
			}
			if len(creds.discarded) != 0 {
				t.Error("discard called on dry run")
			}
		})
	}
}

func TestRemoveJSON(t *testing.T) {
	dir := seedRemove(t)
	out, _, err := runRemoveCmd(t, dir, nil, nil, "-o", "json", "remove", "dev", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Removed          map[string]any   `json:"removed"`
		DryRun           bool             `json:"dry_run"`
		CredentialsStore *bool            `json:"credentials_stored"`
		Warnings         []map[string]any `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.Removed["name"] != "dev" || got.Removed["was_current"] != true || got.DryRun || got.CredentialsStore != nil {
		t.Errorf("got %+v", got)
	}
	if len(got.Warnings) != 1 || got.Warnings[0]["code"] != "profile.current_cleared" {
		t.Errorf("warnings %v", got.Warnings)
	}
	out, _, err = runRemoveCmd(t, seedRemove(t), &fakeCreds{has: true}, nil, "-o", "json", "remove", "old", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"credentials_stored": true`) || !strings.Contains(out, `"dry_run": true`) {
		t.Errorf("out=%s", out)
	}
}

func TestRemoveDiscardFails(t *testing.T) {
	dir := seedRemove(t)
	creds := &fakeCreds{discardErr: errors.New("keychain locked")}
	_, _, err := runRemoveCmd(t, dir, creds, nil, "remove", "old", "--yes")
	if reasonOf(err) != config.ReasonCredentialsNotDiscarded {
		t.Fatalf("reason=%q err=%v", reasonOf(err), err)
	}
	if got := names(t, dir); len(got) != 1 || got[0] != "dev" {
		t.Errorf("profile not removed: %v", got)
	}
}

func TestRemoveInteractive(t *testing.T) {
	for _, answer := range []bool{true, false} {
		dir := seedRemove(t)
		p := &confirmPrompter{answer: answer}
		out, _, err := runRemoveCmd(t, dir, nil, p, "--interactive", "remove", "old")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p.asked, "old") || !strings.Contains(p.asked, "https://old.xme.example.test") {
			t.Errorf("prompt %q lacks name/address", p.asked)
		}
		n := len(names(t, dir))
		if answer && (n != 1 || !strings.Contains(out, "Removed")) {
			t.Errorf("yes: n=%d out=%q", n, out)
		}
		if !answer && n != 2 {
			t.Errorf("no: profiles changed, n=%d", n)
		}
	}
}

func TestRemoveMissingName(t *testing.T) {
	_, _, err := runRemoveCmd(t, seedRemove(t), nil, nil, "remove", "--yes")
	if reasonOf(err) != config.ReasonInputMissing {
		t.Errorf("reason=%q err=%v", reasonOf(err), err)
	}
}

func TestRemoveNotFound(t *testing.T) {
	_, _, err := runRemoveCmd(t, seedRemove(t), nil, nil, "remove", "qa", "--yes")
	if reasonOf(err) != config.ReasonNotFound {
		t.Errorf("reason=%q err=%v", reasonOf(err), err)
	}
}

func TestRemoveDryRunUnknownCredentialsState(t *testing.T) {
	for _, format := range []string{"table", "json"} {
		dir := seedRemove(t)
		creds := &fakeCreds{hasErr: errors.New("keychain locked")}
		out, _, err := runRemoveCmd(t, dir, creds, nil, "-o", format, "remove", "old", "--dry-run")
		if err == nil {
			t.Fatalf("%s: want error", format)
		}
		if reasonOf(err) == config.ReasonCredentialsNotDiscarded {
			t.Errorf("%s: wrong reason %q", format, reasonOf(err))
		}
		if out != "" {
			t.Errorf("%s: stdout must be empty on error, got %q", format, out)
		}
		if got := names(t, dir); len(got) != 2 {
			t.Errorf("%s: profiles changed: %v", format, got)
		}
	}
}
