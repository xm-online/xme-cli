package configcmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

func run(t *testing.T, status int, delay, timeout time.Duration, f output.Format) (string, string, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-r.Context().Done():
				return
			}
		}
		w.WriteHeader(status)
	}))
	defer srv.Close()
	var out, errOut bytes.Buffer
	deps := Deps{Streams: output.Streams{Out: &out, ErrOut: &errOut}, HTTPClient: srv.Client(), Timeout: timeout}
	env := config.Environment{Identity: config.Identity{Address: srv.URL}, APIKey: "k1"}
	err := runRefresh(context.Background(), deps, env, options{Format: f})
	return out.String(), errOut.String(), err
}

func TestRunRefreshTable(t *testing.T) {
	out, errOut, err := run(t, 200, 0, 0, output.FormatTable)
	if err != nil {
		t.Fatal(err)
	}
	if out != "DONE\n" || errOut != "In Progress...\n" {
		t.Errorf("stdout %q stderr %q", out, errOut)
	}
}

func TestRunRefreshJSON(t *testing.T) {
	out, errOut, err := run(t, 200, 0, 0, output.FormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	want := map[string]any{"status": "done", "warnings": []any{}}
	if !reflect.DeepEqual(got, want) || errOut != "" {
		t.Errorf("got %v stderr %q", got, errOut)
	}
}

func TestRunRefreshErrors(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		delay    time.Duration
		timeout  time.Duration
		wantExit int
		wantMsg  string
	}{
		{name: "403", status: 403, wantExit: 3},
		{name: "401", status: 401, wantExit: 3},
		{name: "404", status: 404, wantExit: 4},
		{name: "500", status: 500, wantExit: 1},
		{name: "timeout", status: 200, delay: 500 * time.Millisecond, timeout: 50 * time.Millisecond,
			wantExit: 1, wantMsg: "refresh timed out after 50ms"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _, err := run(t, tt.status, tt.delay, tt.timeout, output.FormatJSON)
			if err == nil {
				t.Fatal("want error")
			}
			if got := clierr.ExitCode(err); got != tt.wantExit {
				t.Errorf("exit = %d, want %d (%v)", got, tt.wantExit, err)
			}
			if tt.wantMsg != "" && !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("err = %v, want %q", err, tt.wantMsg)
			}
			if out != "" {
				t.Errorf("stdout %q, want empty", out)
			}
		})
	}
}

func TestFormatTimeout(t *testing.T) {
	for d, want := range map[time.Duration]string{60 * time.Second: "60s", 90 * time.Second: "90s", 50 * time.Millisecond: "50ms"} {
		if got := formatTimeout(d); got != want {
			t.Errorf("formatTimeout(%v) = %q, want %q", d, got, want)
		}
	}
}
