---
id: T5
title: "Implement the profile store: add, list, get, set current, remove"
layer: "app"
deps: ["T1", "T2", "T4"]
blocks: ["T8"]
acs: ["AC-01", "AC-03", "AC-04", "AC-04b", "AC-07", "AC-08", "AC-09", "AC-10"]
files_hint: ["internal/config/store.go", "internal/config/store_test.go"]
owner: "<TBD lead>"
estimate: "M"
context_budget: "M"
status: "todo"
---

# T5 — Implement the profile store: add, list, get, set current, remove

## Place in the sequence

- **Blocked by:** T1 — Add profile name and address rules with typed config errors, T2 — Define Identity and the CredentialStore contract with a no-op store, T4 — Load and atomically save the versioned profile file · **Blocks:** T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Wave:** 3 (after its deps).
- **Lane:** own lane.

## Why (user story)

> **As an** Engineer
> **I want** to add a named profile with its environment's gateway address
> **so that** I can target that environment by name.
>
> — `spec.md §4, US-01, verbatim` · full text: [spec.md](../spec.md)

> **As an** Engineer
> **I want** to remove a profile I no longer need, safely
> **so that** stale environments and their stored credentials do not linger.
>
> — `spec.md §4, US-04, verbatim` · full text: [spec.md](../spec.md)

Delivers the use-case layer behind every profile management command, including the credential discard on remove.

## Inlined context

> Engineer->>CLI: remove profile (confirmation, --yes or --dry-run)
> Store->>File: load, check profile exists
> alt dry run: Store->>Creds: has credentials for identity? → profile and credentials that would be removed
> else confirmed: Store->>File: write without profile, clear current if it was current; Store->>Creds: discard credentials for identity
>   alt discard failed → removed, credentials left behind → warning, exit 1
>   else ok → removed → confirmation
>
> — `sad.md §6, Critical flow 2, abridged` · full text: [sad.md](../sad.md)

> Service->>Service: validate name rules and address rules, normalize address
> alt invalid name or address → usage error, nothing saved
> Service->>Store: load profiles (absent file means none)
> alt name already exists, any letter case → conflict, existing profile unchanged
> else new name → persists profile (and current pointer if none), atomic replace, current format → added, became current or not, format upgraded or not
>
> — `sad.md §6, Flow 3, abridged` · full text: [sad.md](../sad.md)

> alt name not found → refusal, current profile unchanged, list of names
> else found → persists current pointer, atomic replace → switched
>
> — `sad.md §6, Flow 5, abridged` · full text: [sad.md](../sad.md)

> `config` defines `Identity {Kind, Name, Address}` and `CredentialStore { Has(Identity) (bool, error); Discard(Identity) error }`; profile remove calls `Discard`, `remove --dry-run` calls `Has` (spec AC-08); step 2 wires `NoopCredentialStore` (Has → false). Dependency direction stays `auth → config`.
>
> — `adr/0002, Option 1 + Decision outcome, abridged` · full text: [0002-define-credential-store-contract-in-config-with-no-op-until-login.md](../adr/0002-define-credential-store-contract-in-config-with-no-op-until-login.md)

> | Errors and exit codes | `clierr`: invalid input / nothing selected / missing API key / remove without confirmation in flags-only mode → Usage (2); named profile missing → NotFound (4); duplicate name incl. case-insensitive collision → Conflict (5); unreadable/malformed/newer-format file → general (1) naming file and problem; credential discard failure after remove → general (1) with warning | CLAUDE.md, here |
>
> — `sad.md §8, crosscutting row Errors and exit codes, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `profile_file.version` | integer | required, `1` for this format | read |
| `profile_file.current` | string | optional; empty or the name of an existing profile (case-insensitive match) | written (add if none, use, remove clears) |
| `profile_file.profiles` | list of `profile` | optional; absent = empty; insertion order | written (add, remove) |

— `data-model.md §Entities, profile_file, abridged` · full text: [data-model.md](../data-model.md)

## API contract

Internal — no CLI surface. Results carry what T9-T12 render (`became_current`, `upgraded`, `was_current`, `credentials_stored`). Errors:

| `reason` | `code` | Exit | When |
|---|---|---|---|
| `profile.name_taken` | `conflict` | 5 | case-insensitive duplicate |
| `profile.not_found` | `not_found` | 4 | named profile missing (arg, `--profile`, `XME_PROFILE`, dangling current) |
| `profile.credentials_not_discarded` | `error` | 1 | profile removed, discard failed |
| `profile.file_write_failed` | `error` | 1 | temp write / fsync / rename failed; target file untouched |

— `contracts/cli.md §5, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-01 — happy path

> **Given** an Engineer with no profile named "dev"
> **When** the Engineer adds profile "dev" with a valid gateway address
> **Then** the system saves the profile, confirms it, and makes it the current profile if no current profile existed
>
> — `spec.md §5, AC-01, verbatim` · full text: [spec.md](../spec.md)

### AC-03 — domain invariant

> **Given** a profile named "dev" already exists
> **When** the Engineer adds a profile named "dev" or "Dev"
> **Then** the system blocks it, leaves the existing profile unchanged, and explains that profile names are unique regardless of letter case
>
> — `spec.md §5, AC-03, verbatim` · full text: [spec.md](../spec.md)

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

### AC-07 — error

> **Given** no profile named "qa" exists
> **When** the Engineer switches to "qa"
> **Then** the system refuses, keeps the current profile unchanged, and lists the existing profile names
>
> — `spec.md §5, AC-07, verbatim` · full text: [spec.md](../spec.md)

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

- [ ] `ProfileStore{dir, creds CredentialStore}` — `internal/config/store.go`
- [ ] `Add(name, rawURL)`: validate (T1), load, conflict on case-insensitive duplicate, append, set current if none, save; return profile, became-current, upgraded, insecure
- [ ] `List()`, `Get(name)` (case-insensitive, not found names the profile), `SetCurrent(name)` (not found lists existing names; stores name as stored)
- [ ] `Remove(name, dryRun)`: dry run → `creds.Has`; else save without profile, clear current if it matched, then `creds.Discard`; discard error → `profile.credentials_not_discarded` after the file write
- [ ] Unit tests with temp dir + recording fake `CredentialStore` (incl. failing Discard) — `internal/config/store_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| add `Dev` when `dev` exists | `profile.name_taken`, file unchanged |
| first add on empty/absent file | profile becomes current |
| use `qa` (missing) | `profile.not_found`, message lists existing names, current unchanged |
| remove current profile | `current` cleared, `was_current=true` |
| remove with failing Discard | profile removed from file, error `profile.credentials_not_discarded` |
| dry run | file bytes unchanged; `Has` called, `Discard` not called |

## Definition of Done

- [ ] Store unit tests pass for every AC listed and every edge case above
- [ ] Recording fake proves Discard is called once per confirmed remove and never on dry run
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
