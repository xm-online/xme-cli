---
id: T10
title: "Implement `xme profile list` and `xme profile show <name>`"
layer: "ports"
deps: ["T7", "T8"]
blocks: ["T14"]
acs: ["AC-04", "AC-04b", "AC-05"]
files_hint: ["internal/cli/profile/list.go", "internal/cli/profile/show.go", "internal/cli/profile/profile.go", "internal/cli/testdata/script/profile_list.txtar"]
owner: "<TBD lead>"
estimate: "S"
context_budget: "M"
status: "todo"
---

# T10 — Implement `xme profile list` and `xme profile show <name>`

## Place in the sequence

- **Blocked by:** T7 — Add the interactive prompt package (text, select, confirm), T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Blocks:** T14 — Run the profile suite on six OS/arch targets and time profile commands · **Wave:** 5 (after its deps).
- **Lane:** shares `internal/cli/profile/profile.go` with T8, T9, T11, T12, T13 — serialized.

## Why (user story)

> **As an** Engineer
> **I want** to list and inspect profiles and see which one is current
> **so that** I know where my commands will go.
>
> — `spec.md §4, US-02, verbatim` · full text: [spec.md](../spec.md)

Lets the Engineer see profiles and which one is current, in table or JSON.

## Inlined context

> alt file unreadable, malformed or newer format → error naming file and problem, file untouched
> else loaded or absent → profiles and current pointer (none if absent)
>   alt show, name not found → not found naming the profile
>   else list or show found → table or machine-readable output
>
> — `sad.md §6, Flow 4, abridged` · full text: [sad.md](../sad.md)

> | Output | Data on stdout (`table`/`json`); target diagnostic and http warning on stderr in table mode only; nothing extra in JSON mode | spec AC-17, here |
> | Input modes | One options struct per profile command; `--interactive` fills missing name/address via prompts; `remove` needs confirmation / `--yes`, supports `--dry-run` | root ADR-0002, CLAUDE.md |
>
> — `sad.md §8, crosscutting rows Output + Input modes, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `profile_file.version` | integer | required, `1` for this format | read-only |
| `profile_file.current` | string | optional; empty or the name of an existing profile (case-insensitive match) | read-only |
| `profile_file.profiles` | list of `profile` | optional; absent = empty; insertion order | read-only |

— `data-model.md §Entities, profile_file, abridged` · full text: [data-model.md](../data-model.md)

## API contract

- list table: `CURRENT  NAME  BASE URL` with `*` on current; JSON `{ "profiles": [Profile…], "warnings": [] }` in insertion order; absent file → empty list, exit 0; dangling current marks no row.
- show table: `NAME / BASE URL / CURRENT yes|no`; JSON `{ "profile": Profile, "warnings": [] }`; missing `<name>` → `profile.input_missing`, `--interactive` → select prompt.

| `reason` | `code` | Exit | When |
|---|---|---|---|
| `profile.input_missing` | `usage` | 2 | name / address missing without `--interactive` |
| `profile.not_found` | `not_found` | 4 | named profile missing (arg, `--profile`, `XME_PROFILE`, dangling current) |
| `profile.file_unreadable` | `error` | 1 | permission / IO error reading the file |
| `profile.file_malformed` | `error` | 1 | bad YAML, missing `version`, case-colliding names |
| `profile.file_version_unsupported` | `error` | 1 | `version` > 1 |

— `contracts/cli.md §3.2-§3.3, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-04 — happy path

> **Given** profiles "dev" and "prod" exist and "dev" is current
> **When** the Engineer lists profiles
> **Then** the system shows each profile name and address and marks "dev" as current, in the table or machine-readable format the Engineer chose
>
> — `spec.md §5, AC-04, verbatim` · full text: [spec.md](../spec.md)

### AC-04b — happy path / error

> **Given** profile "dev" exists and no profile "qa" exists
> **When** the Engineer shows profile "dev", then profile "qa"
> **Then** the system shows the name, address and whether "dev" is current; for "qa" it fails as not found and names the missing profile
>
> — `spec.md §5, AC-04b, verbatim` · full text: [spec.md](../spec.md)

### AC-05 — error

> **Given** the profile file is unreadable, malformed, or was written by a newer xme version with an unknown format version
> **When** any role runs a command that reads saved profiles
> **Then** the system stops, names the file and the problem, and does not modify the file; a missing folder or file means no saved profiles, not an error
>
> — `spec.md §5, AC-05, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `list.go`, `show.go` with options structs + run functions — `internal/cli/profile/`
- [ ] Register both — `internal/cli/profile/profile.go`
- [ ] testscript: list table/json, empty home, malformed file exit 1 with path and unchanged bytes, show found/`qa` not found exit 4 — `internal/cli/testdata/script/profile_list.txtar`

## Edge cases

| Case | Behaviour |
|---|---|
| no `~/.xme-cli` | empty list, exit 0, folder not created |
| `show DEV` when `dev` stored | found, shows `dev` |
| file with `version: 2` | exit 1, names file, bytes unchanged |

## Definition of Done

- [ ] `profile_list.txtar` passes covering AC-04, AC-04b, AC-05
- [ ] lint + vet clean
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
