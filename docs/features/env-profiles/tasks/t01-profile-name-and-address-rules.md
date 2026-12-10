---
id: T1
title: "Add profile name and address rules with typed config errors"
layer: "domain"
deps: []
blocks: ["T4", "T5", "T6"]
acs: ["AC-02", "AC-02b", "AC-02c", "AC-03"]
files_hint: ["internal/config/profile.go", "internal/config/profile_test.go", "internal/config/errors.go"]
owner: "<TBD lead>"
estimate: "S"
context_budget: "M"
status: "todo"
---

# T1 — Add profile name and address rules with typed config errors

## Place in the sequence

- **Blocked by:** — · **Blocks:** T4 — Load and atomically save the versioned profile file, T5 — Implement the profile store: add, list, get, set current, remove, T6 — Implement the environment resolver with flag-first precedence · **Wave:** 1 (no deps, starts immediately).
- **Lane:** own lane.

## Why (user story)

> **As an** Engineer
> **I want** to add a named profile with its environment's gateway address
> **so that** I can target that environment by name.
>
> — `spec.md §4, US-01, verbatim` · full text: [spec.md](../spec.md)

Delivers the pure validation and normalization every add, lookup and ad-hoc address check reuses, plus the typed error that carries a `reason` without importing `clierr`.

## Inlined context

> Layering follows root ADR-0002: Cobra commands in `internal/cli/<group>/` (ports), domain + persistence in `internal/config/` (app + infra), rendering in `internal/output/`. `config` imports nothing from `cli`, `auth` or `api`; `auth` (step 3) will import `config` for `Identity`.
>
> — `sad.md §5, building block view intro, verbatim` · full text: [sad.md](../sad.md)

> | Address normalization | Parse; allow http/https, host, optional port and path; reject userinfo, query, fragment; lowercase scheme and host, drop default port and trailing slash | spec AC-02, AC-02c |
> | Profile names | `[A-Za-z0-9_-]{1,64}`, stored as typed, matched case-insensitively | spec AC-02, AC-03 |
>
> — `sad.md §8, crosscutting rows Address normalization + Profile names, verbatim` · full text: [sad.md](../sad.md)

> - **Name:** `^[A-Za-z0-9_-]{1,64}$`; stored as typed; unique and matched case-insensitively.
> - **Address:** absolute URL, scheme `http` or `https`, non-empty host, optional port and path; rejected if it has userinfo, a query or a fragment. Normalized: lowercase scheme and host, default port (`:80` http, `:443` https) removed, trailing slash removed. Equal after normalization = same address; a different path = different address (AC-02c).
>
> — `contracts/cli.md §6, Value rules, abridged` · full text: [cli.md](../contracts/cli.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `profile.name` | string | required, `[A-Za-z0-9_-]{1,64}`, unique case-insensitive; stored as typed | validated (read-only rules) |
| `profile.base_url` | string | required, absolute `http`/`https`, host, optional port and path; no userinfo, query or fragment; stored normalized | validated + normalized (read-only rules) |

— `data-model.md §Entities, profile, abridged` · full text: [data-model.md](../data-model.md)

## API contract

Internal — no CLI surface. Defines the error `reason` values later mapped by T8:

| `reason` | `code` | Exit | When |
|---|---|---|---|
| `profile.invalid_name` | `usage` | 2 | name fails §6 |
| `profile.invalid_address` | `usage` | 2 | address fails §6 (add) |
| `env.invalid_address` | `usage` | 2 | `--base-url` / `XME_BASE_URL` fails §6 |
| `profile.name_taken` | `conflict` | 5 | case-insensitive duplicate |

— `contracts/cli.md §5, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-02 — error

> **Given** an Engineer adding a profile
> **When** the address is not an absolute http or https web address, or contains embedded credentials, a query or a fragment, or the name is not 1 to 64 characters of ASCII letters, digits, dash and underscore
> **Then** the system rejects it, saves nothing, and tells the Engineer which value is wrong and what form it must take
>
> — `spec.md §5, AC-02, verbatim` · full text: [spec.md](../spec.md)

### AC-02b — happy path

> **Given** an Engineer adding a profile
> **When** the address is a valid http (not https) address
> **Then** the system saves the profile and warns the Engineer that credentials sent to this environment travel unencrypted
>
> — `spec.md §5, AC-02b, verbatim` · full text: [spec.md](../spec.md)

### AC-02c — domain invariant

> **Given** two addresses that differ only in letter case of scheme or host, a default port, or a trailing slash
> **When** they are saved, compared or used to bind credentials
> **Then** the system treats them as the same address; an address with a different path is a different address
>
> — `spec.md §5, AC-02c, verbatim` · full text: [spec.md](../spec.md)

### AC-03 — domain invariant

> **Given** a profile named "dev" already exists
> **When** the Engineer adds a profile named "dev" or "Dev"
> **Then** the system blocks it, leaves the existing profile unchanged, and explains that profile names are unique regardless of letter case
>
> — `spec.md §5, AC-03, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `ValidateName(string) error` and `SameName(a, b string) bool` (case-insensitive) — `internal/config/profile.go`
- [ ] `NormalizeAddress(raw string) (addr string, insecure bool, err error)`: parse, allow http/https, require host, reject userinfo/query/fragment, lowercase scheme+host, drop default port and trailing slash — `internal/config/profile.go`
- [ ] `config.Error{Kind, Reason, Msg}` with kinds `usage|not_found|conflict|general` and reason constants from cli.md §5 (all of them, so later tasks only use them) — `internal/config/errors.go`
- [ ] Table-driven tests for both functions incl. every edge case below — `internal/config/profile_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| `HTTPS://Dev.Example.Test:443/` | normalizes to `https://dev.example.test` |
| `https://dev.example.test/gw/` vs `/GW` | path kept as typed (case-sensitive); trailing slash dropped; different from `/GW` |
| `https://u:p@dev.example.test`, `?a=1`, `#x` | rejected, message names the offending part |
| `ftp://…`, `dev.example.test` (no scheme), empty host | rejected, message states the required form |
| `http://…` | accepted, `insecure=true` |
| name of 65 chars, `dev.prod`, `dév`, empty | rejected `profile.invalid_name` with the allowed form |

## Definition of Done

- [ ] Table-driven unit tests for name and address rules pass, covering every edge case above
- [ ] `config` imports nothing from `internal/cli`, `internal/auth`, `internal/api`
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
