---
status: current
mode: current   # current (brownfield scan) | greenfield-bootstrap (target foundation)
updated_at: "2026-12-18"
reflects_commit: "dd7d6fe"
# machine-readable keys — filled by survey from the decided foundation; "" = unknown, NEVER guessed.
# implement's command-detection cascade reads test_cmd/lint_cmd right after the settings override.
language: "go 1.27"
build_cmd: "go build ./..."
test_cmd: "go test ./..."
lint_cmd: "golangci-lint run"
migration_tool: ""           # no datastore
frontend: ""                 # CLI, no frontend
---

# Architecture map — xme-cli

> **Map of what exists** as of `v0.0.6`. Read by specify / design / implement. No hand-maintained
> architecture doc exists; this map is the reference. Planned work (tenant commands) is in
> [roadmap.md](roadmap.md), not here.

## Stack

- Language / runtime: Go 1.27, module `github.com/xme-digital/xme-cli`; repo and releases at `github.com/xm-online/xme-cli` (xme-digital and xm-online are synonyms, no rename) → [ADR-0001](adr/0001-use-go-and-cobra.md)
- Frameworks: Cobra (commands), charmbracelet/huh (prompts, `--interactive` only), oapi-codegen + kin-openapi (API client generation)
- Build / test / lint: `go build ./...` · `go test ./...` · `golangci-lint run` + `go vet ./...` · `go generate ./...` (API clients, endpoint index) · Makefile wraps all of them
- Auth: API key generated in the XME Admin UI, sent as the `X-Api-Key` header on every API call; no passwords, tokens or OAuth grants → [login ADR-0001](features/login/adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md)
- Release: GoReleaser, darwin/linux/windows × amd64/arm64 (`CGO_ENABLED=0`); semver from git tags via `tools/version`, injected with `-ldflags`; `install.sh` (macOS/Linux, checksum-verified) attached to each GitHub release; `xme update` self-updates from the same assets
- CI: GitHub Actions `.github/workflows/ci.yml`: `wip-check` gate, generate-is-clean, build, vet, lint, shellcheck, Linux tests (amd64, arm64), install smoke; macOS tests on `v*` tags and manual runs; release on `v*` tags; docs-only changes skipped

## C4 — containers

```mermaid
C4Container
    title Containers — xme-cli
    Person(engineer, "Engineer", "Runs commands by hand, uses --interactive")
    Person(agent, "AI agent or CI pipeline", "Runs commands flags-only, reads JSON output and exit codes")
    Container(cli, "xme CLI", "Go, Cobra", "Parses commands, resolves environment and API key, calls XME APIs, renders output")
    ContainerDb(cfg, "Local profiles file", "YAML file ~/.xme-cli/config.yaml, 0600", "Saved profiles and their optional stored API keys")
    System_Ext(uaa, "XME UAA", "/uaa/api/profile-info")
    System_Ext(config, "XME Config", "/config/api/profile-info, /features, /profile/refresh")
    System_Ext(gh, "GitHub Releases", "xm-online/xme-cli release assets and checksums.txt")
    Rel(engineer, cli, "runs", "terminal")
    Rel(agent, cli, "runs", "shell, env vars")
    Rel(cli, cfg, "reads and writes")
    Rel(cli, uaa, "reads", "HTTPS, X-Api-Key")
    Rel(cli, config, "reads, refreshes", "HTTPS, X-Api-Key")
    Rel(cli, gh, "xme update", "HTTPS, /releases/latest redirect, no API")
```

## Module inventory

