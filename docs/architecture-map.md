---
status: current
mode: greenfield-bootstrap   # current (brownfield scan) | greenfield-bootstrap (target foundation)
updated_at: "2026-12-14"
reflects_commit: "c87e8a9"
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

> **Target foundation** (greenfield-bootstrap), decided by `survey` and materialized by `scaffold`.
> Read by specify / design / implement. Once the skeleton exists, re-run `survey` to turn this into
> a map of what exists. No hand-maintained architecture doc exists; this map is the reference.

## Stack

- Language / runtime: Go 1.27, module `github.com/xme-digital/xme-cli`; repo and releases at `github.com/xm-online/xme-cli` (xme-digital and xm-online are synonyms, no rename) → [ADR-0001](adr/0001-use-go-and-cobra.md)
- Frameworks: Cobra (commands), charmbracelet/huh (prompts, `--interactive` only), oapi-codegen + kin-openapi (API client generation)
- Build / test / lint: `go build ./...` · `go test ./...` · `golangci-lint run` + `go vet ./...` · `go generate ./...` (API client) · Makefile wraps all of them
- Release: GoReleaser, darwin/linux/windows × amd64/arm64; version injected via `-ldflags`; `install.sh` (macOS/Linux, checksum-verified) attached to each GitHub release
- CI: GitHub Actions (build, vet, lint, test, generate-is-clean, shellcheck, install smoke on Linux, release on `v*` tags)

## C4 — target baseline

```mermaid
C4Container
    title Target containers — xme-cli
    Person(engineer, "Engineer", "Runs commands by hand, uses --interactive")
    Person(agent, "AI agent or CI pipeline", "Runs commands flags-only, reads JSON output")
    Container(cli, "xme CLI", "Go, Cobra", "Parses commands, resolves profile and token, calls XME APIs, renders output")
    ContainerDb(cfg, "Local config and credentials", "YAML file ~/.xme-cli/config.yaml, 0600", "Profiles per environment and their stored API keys")
    System_Ext(uaa, "XME auth server", "OAuth2 token endpoint: password, client_credentials, refresh_token grants")
    System_Ext(tenants, "XME tenant APIs", "Per-service tenant endpoints under /api/tenants")
    Rel(engineer, cli, "runs", "terminal")
    Rel(agent, cli, "runs", "shell, env vars")
    Rel(cli, cfg, "reads and writes")
    Rel(cli, uaa, "gets and refreshes tokens", "HTTPS")
    Rel(cli, tenants, "list, create, change state", "HTTPS, bearer token")
```

## Module inventory

| Module | Path | Layers | Wired at | Responsibility |
|---|---|---|---|---|
| entry point | `cmd/xme/` | main | `cmd/xme/main.go` (new) | Calls `cli.Execute()`, maps the returned error to an exit code |
| commands | `internal/cli/` | ports (Cobra) | `internal/cli/root.go` (new) | Root command, global flags (`--profile`, `--output`, `--interactive`, `--no-color`), one sub-package per command group (`internal/cli/tenant/`) |
| errors | `internal/cli/clierr/` | ports | returned by every command, mapped in `cmd/xme/main.go` | Typed errors (`Usage`, `Auth`, `NotFound`, `Conflict`) and exit-code mapping |
| config | `internal/config/` | infra | root `PersistentPreRunE` (new) | Profiles file, active profile resolution, env overrides |
| api | `internal/api/` | infra | constructed per command from profile + token source (new) | Generated client in `internal/api/gen/<service>/`, thin wrapper adding auth transport and error mapping |
| output | `internal/output/` | ports | used by every command (new) | `table` / `json` printers, stderr error rendering |
| selfupdate | `internal/selfupdate/` | infra | `xme update` (`internal/cli/update/`) | Release lookup via the GitHub `/releases/latest` redirect (no API), checksum-verified download, atomic binary replace; `releasetest/` fakes the releases page for tests |
| prompt | `internal/prompt/` | ports | used only when `--interactive` (new) | huh forms and pickers that fill the same input struct as flags |
| API specs | `api/` | — | `go generate` directives in `internal/api/` (new) | Vendored upstream specs (Swagger 2.0 source + converted OpenAPI 3) |
| tools | `tools/specconv/` | — | `go generate` (new) | Converts Swagger 2.0 to OpenAPI 3 via kin-openapi `openapi2conv` |
| integration tests | `test/integration/` | — | build tag `integration` | Opt-in tests against a real environment; empty until the first feature needs it |
| API mocks | `wiremock/` | — | `docker compose` (manual) | WireMock stubs of config/uaa endpoints on `localhost:9090` for manual CLI runs; not used by `go test` |

