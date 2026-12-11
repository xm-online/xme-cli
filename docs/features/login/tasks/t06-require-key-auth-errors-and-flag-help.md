---
id: T6
title: "Add RequireKey with auth.key_missing / auth.key_invalid and the new --api-key help text"
layer: "ports"
deps: ["T5"]
blocks: ["T11", "T12", "T13"]
acs: ["AC-07", "AC-14", "AC-13"]
files_hint: ["internal/cli/envtarget.go", "internal/cli/envtarget_test.go", "internal/cli/root.go"]
owner: "CLI lead"
estimate: "S"
context_budget: "M"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T6 — Add RequireKey with auth.key_missing / auth.key_invalid and the new --api-key help text

## Place in the sequence

- **Blocked by:** T5 — Choose the key in config.Resolver: flag > stored > XME_API_KEY, with source and state · **Blocks:** T11 — Add the shared key-leak scan and end-to-end scripts for key resolution, T12 — Pin every error reason to its exit code and close the env-profiles carried test gaps, T13 — Update CLAUDE.md, root ADR-0004, internal/auth doc and the carried open-question rows · **Wave:** 4.
- **Lane:** shares `internal/cli/root.go` with T3; shares `internal/cli/root.go` with T4; shares `internal/cli/root.go` with T10; shares `internal/cli/envtarget_test.go` with T12 — serialized.

## Why (user story)

> **As a** CI pipeline or AI agent **I want** to give an API key for one command by flag, or by environment variable when the profile has none stored **so that** I can authenticate without a stored key and without editing files.
>
> — `spec.md §4, US-03, verbatim` · full text: [spec.md](../spec.md)

It gives every later command that calls an environment one call that turns "no usable key" into a clear authentication failure.

## Inlined context

> A helper `RequireKey(env)` in `internal/cli` turns "no usable key" into an Auth error (`auth.key_missing` / `auth.key_invalid`) for commands that call the environment; commands that do not call it keep working (AC-07).
>
> — `adr/0003, Decision outcome, abridged` · full text: [adr](../adr/)

> alt command calls the environment and no key at all → auth error naming the profile and the three ways to provide a key
> else command calls the environment and stored key invalid → auth error naming the profile, saying the stored key is invalid, remedies re-add or key flag
> else key usable or command does not call the environment → command output
>
> — `sad.md §6, Flow 1 command branches, abridged` · full text: [sad.md](../sad.md)

> **Hard rule:**
> Environment-targeting commands obtain the environment only via `cli.ResolveTarget(cmd, deps, g)`; no command group resolves profiles, addresses or env vars itself.
> Dependencies (streams, config, token source, API client factory) come through `Deps`; no package globals.
>
> — `CLAUDE.md §Command shape, bullets 5-6, verbatim` · full text: [CLAUDE.md](../../../../CLAUDE.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. (No database in this repo; the profile file format is untouched by this task.)

## API contract

> | `reason` | `code` | Exit | When |
> |---|---|---|---|
> | `auth.key_missing` | `auth` | 3 | a command that calls the environment (step 4 on) has no key: no flag, no stored key, no `XME_API_KEY`. Message names the profile and lists: re-add the profile with `--interactive`, `--api-key`, `XME_API_KEY` |
> | `auth.key_invalid` | `auth` | 3 | same, and the profile's stored key is invalid. Message names the profile, says the stored key is invalid, lists: re-add the profile with `--interactive`, or `--api-key` |
>
> `--api-key` help text: "API key for this run only; overrides a stored key. Prefer XME_API_KEY for profiles without a stored key: the flag is visible in shell history and process lists"
>
> — `contracts/cli.md §5 Added + §2 flag row, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-07 (US-03) — error

> **Given** saved profile "stage" has no stored key
> **When** an AI agent runs a command that calls the environment with no key flag and no API key environment variable
> **Then** the system fails as an authentication problem, names the profile, and lists the ways to provide a key (re-add the profile interactively, the key flag, the environment variable); commands that do not call the environment still work
>
> — `spec.md §5, AC-07, verbatim` · full text: [spec.md](../spec.md)

### AC-14 (US-02) — error

> **Given** the entry of profile "dev" holds a stored key that breaks the key rules of AC-02 after the same trimming (edited by hand)
> **When** a command targets "dev" with no key flag, with or without the API key environment variable set
> **Then** the system does not present that key and the environment variable does not fill in; a command that calls the environment fails as an authentication problem, names the profile, says its stored key is invalid, and lists the remedies (re-add the profile with its key, or give a key with the key flag, which still wins over an invalid stored key); a blank stored key counts as no key (AC-06, AC-07 apply); other profiles keep working
>
> — `spec.md §5, AC-14, verbatim` · full text: [spec.md](../spec.md)

### AC-13 (US-02) — cross-context

> **Given** a later command group (tenants, step 4) calls an environment
> **When** it needs credentials
> **Then** it receives the key chosen by these rules together with the resolved environment, and no command group reads a key from flags, variables or the file on its own
>
> — `spec.md §5, AC-13, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add reason constants `auth.key_missing`, `auth.key_invalid` and `RequireKey(env config.Environment) error` returning `clierr.WithReason(clierr.Auth(...), reason)`; nil when `env.APIKey != ""` — `internal/cli/envtarget.go`
- [ ] Messages per the table; name the profile (saved) — `internal/cli/envtarget.go`
- [ ] Replace the `--api-key` help text — `internal/cli/root.go`
- [ ] Tests: missing, invalid, invalid+flag (nil), env-var key (nil), exit code 3, JSON `code` `auth` — `internal/cli/envtarget_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| State `invalid` but `--api-key` given | nil (flag wins) |
| Blank stored key, no env var | `auth.key_missing` (blank counts as no key) |
| `profile resolve` / list / show | never call `RequireKey`; they succeed (AC-07 last clause) |

## Definition of Done

- [ ] `internal/cli/envtarget_test.go` passes
- [ ] no command group except via `RequireKey` checks for a key
- [ ] lint + vet clean
