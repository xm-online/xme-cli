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

// readProfileInfo decodes the response itself (not via the generated ClientWithResponses) so the
// status code survives an undecodable body.
func readProfileInfo(service string, resp *http.Response, err error) (ProfileInfo, error) {
	if err != nil {
		return ProfileInfo{}, fmt.Errorf("%s profile-info: %w", service, err)
	}
	defer func() { _ = resp.Body.Close() }()
	out := ProfileInfo{HTTPCode: resp.StatusCode}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return out, fmt.Errorf("%s profile-info: HTTP %d", service, resp.StatusCode)
	}
	// A missing Content-Type is tolerated; an explicit non-JSON one is not.
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		if mt, _, _ := mime.ParseMediaType(ct); !strings.Contains(mt, "json") {
			return out, fmt.Errorf("%s profile-info: decode: unexpected content type %q", service, mt)
		}
	}
	var vm uaagen.ProfileInfoVM
	if err := json.NewDecoder(resp.Body).Decode(&vm); err != nil {
		return out, fmt.Errorf("%s profile-info: decode: %w", service, err)
	}
	if vm.ActiveProfiles != nil {
		out.ActiveProfiles = *vm.ActiveProfiles
	}
	return out, nil
}
