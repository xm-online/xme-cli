package api_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/api"
)

func TestConfigRefresh(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		ctype    string
		body     string
		closed   bool
		wantCode int
		wantErr  string
	}{
		{name: "200 empty body", status: 200, wantCode: 200},
		{name: "200 plain body", status: 200, ctype: "text/plain", body: "ok", wantCode: 200},
		{name: "401", status: 401, wantCode: 401, wantErr: "config refresh: HTTP 401"},
		{name: "500", status: 500, wantCode: 500, wantErr: "HTTP 500"},
		{name: "no server", closed: true, wantCode: 0, wantErr: "config refresh"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				if r.Method != http.MethodPost || r.URL.Path != "/config/api/profile/refresh" ||
					r.Header.Get("X-Api-Key") != "k" || strings.TrimSpace(string(b)) != "{}" {
					t.Errorf("unexpected request: %s %s key=%q body=%q", r.Method, r.URL.Path, r.Header.Get("X-Api-Key"), b)
				}
				if tt.ctype != "" {
					w.Header().Set("Content-Type", tt.ctype)
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			if tt.closed {
				srv.Close()
			} else {
				defer srv.Close()
			}
			code, err := api.ConfigRefresh(context.Background(), srv.Client(), srv.URL, "k")
			if code != tt.wantCode {
				t.Errorf("code = %d, want %d", code, tt.wantCode)
			}
			switch {
			case tt.wantErr == "" && err != nil:
				t.Errorf("err = %v, want nil", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)):
				t.Errorf("err = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}
