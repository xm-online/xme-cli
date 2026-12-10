---
id: T13
title: "Implement `xme profile resolve`"
layer: "ports"
deps: ["T8"]
blocks: ["T14"]
acs: ["AC-11", "AC-11b", "AC-12", "AC-13", "AC-14", "AC-15", "AC-16"]
files_hint: ["internal/cli/profile/resolve.go", "internal/cli/profile/profile.go", "internal/cli/testdata/script/profile_resolve.txtar"]
owner: "<TBD lead>"
estimate: "M"
context_budget: "M"
status: "todo"
---

# T13 — Implement `xme profile resolve`

## Place in the sequence

- **Blocked by:** T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Blocks:** T14 — Run the profile suite on six OS/arch targets and time profile commands · **Wave:** 5 (after its deps).
- **Lane:** shares `internal/cli/profile/profile.go` with T8, T9, T10, T11, T12 — serialized.

## Why (user story)

> **As a** CI pipeline
> **I want** to give an environment address and API key through flags or environment variables alone
> **so that** a job runs on a clean runner with no setup step and leaves nothing behind.
>
> — `spec.md §4, US-05, verbatim` · full text: [spec.md](../spec.md)

> **As an** AI agent
> **I want** a documented precedence between flags, environment variables and the current profile, and to check the resolved environment before acting
> **so that** I never act on an environment I did not intend.
>
> — `spec.md §4, US-06, verbatim` · full text: [spec.md](../spec.md)

Gives agents and CI the resolved environment without calling it, and is the first end-to-end proof of the precedence rules.

## Inlined context

> | Rank | Source | `source` value | Result |
> |---|---|---|---|
> | 1 | `--profile` | `profile_flag` | saved profile |
> | 2 | `--base-url` | `address_flag` | ad-hoc |
> | 3 | `XME_BASE_URL` | `address_env` | ad-hoc |
> | 4 | `XME_PROFILE` | `profile_env` | saved profile |
> | 5 | `current` in `~/.xme-cli/config.yaml` | `current_profile` | saved profile |
>
> - **Ad-hoc** (rank 2-3): address validated and normalized per §6; API key required from `--api-key`, else `XME_API_KEY`. The profile file is never opened or created (AC-11).
> - **Saved** (rank 1, 4, 5): the file is opened only now. A name that does not exist fails as not found naming the source; no fallback to a lower source (AC-14).
> - **API key with a saved winner:** `XME_API_KEY` is ignored silently; an explicit `--api-key` is a usage error `env.api_key_unused` (decision 2026-12-10, see sync report OQ-1).
>
> An empty flag value or an empty environment variable counts as unset.
>
> — `contracts/cli.md §2-§2.1, precedence table + rules, abridged` · full text: [cli.md](../contracts/cli.md)

> alt resolved → identity (saved name or ad-hoc), normalized address, winning source → name or ad-hoc, address, source; no API key; no call to the environment
> else resolution fails → same error and exit code a real command would return
>
> — `sad.md §6, Flow 7, abridged` · full text: [sad.md](../sad.md)

> | Secrets | API key held in memory only, never written, never logged or printed; `--api-key` help text recommends `XME_API_KEY` | spec §6.1 |
>
> — `sad.md §8, crosscutting row Secrets, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. Reads `profile_file` only via the resolver when a saved source wins.

## API contract

- Table (stdout): `PROFILE dev / ADDRESS https://… / SOURCE --profile`; no separate Target line; http → warning on stderr.
- JSON: `{ "environment": { "kind": "saved"|"ad_hoc", "name": string|null, "address", "source" }, "warnings": [] }`.

