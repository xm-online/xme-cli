---
id: T12
title: "Implement `xme profile remove <name>` with --yes and --dry-run"
layer: "ports"
deps: ["T7", "T8"]
blocks: ["T14"]
acs: ["AC-08", "AC-09", "AC-10"]
files_hint: ["internal/cli/profile/remove.go", "internal/cli/profile/profile.go", "internal/cli/testdata/script/profile_remove.txtar"]
owner: "<TBD lead>"
estimate: "M"
context_budget: "M"
status: "todo"
---

# T12 — Implement `xme profile remove <name>` with --yes and --dry-run

## Place in the sequence

- **Blocked by:** T7 — Add the interactive prompt package (text, select, confirm), T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Blocks:** T14 — Run the profile suite on six OS/arch targets and time profile commands · **Wave:** 5 (after its deps).
- **Lane:** shares `internal/cli/profile/profile.go` with T8, T9, T10, T11, T13 — serialized.

## Why (user story)

> **As an** Engineer
> **I want** to remove a profile I no longer need, safely
> **so that** stale environments and their stored credentials do not linger.
>
> — `spec.md §4, US-04, verbatim` · full text: [spec.md](../spec.md)

Delivers safe removal with confirmation, preview and credential discard.

## Inlined context

> Each command has **one options struct** filled by flags, and one `run<Cmd>(deps, opts)` function.
> `--interactive` runs prompts (`internal/prompt`) that fill **the same struct**; the same run function executes. No separate interactive implementation.
> Without `--interactive`, missing required input fails with `clierr.Usage` (exit 2). Never prompt implicitly.
> Destructive commands: confirmation under `--interactive`, `--yes` otherwise, and support `--dry-run`.
> Dependencies (streams, config, token source, API client factory) come through `Deps`; no package globals.
>
> — `CLAUDE.md §Command shape, verbatim` · full text: [CLAUDE.md](../../../../CLAUDE.md)

> | `--dry-run` | Reports the profile and whether stored credentials exist (`CredentialStore.Has`); changes nothing. Wins over `--yes`. |
> | `--interactive` | Confirmation prompt naming the profile and address; "no" → exit 0, nothing changed. |
> | `--yes` | Removes without prompting. |
> | none of the above | usage `profile.confirmation_required`, explains `--yes` |
>
> — `contracts/cli.md §3.5, modes table, verbatim` · full text: [cli.md](../contracts/cli.md)

> `config` defines `Identity {Kind, Name, Address}` and `CredentialStore { Has(Identity) (bool, error); Discard(Identity) error }`; profile remove calls `Discard`, `remove --dry-run` calls `Has` (spec AC-08); step 2 wires `NoopCredentialStore` (Has → false). Dependency direction stays `auth → config`.
>
> — `adr/0002, Option 1 + Decision outcome, abridged` · full text: [0002-define-credential-store-contract-in-config-with-no-op-until-login.md](../adr/0002-define-credential-store-contract-in-config-with-no-op-until-login.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `profile_file.version` | integer | required, `1` for this format | unchanged |
| `profile_file.current` | string | optional; empty or the name of an existing profile (case-insensitive match) | cleared if it pointed at the removed profile |
| `profile_file.profiles` | list of `profile` | optional; absent = empty; insertion order | profile removed |

— `data-model.md §Entities, profile_file, abridged` · full text: [data-model.md](../data-model.md)

## API contract

- Table: `Removed profile "old" (https://old.xme.example.test)`; when current, stderr `Warning: no current profile; name one with --profile or run "xme profile use <name>"`. Dry run: `Would remove profile "old" (…) and its stored credentials` (clause only when present).
- JSON: `{ "removed": {"name","base_url","was_current"}, "dry_run": bool, "credentials_stored": bool|null, "warnings": [] }`; warning `profile.current_cleared`.

| `reason` | `code` | Exit | When |
|---|---|---|---|
| `profile.confirmation_required` | `usage` | 2 | remove without `--yes` / `--dry-run` / `--interactive` |
| `profile.input_missing` | `usage` | 2 | name / address missing without `--interactive` |
| `profile.not_found` | `not_found` | 4 | named profile missing (arg, `--profile`, `XME_PROFILE`, dangling current) |
| `profile.credentials_not_discarded` | `error` | 1 | profile removed, discard failed |
| `profile.file_unreadable` | `error` | 1 | permission / IO error reading the file |
| `profile.file_malformed` | `error` | 1 | bad YAML, missing `version`, case-colliding names |
| `profile.file_version_unsupported` | `error` | 1 | `version` > 1 |
| `profile.file_write_failed` | `error` | 1 | temp write / fsync / rename failed; target file untouched |

— `contracts/cli.md §3.5, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-08 — happy path

> **Given** profile "old" exists
> **When** the Engineer removes it, confirming interactively or passing the explicit confirmation flag
> **Then** the system removes the profile and confirms; with the dry-run flag it only reports the profile and any stored credentials that would be removed and changes nothing; without confirmation in flags-only mode it refuses and explains the confirmation flag
>
> — `spec.md §5, AC-08, verbatim` · full text: [spec.md](../spec.md)

### AC-09 — domain invariant

> **Given** "dev" is the current profile
> **When** the Engineer removes "dev"
> **Then** the system removes it, clears the current profile, and tells the Engineer that commands now need a profile named explicitly until another one is chosen
>
> — `spec.md §5, AC-09, verbatim` · full text: [spec.md](../spec.md)

### AC-10 — cross-context

> **Given** credentials from login are stored for profile "old"
> **When** the Engineer removes "old"
> **Then** the system discards those credentials in the same operation, so re-adding a profile with the same name and address starts logged out; if discarding fails, the profile is still removed, the Engineer is warned what was left behind, and the command reports failure; login (step 3) must provide this discard
>
> — `spec.md §5, AC-10, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `removeOptions{Name, Yes, DryRun}` + `runRemove` — `internal/cli/profile/remove.go`
- [ ] Register — `internal/cli/profile/profile.go`
- [ ] testscript: no confirmation exit 2, `--yes` removes, `--dry-run` leaves file bytes unchanged, removing current prints cleared warning — `internal/cli/testdata/script/profile_remove.txtar`
- [ ] Unit test with failing fake `CredentialStore`: profile gone, exit 1, `profile.credentials_not_discarded`; interactive confirm yes/no with fake prompter

## Edge cases

| Case | Behaviour |
|---|---|
| `--dry-run --yes` | dry run only |
| interactive, answer no | exit 0, nothing changed |
| remove then re-add same name+address | starts logged out (Has false with noop/fake after discard) |

## Definition of Done

- [ ] `profile_remove.txtar` passes covering AC-08, AC-09
- [ ] AC-10 unit test with failing discard passes
- [ ] lint + vet clean
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
