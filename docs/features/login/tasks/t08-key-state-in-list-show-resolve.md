---
id: T8
title: "Show key state, tail and source in profile list, show and resolve; warn profile.key_unused"
layer: "ports"
deps: ["T3", "T5"]
blocks: ["T9"]
acs: ["AC-08"]
files_hint: ["internal/cli/profile/add.go", "internal/cli/profile/list.go", "internal/cli/profile/list_test.go", "internal/cli/profile/show.go", "internal/cli/profile/resolve.go", "internal/cli/profile/use.go", "internal/cli/profile/use_test.go", "internal/cli/profile/remove.go", "internal/cli/testdata/script/profile_list.txtar", "internal/cli/testdata/script/profile_resolve.txtar"]
owner: "CLI lead"
estimate: "M"
context_budget: "S"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T8 — Show key state, tail and source in profile list, show and resolve; warn profile.key_unused

## Place in the sequence

- **Blocked by:** T3 — Retire CredentialStore and back remove --dry-run with the entry's key, T5 — Choose the key in config.Resolver: flag > stored > XME_API_KEY, with source and state · **Blocks:** T9 — Add the key step to profile add --interactive and the profile.key_not_saved warning · **Wave:** 4.
- **Lane:** shares `internal/cli/profile/remove.go` with T3; shares `internal/cli/profile/add.go` with T4; shares `internal/cli/profile/add.go` with T9 — serialized.

## Why (user story)

> **As an** Engineer or AI agent **I want** to see whether a profile has a stored key, its last 4 characters, and which key source a command used **so that** I can tell why a command is or is not authenticated and which key is set without the key ever being displayed in full.
>
> — `spec.md §4, US-04, verbatim` · full text: [spec.md](../spec.md)

It shows whether a key is set, its last 4 characters and which source a command used, never more.

## Inlined context

> alt list or show → load profiles; derive key state per profile (Flow 6); names, addresses, key state, tail if stored and longer than 8; table or machine-readable output, no other key characters
> else resolve → resolve target (Flow 1); environment, key source, key state, chosen key; compute tail of the chosen key; identity, address, source, state, tail (none if 8 or fewer), invalid key gives source none and succeeds
>
> — `sad.md §6, Flow 4, abridged` · full text: [sad.md](../sad.md)

> **Hard rule:**
> 0 occurrences of a test key (or any 6+ character substring of it) in stdout or stderr across the whole profile and resolve test suite, all formats, all error paths; the only allowed key characters are the last-4 tail in list, show and resolve data output (AC-08)
>
> — `spec.md §6, NFR Key leakage, verbatim` · full text: [spec.md](../spec.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. (No database in this repo; the profile file format is untouched by this task.) Reads `profile.api_key` key state (T2) and `environment.key_source` / `key_state` (T5).

## API contract

> | Schema | Field | Type |
> |---|---|---|
> | `Profile` | `key` | `ProfileKey` |
> | `ProfileKey` | `state` | enum `stored` \| `invalid` \| `none` |
> | | `tail` | string (4 chars) \| null — when `state` = `stored` and the key is longer than 8 characters; else `null` |
> | `Environment` | `key` | `EnvironmentKey` |
> | `EnvironmentKey` | `source` | enum `flag` \| `stored` \| `env` \| `none` |
> | | `state` | enum `stored` \| `invalid` \| `none`; `none` for ad-hoc |
> | | `tail` | string (4 chars) \| null — of the **chosen** key when longer than 8 characters, any source |
>
> List table: `CURRENT  NAME  BASE URL  KEY` with `stored …dev1`, `none`, `invalid`. Show adds `KEY  stored …dev1`. Resolve `KEY` row: `<source> …<tail>` (`flag`, `stored`, `XME_API_KEY`), `none`, or `none (stored key invalid)`.
> list/show/use/remove: `--api-key` given → warning `profile.key_unused` ("--api-key is not used by this command"), exit unchanged. resolve: `--api-key` is used (source `flag`), never warned. `create_date` is not shown.
>
> — `contracts/cli.md §4 + §3.2-3.6 + §5 warning codes, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-08 (US-04) — happy path

> **Given** profiles "dev" (key stored) and "prod" (no key)
> **When** an Engineer or AI agent lists, shows or resolves profiles, in table or machine-readable format
> **Then** each profile shows its key state (stored, invalid or none) and, for a stored key, only its last 4 characters (none for a key of 8 characters or fewer, for every key source); an invalid key (AC-14) shows no tail; an ad-hoc target's key state is none; the resolved environment shows the key source (flag, stored, environment variable or none), the key state, and the last 4 characters of the chosen key whatever its source; resolving a profile with an invalid key and no key flag succeeds with key source none (with the key flag, the flag is the source); no other part of the key ever appears
>
> — `spec.md §5, AC-08, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add `key` (`state`, `tail`) to the shared profile JSON view and the KEY column/row — `internal/cli/profile/add.go` (view struct), `list.go`, `show.go`
- [ ] Add `key` (`source`, `state`, `tail`) to the resolve JSON and the KEY table row — `internal/cli/profile/resolve.go`
- [ ] Add warning `profile.key_unused` when `Sources().APIKeyFlag != ""` — `list.go`, `show.go`, `use.go`, `remove.go`
- [ ] Unit tests + txtar for each state and each key source, table and JSON — `list_test.go`, `use_test.go`, `testdata/script/profile_list.txtar`, `profile_resolve.txtar`

## Edge cases

| Case | Behaviour |
|---|---|
| Stored key of 8 characters or fewer | `stored`, `tail: null`, table `stored` without tail |
| Invalid stored key | `invalid`, no tail; resolve without flag: source `none`, succeeds |
| Ad-hoc target in resolve | state `none`, source `flag` or `env`, tail of that key |
| `--api-key` on resolve | source `flag`, no `profile.key_unused` warning |
| `XME_API_KEY` set on list | no warning (only the flag warns) |

## Definition of Done

- [ ] list/show/resolve/use tests and the two txtar scripts pass
- [ ] JSON shapes match contracts/cli.md §4 field for field
- [ ] every Hard Rule inlined above still holds
- [ ] lint + vet clean
