package api

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"strings"

	configgen "github.com/xme-digital/xme-cli/internal/api/gen/config"
	uaagen "github.com/xme-digital/xme-cli/internal/api/gen/uaa"
)

// ProfileInfo is one service's profile-info result.
type ProfileInfo struct {
	ActiveProfiles []string
	HTTPCode       int // 0 when no HTTP response was received
}

// UAAProfileInfo calls GET {baseURL}/uaa/api/profile-info with the API key.
func UAAProfileInfo(ctx context.Context, hc *http.Client, baseURL, apiKey string) (ProfileInfo, error) {
	c, err := uaagen.NewClient(serviceURL(baseURL, Services["uaa"]), uaagen.WithHTTPClient(hc))
	if err != nil {
		return ProfileInfo{}, fmt.Errorf("uaa profile-info: %w", err)
	}
	resp, err := c.GetActiveProfiles(ctx, withAPIKey(apiKey)) //nolint:bodyclose // closed in readProfileInfo
	return readProfileInfo("uaa", resp, err)
}

// ConfigProfileInfo calls GET {baseURL}/config/api/profile-info with the API key.
func ConfigProfileInfo(ctx context.Context, hc *http.Client, baseURL, apiKey string) (ProfileInfo, error) {
	c, err := configgen.NewClient(serviceURL(baseURL, Services["config"]), configgen.WithHTTPClient(hc))
	if err != nil {
		return ProfileInfo{}, fmt.Errorf("config profile-info: %w", err)
	}
	resp, err := c.GetActiveProfiles(ctx, withAPIKey(apiKey)) //nolint:bodyclose // closed in readProfileInfo
	return readProfileInfo("config", resp, err)
}

func serviceURL(baseURL, prefix string) string {
	return strings.TrimRight(baseURL, "/") + prefix
}

func withAPIKey(key string) func(context.Context, *http.Request) error {
	return func(_ context.Context, r *http.Request) error {
		r.Header.Set("X-Api-Key", key)
		return nil
	}
}

// readProfileInfo turns a profile-info response into a ProfileInfo.
func readProfileInfo(service string, resp *http.Response, err error) (ProfileInfo, error) {
	var vm uaagen.ProfileInfoVM
	code, err := readJSON(service+" profile-info", resp, err, &vm)
	out := ProfileInfo{HTTPCode: code}
	if err == nil && vm.ActiveProfiles != nil {
		out.ActiveProfiles = *vm.ActiveProfiles
	}
	return out, err
}

// readJSON decodes a JSON response into dst itself (not via the generated ClientWithResponses)
// so the status code survives an undecodable body. It closes the body and returns the HTTP code
// (0 when no response arrived). op prefixes every error.
func readJSON(op string, resp *http.Response, err error, dst any) (int, error) {
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer func() { _ = resp.Body.Close() }()
	code := resp.StatusCode
	if code < 200 || code > 299 {
		return code, fmt.Errorf("%s: HTTP %d", op, code)
	}
	// A missing Content-Type is tolerated; an explicit non-JSON one is not.
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		if mt, _, _ := mime.ParseMediaType(ct); !strings.Contains(mt, "json") {
			return code, fmt.Errorf("%s: decode: unexpected content type %q", op, mt)
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return code, fmt.Errorf("%s: decode: %w", op, err)
	}
	return code, nil
}
