package api

import (
	"context"
	"fmt"
	"io"
	"net/http"

	configgen "github.com/xme-digital/xme-cli/internal/api/gen/config"
)

// ConfigRefresh calls POST {baseURL}/config/api/profile/refresh with an empty JSON object and
// the API key, reloading the tenant config. It returns the HTTP code (0 when no response
// arrived) and an error for transport failures and non-2xx answers. The body is ignored.
func ConfigRefresh(ctx context.Context, hc *http.Client, baseURL, apiKey string) (int, error) {
	const op = "config refresh"
	c, err := configgen.NewClient(serviceURL(baseURL, Services["config"]), configgen.WithHTTPClient(hc))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	resp, err := c.RefreshProfile(ctx, configgen.RefreshProfileJSONRequestBody{}, withAPIKey(apiKey))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	if code := resp.StatusCode; code < 200 || code > 299 {
		return code, fmt.Errorf("%s: HTTP %d", op, code)
	}
	return resp.StatusCode, nil
}
