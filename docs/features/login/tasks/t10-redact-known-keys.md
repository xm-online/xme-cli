---
id: T10
title: "Redact every known key from errors, warnings and diagnostics"
layer: "ports"
deps: ["T2"]
blocks: ["T11", "T13"]
acs: ["AC-09"]
files_hint: ["internal/output/redact.go", "internal/output/redact_test.go", "internal/cli/root.go", "internal/config/file.go"]
owner: "CLI lead"
estimate: "M"
context_budget: "S"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T10 — Redact every known key from errors, warnings and diagnostics

## Place in the sequence

- **Blocked by:** T2 — Load and keep api_key and create_date in the v1 profile file; file errors without parser text · **Blocks:** T11 — Add the shared key-leak scan and end-to-end scripts for key resolution, T13 — Update CLAUDE.md, root ADR-0004, internal/auth doc and the carried open-question rows · **Wave:** 3.
- **Lane:** shares `internal/config/file.go` with T2; shares `internal/cli/root.go` with T3; shares `internal/cli/root.go` with T4; shares `internal/cli/root.go` with T6 — serialized.

## Why (user story)

> **As an** Engineer or AI agent **I want** to see whether a profile has a stored key, its last 4 characters, and which key source a command used **so that** I can tell why a command is or is not authenticated and which key is set without the key ever being displayed in full.
>
> — `spec.md §4, US-04, verbatim` · full text: [spec.md](../spec.md)

It guarantees no message ever quotes a key, even one echoed back by an environment.

## Inlined context

> `output/redact.go` (new) removes known key values from error and warning text before printing
> `root.go` [...] redactor built from all keys known in this run (flag, env, every stored key)
>
> — `sad.md §5, output/redact.go + cli/root.go, abridged` · full text: [sad.md](../sad.md)

> Client->>Client: redact every full key known in this run from error and warning text
> Client-->>Caller: output or error, no key characters beyond the allowed tail
>
> — `sad.md §6, Cross-cutting: redaction, abridged` · full text: [sad.md](../sad.md)

> A CI pipeline [...] runs a command naming no profile → the command targets that address as an ad-hoc profile, does not read or create the profile file
>
> — `env-profiles/spec.md §5, AC-11, abridged` · full text: [spec.md](../../env-profiles/spec.md)

**Constraint from the line above:** stored keys are collected only from a file the run already loaded (e.g. a hook on `config.Load`), never by an extra read in `Execute`.

> **Hard rule:**
> 0 occurrences of a test key (or any 6+ character substring of it) in stdout or stderr across the whole profile and resolve test suite, all formats, all error paths; the only allowed key characters are the last-4 tail in list, show and resolve data output (AC-08)
>
> — `spec.md §6, NFR Key leakage, verbatim` · full text: [spec.md](../spec.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. (No database in this repo; the profile file format is untouched by this task.) Reads the raw `api_key` values of a loaded file, including `invalid` ones.

## API contract

> **Redaction:** every error and warning message is passed through the redactor before printing; the full value of every key known in the run (flag, `XME_API_KEY`, every stored key in the loaded file) is replaced with `[redacted]` (spec AC-09).
>
> — `contracts/cli.md §5, Redaction, verbatim` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-09 (US-04) — domain invariant

> **Given** a profile file with stored keys that is unreadable, malformed or rejected for any reason
> **When** any command reports the problem, in any format, or any command fails for any other reason, including an environment response that echoes the key back
> **Then** no message, warning or diagnostic quotes a key or part of one (the full value of every key known in the run, presented or stored, is removed before printing, including a key echoed by the environment); problems are described by profile name and rule only
>
> — `spec.md §5, AC-09, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `Redactor` with `Add(key)` (ignores empty) and `Redact(s) string` replacing longest keys first with `[redacted]` — `internal/output/redact.go`, `redact_test.go`
- [ ] Register stored keys (raw and trimmed values) when the profile file is loaded, through an injected hook, not a second read — `internal/config/file.go`, `internal/cli/root.go`
- [ ] In `Execute`: add `--api-key` and `XME_API_KEY`; redact the rendered error (table and JSON message); wrap `Streams.ErrOut` so warnings and diagnostics pass the redactor (line-buffered) — `internal/cli/root.go`
- [ ] Test: an error wrapping a fake environment response that echoes the key prints `[redacted]` — `internal/cli/` test

## Edge cases

| Case | Behaviour |
|---|---|
| Key appears twice in one message | both replaced |
| One key is a substring of another | longest replaced first, no partial leftovers |
| Invalid stored key (inner space) echoed | replaced too (all stored keys) |
| Ad-hoc run with a malformed profile file present | file not read; flag/env keys still redacted |
| Partial or truncated echo | not removed (spec §8 open, default: only full values) |

## Definition of Done

- [ ] `internal/output/redact_test.go` and the Execute-level test pass
- [ ] existing ad-hoc tests still prove the file is not read
- [ ] every Hard Rule inlined above still holds
- [ ] lint + vet clean
