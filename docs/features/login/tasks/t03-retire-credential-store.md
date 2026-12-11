---
id: T3
title: "Retire CredentialStore and back remove --dry-run with the entry's key"
layer: "app"
deps: ["T2"]
blocks: ["T4", "T8", "T12"]
acs: ["AC-10"]
files_hint: ["internal/config/identity.go", "internal/config/identity_test.go", "internal/config/store.go", "internal/config/store_test.go", "internal/config/errors.go", "internal/cli/root.go", "internal/cli/profile/remove.go", "internal/cli/profile/remove_test.go", "internal/cli/testdata/script/profile_remove.txtar"]
owner: "CLI lead"
estimate: "M"
context_budget: "S"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T3 — Retire CredentialStore and back remove --dry-run with the entry's key

## Place in the sequence

- **Blocked by:** T2 — Load and keep api_key and create_date in the v1 profile file; file errors without parser text · **Blocks:** T4 — Make ProfileStore.Add write the key and create_date from an injected clock, T8 — Show key state, tail and source in profile list, show and resolve; warn profile.key_unused, T12 — Pin every error reason to its exit code and close the env-profiles carried test gaps · **Wave:** 3.
- **Lane:** shares `internal/cli/root.go` +2 with T4; shares `internal/config/errors.go` with T5; shares `internal/cli/root.go` with T6; shares `internal/cli/profile/remove.go` with T8; shares `internal/config/store.go` with T9; shares `internal/cli/root.go` with T10 — serialized.

## Why (user story)

> **As an** Engineer **I want** removing a profile to remove its key **so that** no key is left behind on my machine or a shared runner.
>
> — `spec.md §4, US-05, verbatim` · full text: [spec.md](../spec.md)

It makes removing a profile remove its key by construction (one write) and makes the dry run read the entry instead of a no-op store.

## Inlined context

> **Chosen:** Option 1. With the key inside the entry there is no second store that can fail, so the interface and its error branch would only carry an unreachable path. Retiring it supersedes env-profiles ADR-0002.
> Option 1 = **Retire** — delete `CredentialStore`, `NoopCredentialStore`, `Deps.Creds` and the `credentials_not_discarded` reason and branch; dry-run reads the entry.
>
> — `adr/0001, Decision outcome + Option 1, verbatim` · full text: [adr](../adr/)

> `Identity` stays (resolve output uses it); the dry-run JSON field `credentials_stored` keeps its name, now backed by the entry
>
> — `adr/0001, Consequences Neutral, verbatim` · full text: [adr](../adr/)

> alt name not found → not found naming the profile
> else dry run → profile and whether a stored key would be removed (read from the entry); preview, nothing changed
> else confirmed → persists profiles without the entry (key goes with it), atomic replace, temp file removed; confirmation
> Postcondition: no copy of the key left in the profile folder
>
> — `sad.md §6, Flow 5, abridged` · full text: [sad.md](../sad.md)

**Compile-coupled:** deleting `CredentialStore` and changing `NewProfileStore` breaks `internal/cli/root.go` and `remove.go`; this task changes all of them in one green commit (tasks skill step 5).

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Change |
|---|---|
| `profile` entry (incl. `api_key`) | read-only: dry run reads the key state; remove drops the whole entry |

— `data-model.md §Format versioning, Writes paragraph, abridged`: "Removing a profile drops its entry, so the key goes in the same write (spec AC-10)." · full text: [data-model.md](../data-model.md)

## API contract

> - The entry is removed in one atomic write, its key with it; no `CredentialStore` (ADR-0001).
> - `--dry-run`: `credentials_stored` = `true` when the entry's key state is `stored` or `invalid` (a key would be removed), else `false`. Table: `Would remove profile "old" (https://old.xme.example.test) and its stored key`.
> - Outcome row "Removed, credential discard failed / `profile.credentials_not_discarded`" is **removed**.
>
> — `contracts/cli.md §3.5, bullets 1-3, verbatim` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-10 (US-05) — cross-context

> **Given** profile "old" has a stored key
> **When** the Engineer removes "old" (with confirmation), or previews removal with the dry-run flag
> **Then** removal deletes the profile and its key together, leaving no copy of the key in the profile folder; the dry run reports that a stored key would be removed and changes nothing
>
> — `spec.md §5, AC-10, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Delete `CredentialStore`, `NoopCredentialStore` and `Identity.Key()` if nothing else uses it; keep `Identity` — `internal/config/identity.go`, `identity_test.go`
- [ ] `NewProfileStore(dir)` without creds; `Remove` dry run sets `CredentialsStored` from the entry's key state (`stored` or `invalid` → true); delete the discard call and its error branch — `internal/config/store.go`, `store_test.go`
- [ ] Delete `ReasonCredentialsNotDiscarded` — `internal/config/errors.go`
- [ ] Remove `Deps.Creds` and its use — `internal/cli/root.go`
- [ ] Drop the not-discarded branch; dry-run table text adds "and its stored key" when `credentials_stored` is true — `internal/cli/profile/remove.go`, `remove_test.go`
- [ ] Update the dry-run expectation — `internal/cli/testdata/script/profile_remove.txtar`

## Edge cases

| Case | Behaviour |
|---|---|
| Dry run on a profile with key state `none` | `credentials_stored: false`, table without "and its stored key" |
| Dry run on a profile with an `invalid` key | `credentials_stored: true` (a key would be removed) |
| Remove interrupted mid-save | file unchanged, no leftover temp file (existing atomic save) |
| Name not found | `profile.not_found`, unchanged |

## Definition of Done

- [ ] `go build ./...` and `go test ./internal/config/... ./internal/cli/...` pass
- [ ] `grep -rn CredentialStore internal/` returns nothing
- [ ] removal test: after remove, no file in the profile folder contains the test key
- [ ] every Hard Rule inlined above still holds
- [ ] lint + vet clean