## Conventions (cited — the rules a new feature must match)

- **Module wiring / registration:** each command group is a sub-package of `internal/cli/` exposing `NewCmd(deps) *cobra.Command`; root adds it. Dependencies (config, token source, API client factory, printer, IO streams) are passed in, no package globals → [ADR-0002](adr/0002-internal-package-layout.md)
- **Input modes:** every command defines one options struct filled by flags; `--interactive` runs prompts that fill the same struct, then the same `Run(opts)` executes. Without `--interactive`, missing required input fails with exit code 2 → [ADR-0002](adr/0002-internal-package-layout.md)
- **Error handling:** errors wrapped with `%w`; typed errors map to exit codes: 0 ok, 1 general, 2 usage, 3 auth, 4 not found, 5 conflict or precondition. Errors print to stderr; with `--output json` they print as `{"error":{"code","reason","message"}}` (`reason` optional) → [ADR-0002](adr/0002-internal-package-layout.md)
- **Destructive commands:** require confirmation under `--interactive`, `--yes` otherwise, and support `--dry-run` (from [idea-brief §7](idea-brief.md))
- **Output:** `--output table|json`, table default for TTY, data to stdout only → [ADR-0002](adr/0002-internal-package-layout.md)
- **IDs:** tenants are addressed by their tenant key (upstream identifier); the CLI generates no IDs
- **Persistence / local state:** saved profiles (name, address and, optionally, the stored API key `api_key` + `create_date`) in `~/.xme-cli/config.yaml` on every OS (folder `0700`, file `0600`, versioned format, atomic replace); environment precedence `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current profile; ad-hoc targets (`--base-url` / `XME_BASE_URL`) need `XME_API_KEY` or `--api-key`, never stored; key order `--api-key` > stored key > `XME_API_KEY`; all local state is in this file, no credential store; other env overrides `XME_TOKEN`, `XME_CLIENT_ID`, `XME_CLIENT_SECRET` → [ADR-0004](adr/0004-profiles-file-with-env-overrides.md), superseded in part by [env-profiles ADR-0003](features/env-profiles/adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md) and [login ADR-0001](features/login/adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md)
- **API client:** generated, never hand-edited; regenerate with `go generate ./...`; CI fails if generated code is stale → [ADR-0003](adr/0003-generate-api-client-from-openapi.md)
- **Migrations:** none, no datastore
- **Tests:** table-driven unit tests next to code; API behaviour against an `httptest` fake server; CLI end-to-end with testscript (`internal/cli/testdata/script/*.txtar`); opt-in integration tests against a real environment behind build tag `integration`
- **Inter-module communication:** direct Go calls through interfaces injected at the root
- **UI / styling:** N/A, terminal output only

## Datastores

| Store | Engine | Accessed via | Notes |
|---|---|---|---|
| Profiles | YAML file `~/.xme-cli/config.yaml` | `internal/config` | Profiles and their stored API keys (`0600`) |

## Frontend / UI foundation

<!-- N/A: no frontend -->

## Where things live / closest precedents

- A new command group → `internal/cli/<group>/`, modelled on `internal/cli/tenant/` once step 4 (List tenants) ships; until then on `internal/cli/version.go` from the skeleton.
- A new upstream API → vendor its spec into `api/<service>/`, add a `go generate` directive in `internal/api/`, wrap it in `internal/api/<service>.go`.

## Constraints & known tech-debt

- Upstream tenant spec is Swagger 2.0 (xm-commons) — must pass through the converter before generation.
- Auth server has no PKCE and no device grant — interactive login uses the password grant, so the CLI handles a password in memory and never stores it.
- Tenant endpoints are per service and the "suspended" state value is undefined in public code — see roadmap D1, D2.

## Reconciliation with the authored architecture doc

No authored architecture doc; this map is the current reference.