| Module | Path | Layers | Wired at | Responsibility |
|---|---|---|---|---|
| entry point | `cmd/xme/` | main | `cmd/xme/main.go` | Calls `cli.Execute()`, maps the returned error to an exit code via `clierr.ExitCode`; version vars set by `-ldflags` |
| commands | `internal/cli/` | ports (Cobra) | `internal/cli/root.go` (`NewRootCmd`) | Root command, global flags (`--profile`, `--base-url`, `--api-key`, `--output`, `--interactive`, `--no-color`), `version` command, `ResolveTarget` (environment + key resolution), error rendering and key redaction in `Execute` |
| command groups | `internal/cli/{profile,info,features,configcmd,update}/` | ports (Cobra) | `root.go`, each via `NewCmd(Deps)` | `profile` (add, list, show, use, resolve, remove), `info`, `features`, `config refresh`, `update` |
| errors | `internal/cli/clierr/` | ports | returned by every command, mapped in `cmd/xme/main.go` | Typed errors (`Usage`, `Auth`, `NotFound`, `Conflict`) with optional `reason`, exit-code mapping |
| key check | `internal/cli/envkey/` | ports | called by environment-targeting commands | `envkey.Require(env)`: fails with `auth.key_missing` / `auth.key_invalid`; leaf package so groups need not import `internal/cli` |
| config | `internal/config/` | infra | `cli.ResolveTarget` and `profile` commands | Profiles file (versioned format, atomic replace, `0700`/`0600`), environment and key resolution, env overrides |
| api | `internal/api/` | infra | constructed per command from the resolved environment | Wrappers (`profileinfo.go`, `features.go`, `refresh.go`) over generated clients in `internal/api/gen/<service>/`, add `X-Api-Key`, map HTTP codes; `services.go` lists called services (`uaa`, `config`) |
| output | `internal/output/` | ports | used by every command | `table` / `json` printers, error and warning envelopes, key redaction, target rendering |
| prompt | `internal/prompt/` | ports | used only when `--interactive` | huh forms that fill the same options struct as flags; `fake.go` for tests |
| selfupdate | `internal/selfupdate/` | infra | `xme update` (`internal/cli/update/`) | Release lookup via the GitHub `/releases/latest` redirect (no API), checksum-verified download, atomic binary replace; `releasetest/` fakes the releases page for tests |
| API specs | `api/<service>/` | — | `go:generate` directives in `internal/api/generate.go` | Vendored upstream specs (reference) and hand-trimmed `openapi.yaml` used for generation; `api/ENDPOINTS.md` generated index |
| tools | `tools/specconv/`, `tools/endpoints/`, `tools/version/` | — | `go generate`, `make build` | Swagger 2.0 → OpenAPI 3 converter; `api/ENDPOINTS.md` generator; semver build version from git tags |
| install tests | `test/install/` | — | `go test ./test/install/` | `install.sh` behaviour tests |
| integration tests | `test/integration/` | — | build tag `integration` | Opt-in tests against a real environment; empty until the first feature needs it |
| API mocks | `wiremock/` | — | `docker compose` (manual) | WireMock stubs of config/uaa endpoints on `localhost:9090` for manual CLI runs; not used by `go test` |

## Conventions (cited — the rules a new feature must match)

