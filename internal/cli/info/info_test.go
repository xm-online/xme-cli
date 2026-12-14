package info

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/cli/envkey"
	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/output"
)

type reply struct {
	status int
	body   string
}

func fakeServer(t *testing.T, uaa, cfg reply) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rep := map[string]reply{"/uaa/api/profile-info": uaa, "/config/api/profile-info": cfg}[r.URL.Path]
		if rep.status == 0 {
			rep.status = http.StatusNotFound
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rep.status)
		_, _ = w.Write([]byte(rep.body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

var (
	uaaOK = reply{200, `{"activeProfiles":["prod","swagger","no-liquibase"]}`}
	cfgOK = reply{200, `{"activeProfiles":["prod","swagger"]}`}
	r401  = reply{401, `{"error":"Unauthorized"}`}
	r500  = reply{500, `{}`}
)

func run(t *testing.T, srv *httptest.Server, closed bool, f output.Format) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	deps := Deps{Streams: output.Streams{Out: &out, ErrOut: &errOut}, HTTPClient: srv.Client()}
	if closed {
		srv.Close()
	}
	env := config.Environment{Identity: config.Identity{Address: srv.URL}, APIKey: "k1"}
	err := runInfo(context.Background(), deps, env, options{Format: f})
	return out.String(), err
}

func TestRunInfoTable(t *testing.T) {
	cases := []struct {
		name       string
		uaa, cfg   reply
		closed     bool
		wantOut    string
		wantExit   int
		wantReason string
		wantMsg    []string
		exact      bool // compare byte for byte; otherwise runs of spaces are collapsed
	}{
		{
			name: "both ok", uaa: uaaOK, cfg: cfgOK, exact: true,
			wantOut: "SERVICE  ACTIVE-PROFILES                  VERSION  HTTP-CODE\n" +
				"UAA      \"prod\",\"swagger\",\"no-liquibase\"  TODO     200\n" +
				"CONFIG   \"prod\",\"swagger\"                 TODO     200\n",
		},
		{
			name: "uaa unauthorized", uaa: r401, cfg: cfgOK,
			wantOut: "SERVICE  ACTIVE-PROFILES    VERSION  HTTP-CODE\n" +
				"UAA                                 401\n" +
				"CONFIG   \"prod\",\"swagger\"  TODO     200\n",
			wantExit: 3, wantReason: envkey.ReasonRejected, wantMsg: []string{"UAA: ", "HTTP 401"},
		},
		{
			name: "auth wins over server error", uaa: r401, cfg: r500,
			wantOut: "SERVICE  ACTIVE-PROFILES  VERSION  HTTP-CODE\n" +
				"UAA                               401\n" +
				"CONFIG                            500\n",
			wantExit: 3, wantReason: envkey.ReasonRejected, wantMsg: []string{"UAA: ", "CONFIG: ", "HTTP 500"},
		},
		{
			name: "server error only", uaa: uaaOK, cfg: r500,
			wantOut: "SERVICE  ACTIVE-PROFILES                  VERSION  HTTP-CODE\n" +
				"UAA      \"prod\",\"swagger\",\"no-liquibase\"  TODO     200\n" +
				"CONFIG                                            500\n",
			wantExit: 1, wantMsg: []string{"CONFIG: ", "HTTP 500"},
		},
		{
			name: "unreachable", closed: true,
			wantOut: "SERVICE  ACTIVE-PROFILES  VERSION  HTTP-CODE\n" +
				"UAA                               -\n" +
				"CONFIG                            -\n",
			wantExit: 1, wantMsg: []string{"UAA: ", "CONFIG: "},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := run(t, fakeServer(t, tc.uaa, tc.cfg), tc.closed, output.FormatTable)
			if tc.exact && out != tc.wantOut || !tc.exact && squash(out) != squash(tc.wantOut) {
				t.Errorf("stdout:\n%s\nwant:\n%s", out, tc.wantOut)
			}
			if got := clierr.ExitCode(err); got != tc.wantExit {
				t.Errorf("exit = %d, want %d (err %v)", got, tc.wantExit, err)
			}
			if got := clierr.Reason(err); got != tc.wantReason {
				t.Errorf("reason = %q, want %q", got, tc.wantReason)
			}
			for _, m := range tc.wantMsg {
				if err == nil || !strings.Contains(err.Error(), m) {
					t.Errorf("error %v missing %q", err, m)
				}
			}
		})
	}
}

func TestRunInfoJSON(t *testing.T) {
	srv := fakeServer(t, reply{200, `{"activeProfiles":["prod"]}`}, r401)
	out, err := run(t, srv, false, output.FormatJSON)
	if clierr.ExitCode(err) != 3 {
		t.Fatalf("exit = %d, want 3", clierr.ExitCode(err))
	}
	want := `{"services":[{"service":"uaa","active_profiles":["prod"],"version":null,"http_code":200,"error":null},` +
		`{"service":"config","active_profiles":[],"version":null,"http_code":401,"error":"config profile-info: HTTP 401"}],"warnings":[]}`
	assertJSON(t, out, want)
}

func TestRunInfoJSONUnreachable(t *testing.T) {
	out, _ := run(t, fakeServer(t, uaaOK, cfgOK), true, output.FormatJSON)
	var got resultJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	for _, r := range got.Services {
		if r.HTTPCode != nil || len(r.ActiveProfiles) != 0 || r.Error == nil || !strings.Contains(*r.Error, "profile-info") {
			t.Errorf("row %+v: want no code, no profiles, an error", r)
		}
	}
}

func TestRunInfoJSONBadBodyHasError(t *testing.T) {
	out, err := run(t, fakeServer(t, reply{200, `not json`}, cfgOK), false, output.FormatJSON)
	if clierr.ExitCode(err) != 1 {
		t.Fatalf("exit = %d, want 1", clierr.ExitCode(err))
	}
	var got resultJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if u := got.Services[0]; u.Error == nil || *u.HTTPCode != 200 {
		t.Errorf("uaa row %+v: want http_code 200 and an error", u)
	}
	if c := got.Services[1]; c.Error != nil {
		t.Errorf("config row error = %q, want null", *c.Error)
	}
}

var spaces = regexp.MustCompile(` +`)

func squash(s string) string { return spaces.ReplaceAllString(s, " ") }

func assertJSON(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, got)
	}
	_ = json.Unmarshal([]byte(want), &w)
	if !reflect.DeepEqual(g, w) {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}
