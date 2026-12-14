package features

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/cli/envkey"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

// Unsorted on purpose: the command sorts by key.
const body = `[
 {"feature":{"key":"public_ui_admin_pages","version":"v1","params":null},
  "featureSpec":{"featureDefinition":{"metadata":{"name":"Administration pages for public ui","description":"User management, client management + key management, maintenance page"}}}},
 {"feature":{"key":"function_mng","version":"v1","params":{"createDate":1782221263405}},
  "featureSpec":{"featureDefinition":{"metadata":{"name":"Function Management","description":"UI for crud operations with function declarations"}}}}
]`

func run(t *testing.T, status int, respBody string, closed bool, f output.Format) (string, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respBody))
	}))
	defer srv.Close()
	if closed {
		srv.Close()
	}
	var out, errOut bytes.Buffer
	deps := Deps{Streams: output.Streams{Out: &out, ErrOut: &errOut}, HTTPClient: srv.Client()}
	env := config.Environment{Identity: config.Identity{Address: srv.URL}, APIKey: "k1"}
	err := runFeatures(context.Background(), deps, env, options{Format: f})
	return out.String(), err
}

func TestRunFeaturesTable(t *testing.T) {
	out, err := run(t, 200, body, false, output.FormatTable)
	if err != nil {
		t.Fatal(err)
	}
	want := "KEY                    NAME                                VERSION  CREATE_DATE           DESCRIPTION\n" +
		"function_mng           Function Management                 v1       2026-06-23T13:27:43Z  UI for crud operations with function declarations\n" +
		"public_ui_admin_pages  Administration pages for public ui  v1                             User management, client management + key management, maintenance page\n"
	if out != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", out, want)
	}
}

func TestRunFeaturesEmpty(t *testing.T) {
	out, err := run(t, 200, `[]`, false, output.FormatTable)
	if err != nil {
		t.Fatal(err)
	}
	if want := "KEY  NAME  VERSION  CREATE_DATE  DESCRIPTION\n"; out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestRunFeaturesJSON(t *testing.T) {
	out, err := run(t, 200, body, false, output.FormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"features":[
	 {"key":"function_mng","name":"Function Management","version":"v1","create_date":"2026-06-23T13:27:43Z","description":"UI for crud operations with function declarations"},
	 {"key":"public_ui_admin_pages","name":"Administration pages for public ui","version":"v1","create_date":null,"description":"User management, client management + key management, maintenance page"}
	],"warnings":[]}`
	var g, w any
	if err := json.Unmarshal([]byte(out), &g); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	_ = json.Unmarshal([]byte(want), &w)
	if !reflect.DeepEqual(g, w) {
		t.Errorf("stdout:\n%s\nwant:\n%s", out, want)
	}
}

func TestRunFeaturesErrors(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		closed     bool
		wantExit   int
		wantReason string
		wantMsg    string
	}{
		{name: "unauthorized", status: 401, body: `{}`, wantExit: 3, wantReason: envkey.ReasonRejected, wantMsg: "HTTP 401"},
		{name: "forbidden", status: 403, body: `{}`, wantExit: 3, wantReason: envkey.ReasonRejected, wantMsg: "HTTP 403"},
		{name: "not found", status: 404, body: `{}`, wantExit: 4, wantMsg: "HTTP 404"},
		{name: "server error", status: 500, body: `{}`, wantExit: 1, wantMsg: "HTTP 500"},
		{name: "bad body", status: 200, body: `{"x":1}`, wantExit: 1, wantMsg: "decode"},
		{name: "unreachable", closed: true, wantExit: 1, wantMsg: "config features"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := run(t, tc.status, tc.body, tc.closed, output.FormatTable)
			if out != "" {
				t.Errorf("stdout = %q, want empty", out)
			}
			if got := clierr.ExitCode(err); got != tc.wantExit {
				t.Errorf("exit = %d, want %d (err %v)", got, tc.wantExit, err)
			}
			if got := clierr.Reason(err); got != tc.wantReason {
				t.Errorf("reason = %q, want %q", got, tc.wantReason)
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error %v missing %q", err, tc.wantMsg)
			}
		})
	}
}
