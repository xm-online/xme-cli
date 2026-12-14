# `xme features` design

Size: small change. Status: approved 2026-12-14.

## Intent

List the features of the target environment: `GET {base}/config/api/features` with `X-Api-Key`.
Scope: only this endpoint for now.

## Approaches

One sensible way: same pattern as `xme info` (trimmed spec → generated client → wrapper → command group).

## Design

- Trimmed `api/config/openapi.yaml`: `GET /api/features` (`getTenantFeatures`, `x-xme-commands: [features]`) with `FeatureResponse`, `TenantFeatures`, `FeatureSpecConfig`, `FeatureDefinition`, `Metadata`.
- Wrapper `api.ConfigFeatures(ctx, hc, baseURL, apiKey) ([]Feature, int, error)`.
- Command: top-level `xme features` in `internal/cli/features/` (can later become a group with this as default action).
- Table sorted by KEY: `KEY NAME VERSION CREATE_DATE DESCRIPTION`. KEY/VERSION from `feature`; NAME/DESCRIPTION from `featureSpec.featureDefinition.metadata` (empty if missing); CREATE_DATE from `feature.params.createDate` epoch ms → RFC 3339 UTC, empty if missing or not numeric; description not truncated; empty list → header only, exit 0.
- JSON: `{"features":[{"key","name","version","create_date":"…Z"|null,"description"}],"warnings":[]}`.
- Errors (nothing on stdout): 401/403 → exit 3 `auth.key_rejected` (constant moved to `envkey`, shared with `info`); 404 → exit 4; other / undecodable → exit 1.
- WireMock: `admin-key` → 200 sample body; `user-a-key`/`user-b-key` → 403; unknown → 401 (existing catch-all).
- Tests: wrapper (httptest, createDate cases), command unit tests, testscript.
