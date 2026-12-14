package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/api"
)

type profileInfoFunc func(context.Context, *http.Client, string, string) (api.ProfileInfo, error)

func TestProfileInfo(t *testing.T) {
	services := []struct {
		name   string
		fn     profileInfoFunc
		prefix string
	}{
		{"uaa", api.UAAProfileInfo, "/uaa"},
		{"config", api.ConfigProfileInfo, "/config"},
	}
	cases := []struct {
		name         string
		status       int
		contentType  string
		body         string
		trailing     bool
		closed       bool
		wantProfiles []string
		wantCode     int
		wantErr      string // substring; "" means no error
	}{
		{name: "ok", status: 200, contentType: "application/json", body: `{"activeProfiles":["prod","swagger"]}`, wantProfiles: []string{"prod", "swagger"}, wantCode: 200},
		{name: "trailing slash base url", status: 200, contentType: "application/json", body: `{"activeProfiles":["prod"]}`, trailing: true, wantProfiles: []string{"prod"}, wantCode: 200},
		{name: "unauthorized", status: 401, contentType: "application/json", body: `{"error":"Unauthorized"}`, wantCode: 401, wantErr: "HTTP 401"},
		{name: "server error", status: 500, contentType: "text/plain", body: `boom`, wantCode: 500, wantErr: "HTTP 500"},
		{name: "invalid json body", status: 200, contentType: "application/json", body: `not json`, wantCode: 200, wantErr: "decode"},
		{name: "non-json content type", status: 200, contentType: "text/html", body: `<html>`, wantCode: 200, wantErr: "decode"},
		{name: "no content type", status: 200, contentType: "", body: `{"activeProfiles":["prod"]}`, wantProfiles: []string{"prod"}, wantCode: 200},
		{name: "empty json body", status: 200, contentType: "application/json", body: ``, wantCode: 200, wantErr: "decode"},
		{name: "unreachable", closed: true, wantCode: 0, wantErr: "profile-info"},
	}
	for _, svc := range services {
		for _, tc := range cases {
			t.Run(svc.name+"/"+tc.name, func(t *testing.T) {
				var gotPath, gotKey string
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					gotPath, gotKey = r.URL.Path, r.Header.Get("X-Api-Key")
					if tc.contentType != "" {
						w.Header().Set("Content-Type", tc.contentType)
					} else {
						w.Header()["Content-Type"] = nil // suppress sniffing
					}
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(tc.body))
				}))
				defer srv.Close()
				base := srv.URL
				if tc.trailing {
					base += "/"
				}
				if tc.closed {
					srv.Close()
				}

				got, err := svc.fn(context.Background(), srv.Client(), base, "k1")

				if tc.wantErr == "" {
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
				} else if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want containing %q", err, tc.wantErr)
				}
				if got.HTTPCode != tc.wantCode {
					t.Errorf("HTTPCode = %d, want %d", got.HTTPCode, tc.wantCode)
				}
				if !slices.Equal(got.ActiveProfiles, tc.wantProfiles) {
					t.Errorf("ActiveProfiles = %v, want %v", got.ActiveProfiles, tc.wantProfiles)
				}
				if !tc.closed {
					if want := svc.prefix + "/api/profile-info"; gotPath != want {
						t.Errorf("path = %q, want %q", gotPath, want)
					}
					if gotKey != "k1" {
						t.Errorf("X-Api-Key = %q, want k1", gotKey)
					}
				}
			})
		}
	}
}
