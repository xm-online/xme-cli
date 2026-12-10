---
id: T9
title: "Implement `xme profile add <name> <base-url>`"
layer: "ports"
deps: ["T7", "T8"]
blocks: ["T14"]
acs: ["AC-01", "AC-01b", "AC-02", "AC-02b", "AC-03", "AC-05b"]
files_hint: ["internal/cli/profile/add.go", "internal/cli/profile/profile.go", "internal/cli/testdata/script/profile_add.txtar"]
owner: "<TBD lead>"
estimate: "M"
context_budget: "M"
status: "todo"
---

# T9 — Implement `xme profile add <name> <base-url>`

## Place in the sequence

- **Blocked by:** T7 — Add the interactive prompt package (text, select, confirm), T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Blocks:** T14 — Run the profile suite on six OS/arch targets and time profile commands · **Wave:** 5 (after its deps).
- **Lane:** shares `internal/cli/profile/profile.go` with T8, T10, T11, T12, T13 — serialized.

## Why (user story)

> **As an** Engineer
> **I want** to add a named profile with its environment's gateway address
> **so that** I can target that environment by name.
>
> — `spec.md §4, US-01, verbatim` · full text: [spec.md](../spec.md)

Delivers the add command end to end, flags-only and interactive.

## Inlined context

> Each command has **one options struct** filled by flags, and one `run<Cmd>(deps, opts)` function.
> `--interactive` runs prompts (`internal/prompt`) that fill **the same struct**; the same run function executes. No separate interactive implementation.
> Without `--interactive`, missing required input fails with `clierr.Usage` (exit 2). Never prompt implicitly.
> Destructive commands: confirmation under `--interactive`, `--yes` otherwise, and support `--dry-run`.
> Dependencies (streams, config, token source, API client factory) come through `Deps`; no package globals.
>
> — `CLAUDE.md §Command shape, verbatim` · full text: [CLAUDE.md](../../../../CLAUDE.md)

> | Output | Data on stdout (`table`/`json`); target diagnostic and http warning on stderr in table mode only; nothing extra in JSON mode | spec AC-17, here |
> | Input modes | One options struct per profile command; `--interactive` fills missing name/address via prompts; `remove` needs confirmation / `--yes`, supports `--dry-run` | root ADR-0002, CLAUDE.md |
>
> — `sad.md §8, crosscutting rows Output + Input modes, verbatim` · full text: [sad.md](../sad.md)

> `add` takes the address as a positional argument, not a flag: the persistent `--base-url` flag means "ad-hoc target" on every command and must not be overloaded.
>
> — `contracts/cli.md §1, verbatim` · full text: [cli.md](../contracts/cli.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `profile.name` | string | required, `[A-Za-z0-9_-]{1,64}`, unique case-insensitive; stored as typed | written |
| `profile.base_url` | string | required, absolute `http`/`https`, host, optional port and path; no userinfo, query or fragment; stored normalized | written (normalized) |

— `data-model.md §Entities, profile, abridged` · full text: [data-model.md](../data-model.md)

## API contract

- Missing args flags-only → `profile.input_missing` listing every missing value; `--interactive` → text prompts with the same validation.
- Table: `Added profile "dev" (https://dev.xme.example.test), now current`
- JSON: `{ "profile": { "name", "base_url", "current" }, "warnings": [] }`
- Warnings: `profile.insecure_address` (http), `profile.file_upgraded`.

| `reason` | `code` | Exit | When |
|---|---|---|---|
| `profile.input_missing` | `usage` | 2 | name / address missing without `--interactive` |
| `profile.invalid_name` | `usage` | 2 | name fails §6 |
| `profile.invalid_address` | `usage` | 2 | address fails §6 (add) |
| `profile.name_taken` | `conflict` | 5 | case-insensitive duplicate |
| `profile.file_unreadable` | `error` | 1 | permission / IO error reading the file |
| `profile.file_malformed` | `error` | 1 | bad YAML, missing `version`, case-colliding names |
| `profile.file_version_unsupported` | `error` | 1 | `version` > 1 |
| `profile.file_write_failed` | `error` | 1 | temp write / fsync / rename failed; target file untouched |

— `contracts/cli.md §3.1, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-01 — happy path

> **Given** an Engineer with no profile named "dev"
> **When** the Engineer adds profile "dev" with a valid gateway address
> **Then** the system saves the profile, confirms it, and makes it the current profile if no current profile existed
>
> — `spec.md §5, AC-01, verbatim` · full text: [spec.md](../spec.md)

### AC-01b — error

> **Given** an Engineer adding a profile without a name or without an address
> **When** the command runs without interactive mode
> **Then** the system fails as a usage error listing what is missing; in interactive mode it asks for the missing values, validates them the same way, and then adds the profile
>
> — `spec.md §5, AC-01b, verbatim` · full text: [spec.md](../spec.md)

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

### AC-03 — domain invariant

> **Given** a profile named "dev" already exists
> **When** the Engineer adds a profile named "dev" or "Dev"
> **Then** the system blocks it, leaves the existing profile unchanged, and explains that profile names are unique regardless of letter case
>
> — `spec.md §5, AC-03, verbatim` · full text: [spec.md](../spec.md)

### AC-05b — domain invariant

> **Given** a valid profile file in an older format version, or one edited by hand
> **When** a newer xme reads it
> **Then** the system uses it without changing it; the first change made through the CLI saves it in the current format and tells the user the file was upgraded
>
> — `spec.md §5, AC-05b, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `addOptions{Name, BaseURL}` + `runAdd(deps, opts)`; positional args fill opts; `--interactive` prompts only for empty fields — `internal/cli/profile/add.go`
- [ ] Register in group — `internal/cli/profile/profile.go`
- [ ] testscript: happy (table + json), `Dev` conflict exit 5, invalid name/address exit 2, missing args exit 2 with both names listed, http warning, older-format upgrade notice — `internal/cli/testdata/script/profile_add.txtar`
- [ ] Unit test of the interactive path with the fake prompter

## Edge cases

| Case | Behaviour |
|---|---|
| only `<name>` given, no `--interactive` | exit 2, message names `base-url`; no prompt |
| `--base-url` given instead of positional | exit 2 `profile.input_missing` (global flag is not the add address) |
| http address, json mode | warning in `warnings`, stderr empty |

## Definition of Done

- [ ] `profile_add.txtar` passes, covering every listed AC
- [ ] Interactive unit test passes with fake prompter
- [ ] lint + vet clean
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
