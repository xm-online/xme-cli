# `xme config refresh` design

## Intent

Reload tenant config on an environment after config changes. Run manually by engineers.

## Goals / non-goals

- Goal: one command that calls `POST /config/api/profile/refresh` and reports the result.
- Non-goal: confirmation, `--dry-run` (not destructive), configurable timeout, async polling.

## Approaches

- **New `config` group with `refresh` subcommand (picked):** matches requested usage, leaves room for further tenant-config commands.
- Under `profile`: rejected, confuses local profiles with the remote tenant.
- Top-level `xme refresh`: rejected, does not match requested usage.

## Design

- Usage: `xme config refresh`, `xme config refresh --profile dev`, `xme config refresh --base-url https://... --api-key ...`.
- Package `internal/cli/config/` (`NewCmd(deps)`), added in `root.go`. Target via `cli.ResolveTarget` (`Deps.Target`), key via `envkey.Require`.
- Request: `POST /config/api/profile/refresh`, body `{}`, same API key auth as `features`.
- Endpoint added to `api/config/openapi.yaml` with `x-xme-commands: [config refresh]`; `make generate`; wrapper in `internal/api/`.
- Timeout: 60 s, command constant.
- Table mode: `In Progress...` to stderr before the call, `DONE` to stdout on HTTP 200.
- JSON mode: no progress line; stdout `{"status":"done","warnings":[]}`.
- Errors: existing mapping (401/403 → exit 3 `auth.key_rejected`, 404 → exit 4, other → exit 1). Timeout → message "refresh timed out after 60s".
- WireMock: stub `POST /config/api/profile/refresh` in `wiremock/mappings/` returning 200 for valid test keys, 401 otherwise, consistent with existing stubs.
- Tests: httptest unit test for the wrapper; txtar scripts for success, auth failure, server error, JSON mode. README entry.

## Left to the builder

Exact wording of the timeout error and reason code (builder's call, consistent with `errmap.go`).
