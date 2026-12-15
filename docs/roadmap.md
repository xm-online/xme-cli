---
status: living
updated_at: "2026-12-14"
---

# Roadmap — xme-cli

> **A decomposition, not a promise.** The overall idea broken into incremental steps: what each
> step is, where it comes from, how big it is — or that nobody has looked at it yet — and in which
> order, and parallel lanes, we walk them. **No dates** (except shipped history), **no scores** —
> order is the prioritization. The *solution* for any step lives in its `docs/features/<slug>/`
> spec, not here.

## Destination

Engineers, AI agents and CI pipelines log in to any XME environment and list, create, suspend and resume tenants through one `xme` CLI built so new command groups can be added cheaply.

## Steps

| # | Step | Source | Size | Status |
|---|---|---|:---:|---|
| 1 | Project skeleton: the CLI builds, prints its version, has a test harness and release builds | idea-brief.md §7 Recommendation | S | shipped (7e26428) |
| 2 | Environment profiles: named environments (dev/stage/prod), each with its own API base URL, switchable per command | idea-brief.md §7 Recommendation | S | shipped (2026-12-10, [changelog](features/env-profiles/_ship/changelog.md); merged 3ea0947) |
| 3 | API key login: an API key generated in the XME Admin UI is stored per saved profile through interactive profile add; a per-run key by flag or environment variable for agents and CI | idea-brief.md §3 Users; [login spec](features/login/spec.md) §1 | S | shipped (2026-12-11, [changelog](features/login/_ship/changelog.md); merged 21129b8) |
| 7 | Environment info: `xme info` shows the active profiles of UAA and Config with the environment's key, prints the table even on failure and exits non-zero (3 if the key is rejected); first command calling an API, brings generated per-service clients from trimmed specs and the generated endpoint index `api/ENDPOINTS.md` | user request 2026-12-14; [design](superpowers/specs/2026-12-14-xme-info-design.md) | S | shipped (2026-12-14, merged 94dd289) |
| 8 | Semver versioning: `xme version` shows a semantic version derived from git tags `vX.Y.Z` (`1.0.0` on a tag, `1.0.1-dev.3+abc1234` after it, `0.0.0-dev+abc1234` without tags); first tag `v0.0.1` | user request 2026-12-14; [design](superpowers/specs/2026-12-14-semver-version-design.md) | S | shipped (2026-12-14, merged 3e04cca, tagged v0.0.1) |
| 9 | List features: `xme features` lists the environment's features from `GET /config/api/features` (key, name, version, create date, description); 401/403 exit 3, 404 exit 4 | user request 2026-12-14; [design](superpowers/specs/2026-12-14-xme-features-design.md) | S | shipped (2026-12-14, merged 7832ee9) |
| 10 | Refresh tenant config: `xme config refresh` reloads the tenant config via `POST /config/api/profile/refresh`, prints `In Progress...` then `DONE`, 60 s timeout; 401/403 exit 3, 404 exit 4 | user request 2026-12-14; [design](superpowers/specs/2026-12-14-config-refresh-design.md) | S | shipped (2026-12-14, merged 64677bd) |
| 11 | Install script: `curl -fsSL https://github.com/xm-online/xme-cli/releases/latest/download/install.sh \| sh` installs or updates `xme` on macOS and Linux (amd64/arm64), SHA-256 verified; `XME_VERSION` pins a version (Docker images); CI publishes GitHub releases on `v*` tags | user request 2026-12-14; [design](superpowers/specs/2026-12-14-install-script-design.md) | S | shipped (2026-12-14, merged 056adda, first release v0.0.5) |
| 12 | Self-update: `xme update` installs the latest release or `--version X` (downgrades allowed), `--check` only reports; checksum-verified atomic replace, never prompts or calls `sudo` | user request 2026-12-14; [design](superpowers/specs/2026-12-14-xme-update-design.md) | S | shipped (2026-12-14, merged adef657, tag v0.0.6) |
| 13 | CI cost controls: draft or `WIP`-labeled PRs run no tests (failing `wip-check` blocks merge), macOS tests only on `v*` tags and manual runs, docs-only changes skip CI, a new commit cancels the superseded run | user request 2026-12-14; [design](superpowers/specs/2026-12-14-ci-wip-and-macos-gating-design.md) | S | shipped (2026-12-15, merged 20a5c7d, ade2c42) |
| 4 | List tenants: first tenant command, brings table / machine-readable output for lists and the flags-only vs `--interactive` input pattern (reuses the API client pattern from step 7) | idea-brief.md §1 Raw idea | S | idea |
| 5 | Suspend and resume tenant: guarded suspend (confirmation, `--yes`, `--dry-run`) with resume as the undo | idea-brief.md §6 Risks | S | idea |
| 6 | Create tenant with services → see [Not yet specified](#not-yet-specified) | idea-brief.md §1 Raw idea | fog | idea |

## Not yet specified

| Area | What we'd have to learn | Blocks | How it gets sharpened |
|---|---|:---:|---|
| Multi-service tenant creation | The public platform code creates a tenant per service, with no "enable these services" field. Unknown: whether a private orchestration endpoint does this in one call, or the CLI must create the tenant in each selected service itself, and then how a partial failure (created in 2 of 3 services) is reported or rolled back | 6 | Recon pass with someone who has access to the private tenant-manager API (D1), then a short prototype against a dev environment |

## Out of scope

- Customers / partners self-serve — external distribution, onboarding and permission scoping are not needed for the internal foundation goal.
- Resources beyond tenants (users, services, configs) — the foundation is proven on tenants first; other command groups come after v1.
- Declarative manifest-driven apply — strong fit for pipelines, deferred past v1.
- Dedicated agent wrapper (skill / tool server) around the CLI — agents use flags-only mode with machine-readable output in v1.

## Open decisions

| # | Question | Type | Owner | Blocks |
|---|---|:---:|:---:|:---:|
| D1 | Does the private XME tenant manager expose one call that creates a tenant with a chosen set of services, or must the CLI create it per service? | research | human | 6 |
| D2 | Which status value suspends a tenant via the tenant state-change endpoint, and is `ACTIVE` the resume value? (Public code defines only `ACTIVE`.) | research | human | 5 |

## Decisions so far

- Users are engineers, AI agents and CI pipelines; external customers excluded → [`idea-brief.md §3 Users`](idea-brief.md)
- v1 is a foundation for a bigger CLI, including environment profiles → [`idea-brief.md §7 Recommendation`](idea-brief.md)
- Flags-only by default, prompts only with explicit `--interactive` → [`idea-brief.md §6 Risks`](idea-brief.md)
- Login for people plus environment-variable override for agents and CI → [`idea-brief.md §7 Recommendation`](idea-brief.md)
- Generated API client from the published spec, hand-written commands on top → [`idea-brief.md §7 Recommendation`](idea-brief.md)
- Login is API key only; password grant, tokens and client credentials dropped, closing D3 and D4 as obsolete → [login spec §1](features/login/spec.md) (supersedes: login uses the password grant → [xm-uaa application.yml](https://github.com/xm-online/xm-uaa/blob/f200a623ad1de829462fd701de07111bf086b92a/src/main/resources/config/application.yml#L204))
- `--interactive` and flags-only share one input path: one options struct per command, prompts fill the same struct, one run function → [ADR-0002](adr/0002-internal-package-layout.md) (closes D5)
- First API command is `xme info` (step 7), added before tenant commands to prove the API plumbing → [xme info design](superpowers/specs/2026-12-14-xme-info-design.md)
- Clients generate from hand-trimmed OpenAPI 3.0 specs per service (`api/<service>/openapi.yaml`), upstream specs kept as reference only; Config's upstream spec is OpenAPI 3.1, which oapi-codegen does not fully support → [xme info design](superpowers/specs/2026-12-14-xme-info-design.md)
- Every endpoint the CLI calls is listed in generated `api/ENDPOINTS.md`; each operation names its commands in `x-xme-commands` → [endpoint index design](superpowers/specs/2026-12-14-endpoint-index-design.md)
- Build version is semver from git tags (`vX.Y.Z`), computed by `tools/version`; no `VERSION` file; release = push a tag → [semver version design](superpowers/specs/2026-12-14-semver-version-design.md)
- `xme features` covers only `GET /config/api/features` for now; other feature endpoints (create, per-key, available) are not commands yet → [xme features design](superpowers/specs/2026-12-14-xme-features-design.md)
- Distribution is GitHub Releases of public `github.com/xm-online/xme-cli` via `install.sh` and `xme update`; no Homebrew, no published Docker image (images run the install script with a pinned `XME_VERSION`); Go module path stays `github.com/xme-digital/xme-cli` → [install script design](superpowers/specs/2026-12-14-install-script-design.md)
- Self-update never calls the GitHub API (latest via the `/releases/latest` redirect), never prompts or uses `sudo`, and shows no passive "new version" notice; users run `xme update --check` → [xme update design](superpowers/specs/2026-12-14-xme-update-design.md)
- Tenant API spec to generate from → [xm-commons swagger-tenant-spec.yaml](https://github.com/xm-online/xm-commons/blob/master/xm-commons-tenant-endpoint/src/main/resources/swagger-spec/tenant/swagger-tenant-spec.yaml)

## Dependency graph

```mermaid
flowchart LR
  s1["1 · Project skeleton"] -->|needs build + test harness| s2["2 · Environment profiles"]
  s1 -->|build and release pipeline| s8["8 · Semver versioning"]
  s8 -->|release tags| s11["11 · Install script"]
  s11 -->|same release assets and checksums| s12["12 · Self-update"]
  s11 -->|CI release pipeline| s13["13 · CI cost controls"]
  s2 -->|API keys are stored per profile| s3["3 · Login and tokens"]
  s3 -->|key for the API call| s7["7 · Environment info"]
  s7 -->|generated client pattern, endpoint index| s4["4 · List tenants"]
  s7 -->|generated client pattern, endpoint index| s9["9 · List features"]
  s3 -->|auth precondition for every API call| s4
  s4 -->|reuses API client, output layer, tenant selection| s5["5 · Suspend and resume"]
  s4 -->|reuses API client and output layer| s6["6 · Create tenant with services (fog)"]
```

## Execution path

| Wave | Steps | Zone per step (why parallel-safe) | Unlocks |
|:---:|---|---|---|
| 1 | 1 | project root, `cmd/` (new) | 2 |
| 2 | 2 | `internal/config/` (new) | 3 |
| 3 | 3 | `internal/auth/` (new), `internal/config/` (new) | 4 |
| 4 | 7 | `internal/api/` (new), `internal/cli/info/` (new), `tools/endpoints/` (new) | 4 |
| 5 | 4 | `internal/api/`, `internal/cli/tenant/` (new) | 5, 6 |
| 6 | 5 | `internal/cli/tenant/` | — |

## Shipped

| Step | Shipped | Link |
|---|---|---|
| 13 · CI cost controls | 2026-12-15 | [design](superpowers/specs/2026-12-14-ci-wip-and-macos-gating-design.md), merged 20a5c7d, ade2c42 |
| 12 · Self-update | 2026-12-14 | [design](superpowers/specs/2026-12-14-xme-update-design.md), merged adef657, tag v0.0.6 |
| 11 · Install script | 2026-12-14 | [design](superpowers/specs/2026-12-14-install-script-design.md), merged 056adda, first release v0.0.5 |
| 9 · List features | 2026-12-14 | [design](superpowers/specs/2026-12-14-xme-features-design.md), merged 7832ee9 |
| 8 · Semver versioning | 2026-12-14 | [design](superpowers/specs/2026-12-14-semver-version-design.md), merged 3e04cca, tag v0.0.1 |
| 7 · Environment info | 2026-12-14 | [design](superpowers/specs/2026-12-14-xme-info-design.md), merged 94dd289 |
| 3 · API key login | 2026-12-11 | [changelog](features/login/_ship/changelog.md), merged 21129b8 |
