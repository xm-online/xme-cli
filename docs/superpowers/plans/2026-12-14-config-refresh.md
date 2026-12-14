# `xme config refresh` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `xme config refresh`, which calls `POST /config/api/profile/refresh` to reload tenant config and reports DONE or an error.

**Architecture:** New endpoint in the trimmed config spec → generated client → `api.ConfigRefresh` wrapper → new command group `internal/cli/configcmd` (`config` parent, `refresh` child), wired in `root.go` like `features`. WireMock stubs for manual runs.

**Tech Stack:** Go, cobra, oapi-codegen, testscript, WireMock.

**Spec:** `docs/superpowers/specs/2026-12-14-config-refresh-design.md`

## Global Constraints

- Request: `POST /config/api/profile/refresh`, body `{}`, header `X-Api-Key`.
- Timeout 60 s, applied with `context.WithTimeout` (not via `http.Client.Timeout`, since root injects `deps.HTTPClient` in tests).
- Table: `In Progress...` to stderr before the call, `DONE` to stdout on 2xx.
- JSON: no progress line; stdout `{"status":"done","warnings":[]}`.
- Errors: 401/403 → `clierr.Auth` + `envkey.ReasonRejected` (exit 3), 404 → `clierr.NotFound` (exit 4), else untyped (exit 1). Timeout message: `refresh timed out after 60s`.
- No confirmation, no `--dry-run`.
- Generated files never hand-edited; commit them.
- Package dir `internal/cli/configcmd` (plan's call: package name `config` would clash with imported `internal/config`).

## Review Focus

- Server returns 200 with empty or non-JSON body: must be DONE, wrapper must not decode the body. Test in Task 1.
- Server slower than 60 s: must print the timeout message, exit 1. Test in Task 2 (short timeout injected via `Deps.Timeout`).
- JSON mode on failure: nothing on stdout, no `In Progress...` anywhere. Test in Task 3.
- Key leakage in errors: `keyleak` check in txtar. Task 3.
- `xme config` without subcommand: prints help, exit 0 (cobra default). No test, cobra behaviour.

---

### Task 1: Endpoint + API wrapper

**Files:**
- Modify: `api/config/openapi.yaml` (add path)
- Regenerate: `internal/api/gen/config/*`, `api/ENDPOINTS.md` (`make generate`)
- Create: `internal/api/refresh.go`
- Test: `internal/api/refresh_test.go`

**Interfaces:**
- Produces: `func ConfigRefresh(ctx context.Context, hc *http.Client, baseURL, apiKey string) (int, error)`: returns HTTP code (0 when no response) and error for transport failure or non-2xx. Error prefix `config refresh`.

- [ ] **Step 1:** Add to `api/config/openapi.yaml`:

```yaml
  /api/profile/refresh:
    post:
      operationId: refreshProfile
      x-xme-commands: [config refresh]
      responses:
        "200": { description: OK }
        "401": { description: Unauthorized }
        "403": { description: Forbidden }
        "404": { description: Not Found }
```
No request body in the spec; the wrapper sends `{}` itself via a request editor (set body + `Content-Type: application/json`), or use a `requestBody` with an empty object schema if oapi-codegen generates a cleaner `RefreshProfileWithBody`. Either is fine; body on the wire must be `{}`.

- [ ] **Step 2:** `make generate`, then `make build`. Expected: builds, `api/ENDPOINTS.md` lists `POST /config/api/profile/refresh` → `config refresh`.

- [ ] **Step 3: Failing test** `TestConfigRefresh` (table-driven, httptest server asserting method `POST`, path `/config/api/profile/refresh`, `X-Api-Key` = key, body `{}`):
  - 200 empty body → code 200, err nil
  - 200 `text/plain` body `ok` → code 200, err nil
  - 401 → code 401, err contains `config refresh: HTTP 401`
  - 500 → code 500, err non-nil
  - closed server → code 0, err non-nil

- [ ] **Step 4:** `go test ./internal/api/ -run TestConfigRefresh` → FAIL (undefined).

- [ ] **Step 5:** Implement `ConfigRefresh` in `internal/api/refresh.go`, following `ConfigFeatures` (`serviceURL`, `withAPIKey`), but only check status and drain/close the body, no decode.

- [ ] **Step 6:** Test passes; `make generate-check` clean.

- [ ] **Step 7: Commit** `feat(api): Add config refresh endpoint`

### Task 2: `config refresh` command

**Files:**
- Create: `internal/cli/configcmd/configcmd.go`
- Test: `internal/cli/configcmd/configcmd_test.go`
- Modify: `internal/cli/root.go` (add after `features`)

**Interfaces:**
- Consumes: `api.ConfigRefresh` (Task 1).
- Produces:
  - `type Deps struct { Streams output.Streams; Target func(*cobra.Command) (config.Environment, error); HTTPClient *http.Client; Timeout time.Duration }` (`Timeout` 0 → `refreshTimeout = 60 * time.Second`)
  - `func NewCmd(deps Deps) *cobra.Command`: `Use: "config"`, `Short: "Manage the environment's tenant config"`, child `refresh` (`Short: "Reload the tenant config"`, `cobra.NoArgs`).
  - `func runRefresh(ctx context.Context, deps Deps, env config.Environment, opts options) error`, `options{Format output.Format}`.
  - Copy `mapError` from features (same semantics); on `errors.Is(err, context.DeadlineExceeded)` return `fmt.Errorf("refresh timed out after %s: %w", timeout, err)`.

- [ ] **Step 1: Failing tests** `TestRunRefresh` (httptest server, fake env with address + key):
  - 200, table → stdout `DONE\n`, stderr `In Progress...\n`
  - 200, json → stdout decodes to `{"status":"done","warnings":[]}`, stderr empty
  - 403 → `clierr.ExitCode(err) == 3`, stdout empty
  - 404 → exit code 4
  - handler sleeps 200 ms, `Deps.Timeout = 50ms` → err message contains `refresh timed out after 50ms`, exit code 1

- [ ] **Step 2:** `go test ./internal/cli/configcmd/` → FAIL.

- [ ] **Step 3:** Implement `configcmd.go`; wire in `root.go` the same way as `features.NewCmd` (Target → `ResolveTarget`, `HTTPClient: deps.HTTPClient`).

- [ ] **Step 4:** `make test` passes, `make lint` clean.

- [ ] **Step 5: Commit** `feat(cli): Add xme config refresh command`

### Task 3: End-to-end script, WireMock, docs

**Files:**
- Modify: `internal/cli/cli_test.go` (`setupFakeXME` bodies: add `"/config/api/profile/refresh": "{}"`)
- Create: `internal/cli/testdata/script/config_refresh.txtar`
- Create: `wiremock/mappings/config-refresh-admin.json` (POST, `X-Api-Key` = `admin-key` → 200 `{}`)
- Create: `wiremock/mappings/config-refresh-forbidden.json` (POST, `user-a-key|user-b-key` → 403, body like `config-features-forbidden.json`, `path` `/api/profile/refresh`)
- Modify: `README.md` (usage examples, output/exit-code paragraph, command table row, WireMock endpoint list), `docs/roadmap.md` (mark shipped)

Unknown keys are already covered by `config-unauthorized.json`.

- [ ] **Step 1:** Write `config_refresh.txtar`:
  - good key, table: `stdout '^DONE$'`, `stderr 'In Progress'`, `keyleak $FAKE_GOOD_KEY`
  - good key, `-o json`: `stdout '"status": "done"'`, `stdout '"warnings": \[\]'`, `! stderr 'In Progress'`
  - rejected key, `-o json`: `! exec`, `! stdout .`, `stderr '"reason": "auth.key_rejected"'`, `keyleak`
  - saved profile `fake` + `XME_API_KEY`, `exec xme config refresh --profile fake` → `stdout '^DONE$'`

- [ ] **Step 2:** `go test ./internal/cli/ -run TestScript/config_refresh` → passes after the fake-server body is added (fails before).

- [ ] **Step 3:** Add the WireMock mappings; manual smoke check: `docker compose -f wiremock/docker-compose.yml up -d`, `XME_API_KEY=admin-key bin/xme --base-url http://localhost:9090 config refresh` → `DONE`; with `user-a-key` → exit 3.

- [ ] **Step 4:** Update README and roadmap.

- [ ] **Step 5:** `make test && make lint && make generate-check` all clean.

- [ ] **Step 6: Commit** `feat(cli): Add config refresh script test, WireMock stubs and docs`