- **Module wiring / registration:** each command group is a sub-package of `internal/cli/` exposing `NewCmd(deps) *cobra.Command`; `root.go` adds it. Dependencies (streams, config, clock `Now`, `HTTPClient`, `Target` resolver) are passed in `Deps`, no package globals → [ADR-0002](adr/0002-internal-package-layout.md)
- **Environment and key resolution:** environment-targeting commands get the environment only through `Target` (wired to `cli.ResolveTarget`) and the key through `envkey.Require(env)`; no command group resolves profiles, addresses, keys or env vars itself
- **Input modes:** every command defines one options struct filled by flags; `--interactive` runs prompts that fill the same struct, then the same `run<Cmd>(deps, opts)` executes. Without `--interactive`, missing required input fails with exit code 2 → [ADR-0002](adr/0002-internal-package-layout.md)
- **Error handling:** errors wrapped with `%w`; typed errors map to exit codes: 0 ok, 1 general, 2 usage, 3 auth, 4 not found, 5 conflict or precondition. Errors print to stderr; with `--output json` they print as `{"error":{"code","reason","message"}}` (`reason` optional); warnings go to stderr in table mode and to the `warnings` array of the stdout envelope with JSON; known keys are redacted from every error and warning → [ADR-0002](adr/0002-internal-package-layout.md)
- **Destructive commands:** require confirmation under `--interactive`, `--yes` otherwise, and support `--dry-run` (precedent: `profile remove`)
- **Output:** `--output table|json`, table by default, data to stdout only → [ADR-0002](adr/0002-internal-package-layout.md)
- **IDs:** the CLI generates no IDs; tenants will be addressed by their tenant key
- **Persistence / local state:** saved profiles (name, address and, optionally, the stored API key `api_key` + `create_date`) in `~/.xme-cli/config.yaml` on every OS (folder `0700`, file `0600`, versioned format, atomic replace); environment precedence `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current profile; key order `--api-key` > stored key > `XME_API_KEY` (env var only when the profile has no stored key, an invalid stored key is never replaced); ad-hoc targets (`--base-url` / `XME_BASE_URL`) need `XME_API_KEY` or `--api-key`, never stored; keys saved only by `profile add --interactive`; no credential store → [ADR-0004](adr/0004-profiles-file-with-env-overrides.md), superseded in part by [env-profiles ADR-0003](features/env-profiles/adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md) and [login ADR-0001](features/login/adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md)
- **API client:** generated from trimmed `api/<service>/openapi.yaml`, never hand-edited; each operation names its commands in `x-xme-commands`; regenerate with `go generate ./...`; CI fails if generated code or `api/ENDPOINTS.md` is stale → [ADR-0003](adr/0003-generate-api-client-from-openapi.md)
- **Migrations:** none, no datastore
- **Tests:** table-driven unit tests next to code; API behaviour against an `httptest` fake server; CLI end-to-end with testscript (`internal/cli/testdata/script/*.txtar`, `xme` in-process); opt-in integration tests behind build tag `integration`; manual smoke runs against WireMock
- **Inter-module communication:** direct Go calls through interfaces and functions injected at the root
- **UI / styling:** N/A, terminal output only

## Datastores

| Store | Engine | Accessed via | Notes |
|---|---|---|---|
| Profiles | YAML file `~/.xme-cli/config.yaml` | `internal/config` | Profiles and their stored API keys (`0600`) |

## Frontend / UI foundation

<!-- N/A: no frontend -->

## Where things live / closest precedents

- A new read command calling an API → `internal/cli/<group>/`, modelled on `internal/cli/features/` (single endpoint, table/JSON, 401/403 → exit 3, 404 → exit 4).
- A command calling several services and reporting partial failure → `internal/cli/info/`.
- A destructive command (`--yes`, `--dry-run`, `--interactive` confirmation) → `internal/cli/profile/remove.go`.
- A new endpoint → add it to `api/<service>/openapi.yaml` with `x-xme-commands`, run `make generate`, wrap it in `internal/api/<name>.go` (precedent `features.go`), add a WireMock stub.
- A new upstream service → vendor its spec into `api/<service>/`, add `go:generate` lines in `internal/api/generate.go` (through `tools/specconv` if Swagger 2.0), add `gen/<service>/oapi-codegen.yaml`, wrap it, add its prefix to `api.Services`.

## Constraints & known tech-debt

- Tenant client is generated (`api/tenant/`, `internal/api/gen/tenant/`) from the xm-commons Swagger 2.0 spec through `tools/specconv`, but no command uses it yet and `tenant` is not in `api.Services`, so it is absent from `api/ENDPOINTS.md`.
- Tenant endpoints are per service and the "suspended" state value is undefined in public code — see roadmap D1, D2.
- `xme info` prints `TODO` in the VERSION column.
- `XME_TOKEN`, `XME_CLIENT_ID`, `XME_CLIENT_SECRET` are still named in CLAUDE.md as env overrides with open precedence, while the login spec dropped tokens and client credentials; to be reconciled.

## Reconciliation with the authored architecture doc

No authored architecture doc; this map is the current reference.
