package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xme-digital/xme-cli/internal/api"
)

const featuresBody = `[ {
  "feature" : { "key" : "function_mng", "version" : "v1", "params" : { "createDate" : 1782221263405 } },
  "featureSpec" : { "featureDefinition" : { "key" : "function_mng", "version" : "v1",
    "metadata" : { "name" : "Function Management", "description" : "UI for crud operations", "img" : null, "icon" : "send" },
    "allowedToOverride" : [ "x.yml" ], "paramSpec" : null } }
}, {
  "feature" : { "key" : "public_ui_admin_pages", "version" : "v1", "params" : null },
  "featureSpec" : { "featureDefinition" : { "key" : "public_ui_admin_pages", "version" : "v1",
    "metadata" : { "name" : "Admin pages", "description" : "User management" } } }
}, {
  "feature" : { "key" : "no_spec", "version" : "v2", "params" : { "createDate" : "1782221263405" } }
}, {
  "feature" : { "key" : "odd_date", "version" : "v1", "params" : { "createDate" : "yesterday" } }
} ]`

func ts(ms int64) *time.Time { t := time.UnixMilli(ms).UTC(); return &t }

func TestConfigFeatures(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		body     string
		closed   bool
		want     []api.Feature
		wantCode int
		wantErr  string
	}{
		{
			name: "ok", status: 200, body: featuresBody, wantCode: 200,
			want: []api.Feature{
				{Key: "function_mng", Version: "v1", Name: "Function Management", Description: "UI for crud operations", CreateDate: ts(1782221263405)},
				{Key: "public_ui_admin_pages", Version: "v1", Name: "Admin pages", Description: "User management"},
				{Key: "no_spec", Version: "v2", CreateDate: ts(1782221263405)},
				{Key: "odd_date", Version: "v1"},
			},
		},
		{name: "empty list", status: 200, body: `[]`, wantCode: 200, want: []api.Feature{}},
		{name: "forbidden", status: 403, body: `{}`, wantCode: 403, wantErr: "HTTP 403"},
		{name: "bad body", status: 200, body: `{"not":"a list"}`, wantCode: 200, wantErr: "decode"},
		{name: "unreachable", closed: true, wantErr: "features"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath, gotKey string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath, gotKey = r.URL.Path, r.Header.Get("X-Api-Key")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			if tc.closed {
				srv.Close()
			}

			got, code, err := api.ConfigFeatures(context.Background(), srv.Client(), srv.URL+"/", "k1")

			if tc.wantErr == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("error = %v, want containing %q", err, tc.wantErr)
			}
			if code != tc.wantCode {
				t.Errorf("code = %d, want %d", code, tc.wantCode)
			}
			if tc.wantErr == "" && !reflect.DeepEqual(got, tc.want) {
				t.Errorf("features =\n%+v\nwant\n%+v", got, tc.want)
			}
			if !tc.closed && (gotPath != "/config/api/features" || gotKey != "k1") {
				t.Errorf("request path=%q key=%q", gotPath, gotKey)
			}
		})
	}
}
