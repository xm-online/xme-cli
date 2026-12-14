package api

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	configgen "github.com/xme-digital/xme-cli/internal/api/gen/config"
)

// Feature is one tenant feature from GET /config/api/features.
type Feature struct {
	Key         string
	Version     string
	Name        string
	Description string
	CreateDate  *time.Time // from params.createDate (epoch ms); nil when missing or not numeric
}

// ConfigFeatures calls GET {baseURL}/config/api/features with the API key. It returns the
// features, the HTTP code (0 when no response arrived) and an error for transport failures,
// non-2xx answers and undecodable bodies.
func ConfigFeatures(ctx context.Context, hc *http.Client, baseURL, apiKey string) ([]Feature, int, error) {
	c, err := configgen.NewClient(serviceURL(baseURL, Services["config"]), configgen.WithHTTPClient(hc))
	if err != nil {
		return nil, 0, fmt.Errorf("config features: %w", err)
	}
	resp, err := c.GetTenantFeatures(ctx, withAPIKey(apiKey)) //nolint:bodyclose // closed in readJSON
	var raw []configgen.FeatureResponse
	code, err := readJSON("config features", resp, err, &raw)
	if err != nil {
		return nil, code, err
	}
	out := make([]Feature, 0, len(raw))
	for _, r := range raw {
		out = append(out, toFeature(r))
	}
	return out, code, nil
}

func toFeature(r configgen.FeatureResponse) Feature {
	var f Feature
	if t := r.Feature; t != nil {
		f.Key, f.Version = deref(t.Key), deref(t.Version)
		if t.Params != nil {
			f.CreateDate = epochMillis((*t.Params)["createDate"])
		}
	}
	if s := r.FeatureSpec; s != nil && s.FeatureDefinition != nil && s.FeatureDefinition.Metadata != nil {
		m := s.FeatureDefinition.Metadata
		f.Name, f.Description = deref(m.Name), deref(m.Description)
	}
	return f
}

// epochMillis reads a JSON number or numeric string of epoch milliseconds.
func epochMillis(v any) *time.Time {
	var ms int64
	switch x := v.(type) {
	case float64:
		ms = int64(x)
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		if err != nil {
			return nil
		}
		ms = n
	default:
		return nil
	}
	t := time.UnixMilli(ms).UTC()
	return &t
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
