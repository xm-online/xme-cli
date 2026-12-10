---
id: T6
title: "Implement the environment resolver with flag-first precedence"
layer: "app"
deps: ["T1", "T2", "T4"]
blocks: ["T8"]
acs: ["AC-11", "AC-11b", "AC-12", "AC-13", "AC-14", "AC-16"]
files_hint: ["internal/config/resolve.go", "internal/config/resolve_test.go"]
owner: "<TBD lead>"
estimate: "M"
context_budget: "M"
status: "todo"
---

# T6 — Implement the environment resolver with flag-first precedence

## Place in the sequence

- **Blocked by:** T1 — Add profile name and address rules with typed config errors, T2 — Define Identity and the CredentialStore contract with a no-op store, T4 — Load and atomically save the versioned profile file · **Blocks:** T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Wave:** 3 (after its deps).
- **Lane:** own lane.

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

Delivers the single resolver every environment-targeting command calls, with the identity credentials bind to.

## Inlined context

> **Chosen:** Option 1. Lazy resolver in `Deps` — root builds a `Resolver` from global flags and env vars; environment-targeting commands call `Resolve()` once through a shared helper. Laziness falls out of the design (nothing is read until `Resolve()` is called), it is trivially faked in tests, and command-level flag validation runs before resolution.
>
> — `adr/0001, Decision outcome + Option 1, abridged` · full text: [0001-resolve-environment-lazily-through-an-injected-resolver.md](../adr/0001-resolve-environment-lazily-through-an-injected-resolver.md)

> `~/.xme-cli/config.yaml`, precedence `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current profile; API key via `XME_API_KEY` or `--api-key`, ad-hoc only.
>
> — `adr/0003, Option 1 (chosen), verbatim` · full text: [0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md](../adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md)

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

> alt profile flag set → Resolver->>File: load profile by name
> else address flag or address variable set → Resolver: validate address, require API key, build ad-hoc environment
> else profile variable or current profile → Resolver->>File: load profile by name or current pointer
> alt resolved → environment (identity, address, source); table mode: diagnostic line on stderr, then command output
> else file unreadable, malformed or newer format → error on stderr, exit 1, file untouched
> else nothing selected / invalid / missing → usage or not-found error naming the source, exit 2 or 4
>
> — `sad.md §6, Critical flow 1 branches, abridged` · full text: [sad.md](../sad.md)

> | Secrets | API key held in memory only, never written, never logged or printed; `--api-key` help text recommends `XME_API_KEY` | spec §6.1 |
>
> — `sad.md §8, crosscutting row Secrets, verbatim` · full text: [sad.md](../sad.md)

> - **When:** an AI agent runs a command with any combination of profile flag, address flag, address variable, profile variable and current profile
> - **Then:** the target follows the order profile flag → address flag → address variable → profile variable → current profile; only the winning source is checked; a missing named profile fails as not found with no fallback
> - **How verify:** table-driven resolver unit test over all 32 source combinations plus testscript cases for exit codes 2 and 4
>
> — `sad.md §10, QG-1, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. Reads `profile_file` lazily (only when a saved source wins). In-memory output:

| Field | Type | Change |
|---|---|---|
| `environment.identity` | `identity` | added |
| `environment.source` | enum `profile_flag` \| `address_flag` \| `address_env` \| `profile_env` \| `current_profile` | added |
| `environment.api_key` | secret string, ad-hoc only | added |

— `data-model.md §Entities, environment, abridged` · full text: [data-model.md](../data-model.md)

## API contract

Internal — no CLI surface. Errors:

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

— `contracts/cli.md §5, abridged` · full text: [cli.md](../contracts/cli.md)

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

### AC-16 — authorization

> **Given** any command that targets an environment
> **When** the environment is resolved
> **Then** the result always carries the identity that credentials must be bound to: the saved profile name plus its address, or "ad-hoc" plus the address; an ad-hoc profile never carries a saved profile's identity, and a saved profile whose address was changed by hand no longer matches its stored credentials, so stored credentials are never presented to a different address; login (step 3) must bind credentials to this identity
>
> — `spec.md §5, AC-16, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `Sources{ProfileFlag, BaseURLFlag, APIKeyFlag, BaseURLEnv, ProfileEnv, APIKeyEnv string}` (empty = unset) + `Sources.HighestActive() (Source, bool)` for `use` warnings — `internal/config/resolve.go`
- [ ] `Resolver{sources, loader}`; `Resolve() (Environment, error)` walking ranks 1-5; file loaded only for saved winners — `internal/config/resolve.go`
- [ ] Ad-hoc: normalize address (T1), key from flag else env, `env.api_key_missing` names the address source and both key options; `Environment` redacts key in `String()`/`fmt` — `internal/config/resolve.go`
- [ ] Saved winner: `--api-key` set → `env.api_key_unused`; `XME_API_KEY` ignored
- [ ] Table-driven test over all 32 combinations + fake loader counting opens; `BenchmarkResolve` (p95 ≤ 20 ms budget) — `internal/config/resolve_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| `XME_BASE_URL` set, malformed file present | ad-hoc wins, file never opened |
| `--profile qa`, `qa` missing, current `dev` valid | `profile.not_found` naming `qa` and `--profile`, no fallback |
| `--base-url` valid, `XME_BASE_URL` invalid | flag wins, env not validated |
| `XME_PROFILE=dev` + `XME_API_KEY` set | saved `dev`, key ignored, no error |
| `--profile dev --api-key k` | `env.api_key_unused` |
| current points at a hand-removed profile | `profile.not_found` naming source `current_profile` |
| `XME_BASE_URL=""` | treated as unset |

## Definition of Done

- [ ] 32-combination table test passes
- [ ] Test proves the file is not opened on ad-hoc wins
- [ ] `BenchmarkResolve` runs in CI
- [ ] API key absent from every error message and `%v` output (test)
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
