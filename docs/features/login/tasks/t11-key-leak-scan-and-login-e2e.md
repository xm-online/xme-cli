---
id: T11
title: "Add the shared key-leak scan and end-to-end scripts for key resolution"
layer: "tests"
deps: ["T6", "T9", "T10"]
blocks: []
acs: ["AC-04", "AC-08", "AC-09"]
files_hint: ["internal/cli/cli_test.go", "internal/cli/testdata/script/login_key_resolution.txtar", "internal/cli/testdata/script/login_key_leak.txtar"]
owner: "CLI lead"
estimate: "M"
context_budget: "S"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T11 — Add the shared key-leak scan and end-to-end scripts for key resolution

## Place in the sequence

- **Blocked by:** T6 — Add RequireKey with auth.key_missing / auth.key_invalid and the new --api-key help text, T9 — Add the key step to profile add --interactive and the profile.key_not_saved warning, T10 — Redact every known key from errors, warnings and diagnostics · **Blocks:** nothing · **Wave:** 6.
- **Lane:** own lane.

## Why (user story)

> **As an** Engineer or AI agent **I want** to see whether a profile has a stored key, its last 4 characters, and which key source a command used **so that** I can tell why a command is or is not authenticated and which key is set without the key ever being displayed in full.
>
> — `spec.md §4, US-04, verbatim` · full text: [spec.md](../spec.md)

It is the CI check that proves no key leaks on any path, all formats.

## Inlined context

> **How verify:** test-suite key-leak scan in CI: a shared helper scans every testscript and unit-test output for the test key and its 6+ character substrings.
>
> — `sad.md §10, QG-1, verbatim` · full text: [sad.md](../sad.md)

> Redactor misses a key in a new output path added later (step 4 and beyond) | Medium | Shared key-leak scan helper required in every command group's tests
>
> — `sad.md §11, row 5, abridged` · full text: [sad.md](../sad.md)

> **Hard rule:**
> 0 occurrences of a test key (or any 6+ character substring of it) in stdout or stderr across the whole profile and resolve test suite, all formats, all error paths; the only allowed key characters are the last-4 tail in list, show and resolve data output (AC-08)
>
> — `spec.md §6, NFR Key leakage, verbatim` · full text: [spec.md](../spec.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. (No database in this repo; the profile file format is untouched by this task.)

## API contract

Exercises the outputs fixed by contracts/cli.md §3.1-§3.6 and §5 (warnings, `auth.*`, redaction); defines none.

## Acceptance criteria

### AC-04 (US-02) — authorization

> **Given** profile "dev" has a stored key and no key flag is given (the presentation rule: a stored key is presented for its own profile and an exported key never replaces it)
> **When** an Engineer or AI agent runs a command that targets "dev" (by profile flag, profile variable or as the current profile), even with the API key environment variable set
> **Then** the command uses the key stored for "dev" and reports the stored key as its key source; the ignored environment variable produces no warning
>
> — `spec.md §5, AC-04, verbatim` · full text: [spec.md](../spec.md)

### AC-08 (US-04) — happy path

> **Given** profiles "dev" (key stored) and "prod" (no key)
> **When** an Engineer or AI agent lists, shows or resolves profiles, in table or machine-readable format
> **Then** each profile shows its key state (stored, invalid or none) and, for a stored key, only its last 4 characters (none for a key of 8 characters or fewer, for every key source); an invalid key (AC-14) shows no tail; an ad-hoc target's key state is none; the resolved environment shows the key source (flag, stored, environment variable or none), the key state, and the last 4 characters of the chosen key whatever its source; resolving a profile with an invalid key and no key flag succeeds with key source none (with the key flag, the flag is the source); no other part of the key ever appears
>
> — `spec.md §5, AC-08, verbatim` · full text: [spec.md](../spec.md)

### AC-09 (US-04) — domain invariant

> **Given** a profile file with stored keys that is unreadable, malformed or rejected for any reason
> **When** any command reports the problem, in any format, or any command fails for any other reason, including an environment response that echoes the key back
> **Then** no message, warning or diagnostic quotes a key or part of one (the full value of every key known in the run, presented or stored, is removed before printing, including a key echoed by the environment); problems are described by profile name and rule only
>
> — `spec.md §5, AC-09, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Register a `keyleak` testscript command scanning stdout and stderr for every 6+ character substring of its argument — `internal/cli/cli_test.go`
- [ ] `login_key_resolution.txtar`: stored beats `XME_API_KEY` (AC-04), flag wins, env fills in only for `none`, invalid key resolves with source `none`; table and JSON — `testdata/script/`
- [ ] `login_key_leak.txtar`: malformed file holding a key, invalid key, flag key in an error, warnings; `keyleak` after every command — `testdata/script/`
- [ ] Add `keyleak` to the existing profile scripts that carry a test key — `testdata/script/*.txtar`

## Edge cases

| Case | Behaviour |
|---|---|
| Allowed tail (4 characters) in list/show/resolve data | passes: below the 6-character threshold |
| Key in a JSON error message | fails the scan unless redacted |
| Script without a test key | scan not needed |

## Definition of Done

- [ ] `go test ./internal/cli/...` passes with the new scripts
- [ ] `keyleak` runs after every command in scripts that use a test key
- [ ] lint + vet clean
