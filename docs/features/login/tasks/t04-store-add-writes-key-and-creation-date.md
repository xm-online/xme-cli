---
id: T4
title: "Make ProfileStore.Add write the key and create_date from an injected clock"
layer: "app"
deps: ["T3"]
blocks: ["T9"]
acs: ["AC-15", "AC-01"]
files_hint: ["internal/config/store.go", "internal/config/store_test.go", "internal/cli/root.go", "internal/cli/profile/profile.go", "internal/cli/profile/add.go", "cmd/xme/main.go"]
owner: "CLI lead"
estimate: "S"
context_budget: "M"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T4 — Make ProfileStore.Add write the key and create_date from an injected clock

## Place in the sequence

- **Blocked by:** T3 — Retire CredentialStore and back remove --dry-run with the entry's key · **Blocks:** T9 — Add the key step to profile add --interactive and the profile.key_not_saved warning · **Wave:** 4.
- **Lane:** shares `internal/cli/root.go` +2 with T3; shares `internal/cli/root.go` with T6; shares `internal/cli/profile/add.go` with T8; shares `internal/cli/profile/add.go` +1 with T9; shares `internal/cli/root.go` with T10 — serialized.

## Why (user story)

> **As an** Engineer (interactive, with the API key from XME Admin UI entered right after the name and address) or AI agent (flags-only, without a key) **I want** to add a profile whose entry records when it was added **so that** later commands against that profile authenticate without me handling the key again.
>
> — `spec.md §4, US-01, verbatim` · full text: [spec.md](../spec.md)

It persists the entry exactly as the spec fixes it: name, address, key when saved, and the creation date.

## Inlined context

> `store.go` Add(profile, key) writes key + create_date from Deps.Now (RFC 3339 UTC); Remove drops the entry (key with it)
>
> — `sad.md §5, internal/config/store.go, abridged` · full text: [sad.md](../sad.md)

> Clock | `create_date` from `Deps.Now`, written as RFC 3339 UTC; never back-filled | root ADR-0002 (no globals), here
>
> — `sad.md §8, Clock row, verbatim` · full text: [sad.md](../sad.md)

> Store->>File: write entry name, address, key, creation date (UTC), atomic, 0600
>
> — `sad.md §6, Flow 2, abridged` · full text: [sad.md](../sad.md)

> **Hard rule:**
> Environment-targeting commands obtain the environment only via `cli.ResolveTarget(cmd, deps, g)`; no command group resolves profiles, addresses or env vars itself.
> Dependencies (streams, config, token source, API client factory) come through `Deps`; no package globals.
>
> — `CLAUDE.md §Command shape, bullets 5-6, verbatim` · full text: [CLAUDE.md](../../../../CLAUDE.md)

> **Hard rule:**
> profile folder owner-only (`0700`), file and any temporary save file owner-only (`0600`) on 100% of runs; 0 leftover temporary files after an interrupted save is followed by any command
>
> — `spec.md §6, NFR File protection, verbatim` · full text: [spec.md](../spec.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `api_key` | string | optional; written only by interactive add, trimmed, one unbroken line | added. Absent or blank → key state `none`. Non-string or breaking the key rules after trimming → `invalid` for this profile only; the file still loads (spec AC-14). Hand-replaced or hand-added text that passes the rules → `stored` (spec AC-15) |
| `create_date` | string, RFC 3339 UTC timestamp | optional; written by every add (interactive and flags-only) from `Deps.Now` | added. Never back-filled for older entries; missing or unparsable → ignored, never an error; appears in no output (spec AC-15) |
| *(unknown keys)* | any | preserved on rewrite | unchanged |

— `data-model.md §Entities, profile, abridged` · full text: [data-model.md](../data-model.md)

## API contract

Internal — no API surface (the add command output is T8/T9).

## Acceptance criteria

### AC-15 (US-01) — domain invariant

> **Given** an Engineer or AI agent adds a profile, in interactive or flags-only mode
> **When** the profile is saved
> **Then** add writes only the name, the address, the key when one was saved, and the date and time the profile was added (UTC); other keys already present in an entry are kept on rewrite, as in env-profiles; the date appears in no output, is never filled in for entries saved before this release, and a missing or unreadable date is ignored, never an error; a key replaced or added by hand in an entry counts as a stored key and is used when it meets the key rules of AC-02 after the same trimming, otherwise AC-14 applies
>
> — `spec.md §5, AC-15, verbatim` · full text: [spec.md](../spec.md)

### AC-01 (US-01) — happy path

> **Given** an Engineer adding profile "dev" in interactive mode
> **When** they give the name, then the address, then paste the API key at the hidden key prompt
> **Then** the system saves the profile with its key, confirms the profile was added with a key stored, and never shows the key on screen; interactive add does not finish without a key (an empty answer is asked again, per AC-02); the hidden key prompt is always shown in interactive mode, even when the name and address were given up front, and a key given by flag is never saved (the same warning as AC-03 is returned); a key piped on input instead of typed is accepted the same way; the name, address, duplicate-name and file checks run before the key prompt, so no key is asked for an add that cannot succeed; aborting at the key prompt saves nothing
>
> — `spec.md §5, AC-01, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `ProfileStore` takes a clock (`func() time.Time`); `Add(name, rawURL, key string)` writes `api_key` only when `key != ""` and always `create_date` as `now().UTC().Format(time.RFC3339)` — `internal/config/store.go`
- [ ] Add `Now func() time.Time` to `cli.Deps` and pass it to `NewProfileStore`; nil defaults to `time.Now` — `internal/cli/root.go`, `internal/cli/profile/profile.go`
- [ ] Set `Now: time.Now` in the production deps — `cmd/xme/main.go`
- [ ] Callers of `Add` (flags-only add) pass an empty key until T8 — `internal/cli/profile/add.go` (one-line call change only)
- [ ] Tests with a fixed clock: key written/omitted, create_date format, existing entries never get a create_date — `internal/config/store_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| Flags-only add (empty key) | entry has `create_date`, no `api_key` |
| Existing entries without `create_date` | never back-filled on any rewrite |
| Clock in a non-UTC zone | written in UTC with `Z` suffix |

## Definition of Done

- [ ] `internal/config/store_test.go` passes with a fixed clock
- [ ] every Hard Rule inlined above still holds
- [ ] lint + vet clean
