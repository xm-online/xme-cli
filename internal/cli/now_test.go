package cli_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/output"
)

// TestProfileAddUsesDepsNow proves Deps.Now reaches the store: the saved create_date is the
// injected clock, in UTC.
func TestProfileAddUsesDepsNow(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 5, 6, 11, 12, 13, 0, time.FixedZone("EEST", 3*60*60))
	var out, errOut bytes.Buffer
	err := cli.Execute(context.Background(), []string{"profile", "add", "dev", "https://dev.xme.example.test"}, cli.Deps{
		Streams:   output.Streams{In: strings.NewReader(""), Out: &out, ErrOut: &errOut},
		Getenv:    func(string) string { return "" },
		ConfigDir: dir,
		Now:       func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("add: %v\n%s", err, errOut.String())
	}
	raw, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "create_date: 2026-05-06T08:12:13Z") {
		t.Fatalf("create_date not from Deps.Now:\n%s", raw)
	}
	if strings.Contains(string(raw), "api_key") {
		t.Fatalf("flags-only add wrote a key:\n%s", raw)
	}
}