| `reason` | `code` | Exit | When |
|---|---|---|---|
| `env.not_selected` | `usage` | 2 | no source set |
| `env.api_key_missing` | `usage` | 2 | ad-hoc without API key |
| `env.invalid_address` | `usage` | 2 | `--base-url` / `XME_BASE_URL` fails §6 |
| `env.api_key_unused` | `usage` | 2 | `--api-key` while a saved profile wins |
| `profile.not_found` | `not_found` | 4 | named profile missing (arg, `--profile`, `XME_PROFILE`, dangling current) |
| `profile.file_unreadable` | `error` | 1 | permission / IO error reading the file |
| `profile.file_malformed` | `error` | 1 | bad YAML, missing `version`, case-colliding names |
| `profile.file_version_unsupported` | `error` | 1 | `version` > 1 |

— `contracts/cli.md §3.6, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-11 — happy path

> **Given** a CI pipeline on a runner with or without a profile file, with the address and an API key given by flag or environment variable
> **When** it runs a command naming no profile
> **Then** the command targets that address as an ad-hoc profile, does not read or create the profile file, and never saves or prints the API key
>
> — `spec.md §5, AC-11, verbatim` · full text: [spec.md](../spec.md)

### AC-11b — error

> **Given** an address given by flag or environment variable
> **When** no API key is given, or the address fails the rules of AC-02
> **Then** the system fails as a usage error, names the problem and the source, and lists the ways to pass an API key
>
> — `spec.md §5, AC-11b, verbatim` · full text: [spec.md](../spec.md)

### AC-12 — error

> **Given** no profile flag, no address flag, no address variable, no profile variable and no current profile
> **When** any role runs a command that needs an environment
> **Then** the system fails as a usage error and explains the ways to choose an environment
>
> — `spec.md §5, AC-12, verbatim` · full text: [spec.md](../spec.md)

### AC-13 — happy path

> **Given** a current profile, a profile variable, an address variable, an address flag and a profile flag that each point at different environments
> **When** an AI agent runs a command, removing one source at a time
> **Then** the command targets, in order of priority: the profile flag, then the address flag, then the address variable, then the profile variable, then the current profile; sources that lose are not checked
>
> — `spec.md §5, AC-13, verbatim` · full text: [spec.md](../spec.md)

### AC-14 — error

> **Given** the winning source names a saved profile that does not exist (profile flag, profile variable, or a current profile removed by hand)
> **When** an AI agent runs a command
> **Then** the system fails as not found, names the missing profile and its source, and does not fall back to another environment
>
> — `spec.md §5, AC-14, verbatim` · full text: [spec.md](../spec.md)

### AC-15 — happy path

> **Given** any combination of selection sources
> **When** an AI agent asks which environment is resolved, in machine-readable format
> **Then** the system reports the profile name (or "ad-hoc"), the address and which source chose it, without calling the environment or showing an API key; if resolution fails it fails exactly as any other command would
>
> — `spec.md §5, AC-15, verbatim` · full text: [spec.md](../spec.md)

### AC-16 — authorization

> **Given** any command that targets an environment
> **When** the environment is resolved
> **Then** the result always carries the identity that credentials must be bound to: the saved profile name plus its address, or "ad-hoc" plus the address; an ad-hoc profile never carries a saved profile's identity, and a saved profile whose address was changed by hand no longer matches its stored credentials, so stored credentials are never presented to a different address; login (step 3) must bind credentials to this identity
>
> — `spec.md §5, AC-16, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `resolve.go` calling the same resolver as `ResolveTarget` (no diagnostic duplication) — `internal/cli/profile/resolve.go`
- [ ] Register — `internal/cli/profile/profile.go`
- [ ] testscript: remove-one-source-at-a-time precedence walk (5 sources), ad-hoc with `XME_API_KEY` and no profile file, missing key exit 2, `--profile qa` exit 4 naming source, nothing selected exit 2, key never in stdout/stderr — `internal/cli/testdata/script/profile_resolve.txtar`

## Edge cases

| Case | Behaviour |
|---|---|
| ad-hoc run on a clean HOME | no `~/.xme-cli` created |
| API key value | absent from all output (assert with `! stdout <key>` / `! stderr <key>`) |

## Definition of Done

- [ ] `profile_resolve.txtar` passes covering every listed AC
- [ ] lint + vet clean
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
