---
id: T16
title: "Read every piped prompt answer as one line and cap piped line length"
layer: "ports"
deps: []
acs: ["AC-01", "AC-02", "AC-09"]
files_hint: ["internal/prompt/huh.go", "internal/prompt/prompt_test.go", "internal/cli/testdata/script/profile_add_interactive_piped.txtar"]
owner: "CLI lead"
estimate: "S"
status: "done"
source: "review-2026-12-11 F4, F6"
---

# T16 — Piped prompts: one line per answer, capped

## Findings (source: [../_review/review-2026-12-11.md](../_review/review-2026-12-11.md))

- **F4 (medium):** piping name + address + key into `profile add --interactive` does not work: huh `Text` (`internal/prompt/huh.go:40-50`) consumes the piped input itself, echoes it, including the full key, on the raw (unredacted) prompt stream, and hangs. Only `Secret` (`huh.go:74-102`) reads lines when stdin is not a terminal.
- **F6 (low):** piped `readLine` (`huh.go:112-131`) has no length cap.

## Acceptance criteria

> **AC-01 (part)** ... a key piped on input instead of typed is accepted the same way ...; aborting at the key prompt saves nothing
>
> **AC-02** Given an Engineer at the key prompt, When the pasted key is blank or contains spaces, line breaks or control characters inside it (surrounding spaces and line breaks are removed first), Then the system rejects the key, asks for it again, and explains that a key is one unbroken line of characters
>
> **AC-09 (part)** no message, warning or diagnostic quotes a key or part of one
>
> — `spec.md §5, verbatim / abridged`

## Fix direction

- When `In` is not a terminal, `Text`, `Select` and `Confirm` read one line each with the same `readLine` as `Secret` (Text: run `validate`, print the validation error to ErrOut and read the next line, like Secret; Select: the line must equal one option, else error line + next; Confirm: `y`/`yes`/`n`/`no`, case-insensitive). End of input → `ErrAborted`. Nothing read from a pipe is echoed.
- Cap a piped line (4 KiB); over the cap → a typed error (`ErrLineTooLong` wrapped), never the line content in the message.

## Checklist (tests first)

- [ ] `internal/prompt/prompt_test.go`: piped Text/Select/Confirm read successive lines from one shared reader; invalid then valid; EOF aborts; >4 KiB line → error; ErrOut/Out never contain the answered values for Secret.
- [ ] `internal/cli/testdata/script/profile_add_interactive_piped.txtar`: `stdin` with name, address, key → `xme profile add --interactive` succeeds, the profile is stored with its key, and the existing `keyleak` check finds no key in stdout/stderr (see `login_key_resolution.txtar` for the keyleak command).

## Definition of Done

- [ ] `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
