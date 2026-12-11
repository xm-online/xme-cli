---
id: T2
title: "Load and keep api_key and create_date in the v1 profile file; file errors without parser text"
layer: "infra"
deps: ["T1"]
blocks: ["T3", "T5", "T10"]
acs: ["AC-15", "AC-14", "AC-09"]
files_hint: ["internal/config/file.go", "internal/config/file_test.go", "internal/config/testdata/"]
owner: "CLI lead"
estimate: "M"
context_budget: "M"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T2 — Load and keep api_key and create_date in the v1 profile file; file errors without parser text

## Place in the sequence

- **Blocked by:** T1 — Add stored-key rules, key state and key tail in config · **Blocks:** T3 — Retire CredentialStore and back remove --dry-run with the entry's key, T5 — Choose the key in config.Resolver: flag > stored > XME_API_KEY, with source and state, T10 — Redact every known key from errors, warnings and diagnostics · **Wave:** 2.
- **Lane:** shares `internal/config/file.go` with T10 — serialized.

## Why (user story)

> **As an** Engineer (interactive, with the API key from XME Admin UI entered right after the name and address) or AI agent (flags-only, without a key) **I want** to add a profile whose entry records when it was added **so that** later commands against that profile authenticate without me handling the key again.
>
> — `spec.md §4, US-01, verbatim` · full text: [spec.md](../spec.md)

It gives the persisted profile entry its two new optional fields and derives each profile's key state on load without ever failing the file for a bad key.

## Inlined context

> `file.go` Profile gains APIKey + CreateDate (optional, v1, unknown keys still kept); load checks key rules per profile; parse errors report line, profile and rule, never the parser's text (later narrowed: profile and rule when known, review-2026-12-11-2 R4)
>
> — `sad.md §5, internal/config/file.go, verbatim` · full text: [sad.md](../sad.md)

> On load: a blank or absent `api_key` → state none; a non-string value or a key breaking the key rules after trimming → state invalid (only that profile); otherwise → stored. `create_date` is an RFC 3339 UTC timestamp written by every add, never back-filled, ignored when missing or unparsable, shown in no output.
>
> — `adr/0002, Decision outcome, abridged` · full text: [adr](../adr/)

> Profile-file errors (unreadable, malformed, rejected) never embed the YAML parser's message, which can quote part of a value: they report the line, the profile name and the rule only, so a file that fails to parse cannot leak a key the run does not know (spec AC-09).
>
> — `sad.md §8, Secrets in output row, abridged` · full text: [sad.md](../sad.md)

> **Hard rule:**
> 100% of env-profiles v1 fixture files load unchanged; the file stays at version 1, the key and the creation date are optional fields; a file with stored keys loads with 0 errors in this release and in the shipped env-profiles release
>
> — `spec.md §6, NFR Format compatibility, verbatim` · full text: [spec.md](../spec.md)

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

Fixtures to add: `testdata/config/v1-with-keys.yaml` (stored, blank, invalid inner space, non-string key; valid and unparsable `create_date`), `testdata/config/v1-hand-edited-key.yaml` (key replaced and key added by hand). Keys are obvious test strings (`test-key-…`), addresses on `example.test`.

— `data-model.md §Test fixtures, abridged` · full text: [data-model.md](../data-model.md)

## API contract

Internal — no API surface. Changes the *message* of `profile.file_malformed` and the other `profile.file_*` errors only: "report the file, line, profile name and rule only, never the YAML parser's message (spec AC-09)" (later narrowed: profile name and rule when known, review-2026-12-11-2 R4; contracts/cli.md §5).

— `contracts/cli.md §5, Changed, verbatim` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-15 (US-01) — domain invariant

> **Given** an Engineer or AI agent adds a profile, in interactive or flags-only mode
> **When** the profile is saved
> **Then** add writes only the name, the address, the key when one was saved, and the date and time the profile was added (UTC); other keys already present in an entry are kept on rewrite, as in env-profiles; the date appears in no output, is never filled in for entries saved before this release, and a missing or unreadable date is ignored, never an error; a key replaced or added by hand in an entry counts as a stored key and is used when it meets the key rules of AC-02 after the same trimming, otherwise AC-14 applies
>
> — `spec.md §5, AC-15, verbatim` · full text: [spec.md](../spec.md)

### AC-14 (US-02) — error

> **Given** the entry of profile "dev" holds a stored key that breaks the key rules of AC-02 after the same trimming (edited by hand)
> **When** a command targets "dev" with no key flag, with or without the API key environment variable set
> **Then** the system does not present that key and the environment variable does not fill in; a command that calls the environment fails as an authentication problem, names the profile, says its stored key is invalid, and lists the remedies (re-add the profile with its key, or give a key with the key flag, which still wins over an invalid stored key); a blank stored key counts as no key (AC-06, AC-07 apply); other profiles keep working
>
> — `spec.md §5, AC-14, verbatim` · full text: [spec.md](../spec.md)

### AC-09 (US-04) — domain invariant

> **Given** a profile file with stored keys that is unreadable, malformed or rejected for any reason
> **When** any command reports the problem, in any format, or any command fails for any other reason, including an environment response that echoes the key back
> **Then** no message, warning or diagnostic quotes a key or part of one (the full value of every key known in the run, presented or stored, is removed before printing, including a key echoed by the environment); problems are described by profile name and rule only
>
> — `spec.md §5, AC-09, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add `APIKey` and `CreateDate` to `Profile` so that a non-string `api_key` or `create_date` never fails `yaml.Unmarshal` (e.g. decode into `yaml.Node`) and both round-trip unchanged on Save — `internal/config/file.go`
- [ ] Expose the derived key per profile via `StoredKey` from T1 (e.g. `func (p Profile) Key() (string, KeyState)`; non-string → `invalid`) — `internal/config/file.go`
- [ ] Replace `malformed(err.Error(), err)` with a message built from the line number, profile name and rule; never include `err.Error()` of the YAML parser (keep it only as the wrapped cause, which is never printed) — `internal/config/file.go`
- [ ] Add the two fixtures and table tests: v1 fixtures unchanged, key states, create_date ignored when unparsable, unknown keys kept on Save — `internal/config/file_test.go`, `internal/config/testdata/`
- [ ] Compatibility test: a struct shaped like the shipped env-profiles `Profile` (`Name`, `BaseURL`, inline `Extra`) loads a file with keys with 0 errors and writes `api_key`/`create_date` back unchanged — `internal/config/file_test.go`
- [ ] Test: a malformed file whose broken line holds a test key produces an error message with no 6+ character substring of that key — `internal/config/file_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| `api_key: ""` or absent | state `none`, no error |
| `api_key: {a: b}` or a list | that profile `invalid`; file loads; other profiles unaffected |
| `api_key` with an inner space | `invalid`; the raw value is kept unchanged on the next Save |
| `create_date: yesterday` | ignored, no error, kept unchanged on Save |
| YAML syntax error on the `api_key` line | `profile.file_malformed` naming the file and line, no parser text, no key characters |
| Older env-profiles file without the fields | loads unchanged, every profile `none` |

## Definition of Done

- [ ] Fixture and compatibility tests in `internal/config/file_test.go` pass
- [ ] Existing env-profiles fixture tests pass unchanged
- [ ] every Hard Rule inlined above still holds
- [ ] lint + vet clean
