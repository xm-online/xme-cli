---
id: T11
title: "Implement `xme profile use <name>` with override warning"
layer: "ports"
deps: ["T7", "T8"]
blocks: ["T14"]
acs: ["AC-06", "AC-07"]
files_hint: ["internal/cli/profile/use.go", "internal/cli/profile/profile.go", "internal/cli/testdata/script/profile_use.txtar"]
owner: "<TBD lead>"
estimate: "S"
context_budget: "M"
status: "todo"
---

# T11 — Implement `xme profile use <name>` with override warning

## Place in the sequence

- **Blocked by:** T7 — Add the interactive prompt package (text, select, confirm), T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Blocks:** T14 — Run the profile suite on six OS/arch targets and time profile commands · **Wave:** 5 (after its deps).
- **Lane:** shares `internal/cli/profile/profile.go` with T8, T9, T10, T12, T13 — serialized.

## Why (user story)

> **As an** Engineer
> **I want** to switch the current profile
> **so that** commands without an explicit profile target the environment I am working on.
>
> — `spec.md §4, US-03, verbatim` · full text: [spec.md](../spec.md)

Lets the Engineer switch the current profile and warns when a flag or variable still overrides it.

## Inlined context

> alt name not found → refusal, current profile unchanged, list of names
> else found → persists current pointer, atomic replace → switched
>   alt a higher-priority source is active (profile flag, address flag or variable, profile variable) → confirmation plus warning naming the overriding source
>   else no override → confirmation
>
> — `sad.md §6, Flow 5, abridged` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `profile_file.current` | string | name of an existing profile, stored as stored | written |

— `data-model.md §Entities, profile_file, abridged` · full text: [data-model.md](../data-model.md)

## API contract

- "Higher source active" = any of `--profile`, `--base-url`, `XME_BASE_URL`, `XME_PROFILE` set (empty = unset); use `Sources.HighestActive()` (T6).
- Table: `Current profile is now "stage"` + stderr `Warning: XME_PROFILE=dev overrides the current profile for commands in this shell`.
- JSON: `{ "profile": Profile, "overridden_by": <source>|null, "warnings": [{"code":"profile.current_overridden",…}] }`.

| `reason` | `code` | Exit | When |
|---|---|---|---|
| `profile.input_missing` | `usage` | 2 | name / address missing without `--interactive` |
| `profile.not_found` | `not_found` | 4 | named profile missing (arg, `--profile`, `XME_PROFILE`, dangling current) |
| `profile.file_unreadable` | `error` | 1 | permission / IO error reading the file |
| `profile.file_malformed` | `error` | 1 | bad YAML, missing `version`, case-colliding names |
| `profile.file_version_unsupported` | `error` | 1 | `version` > 1 |
| `profile.file_write_failed` | `error` | 1 | temp write / fsync / rename failed; target file untouched |

— `contracts/cli.md §3.4, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-06 — happy path

> **Given** profiles "dev" and "stage" exist and "dev" is current
> **When** the Engineer switches to "stage"
> **Then** the system confirms, and later commands that name no profile and set no override target "stage"; if a higher-priority source is active, the system warns and names that source
>
> — `spec.md §5, AC-06, verbatim` · full text: [spec.md](../spec.md)

### AC-07 — error

> **Given** no profile named "qa" exists
> **When** the Engineer switches to "qa"
> **Then** the system refuses, keeps the current profile unchanged, and lists the existing profile names
>
> — `spec.md §5, AC-07, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `use.go` options struct + run — `internal/cli/profile/use.go`
- [ ] Register — `internal/cli/profile/profile.go`
- [ ] testscript: switch, `XME_PROFILE` override warning (table + json `overridden_by`), `qa` not found exit 4 lists names and current unchanged — `internal/cli/testdata/script/profile_use.txtar`

## Edge cases

| Case | Behaviour |
|---|---|
| `use STAGE` stored as `stage` | current stored as `stage` |
| `--profile dev` on the same command | switch succeeds; warning names `--profile` |

## Definition of Done

- [ ] `profile_use.txtar` passes covering AC-06, AC-07
- [ ] lint + vet clean
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
