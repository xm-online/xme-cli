---
id: T7
title: "Add Prompter.Secret: hidden prompt on a terminal, one line from piped input"
layer: "ports"
deps: []
blocks: ["T9"]
acs: ["AC-01", "AC-02"]
files_hint: ["internal/prompt/prompt.go", "internal/prompt/huh.go", "internal/prompt/fake.go", "internal/prompt/prompt_test.go"]
owner: "CLI lead"
estimate: "S"
context_budget: "S"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T7 — Add Prompter.Secret: hidden prompt on a terminal, one line from piped input

## Place in the sequence

- **Blocked by:** nothing · **Blocks:** T9 — Add the key step to profile add --interactive and the profile.key_not_saved warning · **Wave:** 1.
- **Lane:** own lane.

## Why (user story)

> **As an** Engineer (interactive, with the API key from XME Admin UI entered right after the name and address) or AI agent (flags-only, without a key) **I want** to add a profile whose entry records when it was added **so that** later commands against that profile authenticate without me handling the key again.
>
> — `spec.md §4, US-01, verbatim` · full text: [spec.md](../spec.md)

It provides the hidden key input that ends interactive add, for a person at a terminal and for a script piping the key.

## Inlined context

> `prompt.go` Prompter gains Secret(title, validate): hidden huh prompt on a terminal, one line read from input otherwise (end of input = abort; a blank answer is asked again); Fake gets scripted secrets
>
> — `sad.md §5, internal/prompt/prompt.go, verbatim` · full text: [sad.md](../sad.md)

> Key filled only by `Prompter.Secret` under `--interactive` (hidden prompt on a terminal, one line from input otherwise; end of input = abort, a blank answer is asked again), after all other add checks
>
> — `sad.md §8, Input modes row, abridged` · full text: [sad.md](../sad.md)

> input is a terminal → hidden prompt "API key (from XME Admin UI)", nothing echoed;
> input is not a terminal → one line is read from input (piped key, spec §3).
> [...] with piped input the next line is read.
> Abort (Ctrl+C / Esc) or end of piped input → nothing saved, exit 1 as for any aborted prompt (unchanged env-profiles behaviour, untyped error).
>
> — `contracts/cli.md §3.1, steps 3-4, abridged` · full text: [cli.md](../contracts/cli.md)

**Interface change:** `Prompter` gains a method; `Huh` and `Fake` (same package) are its only implementers, so this task is green on its own.

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. (No database in this repo; the profile file format is untouched by this task.)

## API contract

Internal — no API surface.

## Acceptance criteria

### AC-01 (US-01) — happy path

> **Given** an Engineer adding profile "dev" in interactive mode
> **When** they give the name, then the address, then paste the API key at the hidden key prompt
> **Then** the system saves the profile with its key, confirms the profile was added with a key stored, and never shows the key on screen; interactive add does not finish without a key (an empty answer is asked again, per AC-02); the hidden key prompt is always shown in interactive mode, even when the name and address were given up front, and a key given by flag is never saved (the same warning as AC-03 is returned); a key piped on input instead of typed is accepted the same way; the name, address, duplicate-name and file checks run before the key prompt, so no key is asked for an add that cannot succeed; aborting at the key prompt saves nothing
>
> — `spec.md §5, AC-01, verbatim` · full text: [spec.md](../spec.md)

### AC-02 (US-01) — error

> **Given** an Engineer at the key prompt
> **When** the pasted key is blank or contains spaces, line breaks or control characters inside it (surrounding spaces and line breaks are removed first)
> **Then** the system rejects the key, asks for it again, and explains that a key is one unbroken line of characters
>
> — `spec.md §5, AC-02, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add `Secret(title string, validate func(string) error) (string, error)` to `Prompter` — `internal/prompt/prompt.go`
- [ ] `Huh.Secret`: terminal → `huh.NewInput().EchoMode(huh.EchoModePassword)` with validate; not a terminal → read one line, trim the line break, run validate, on error print the message to ErrOut and read the next line; EOF → `ErrAborted` — `internal/prompt/huh.go`
- [ ] Terminal detection without a new dependency if one in go.mod already provides it — `internal/prompt/huh.go`
- [ ] `Fake`: queue of scripted secrets, applies validate, EOF of the queue → `ErrAborted` — `internal/prompt/fake.go`
- [ ] Tests for the piped path and Fake — `internal/prompt/prompt_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| Piped input: blank line, then a valid key | blank rejected with the message, second line returned |
| Piped input ends before a valid key | `ErrAborted`, nothing returned |
| Ctrl+C / Esc at the hidden prompt | `ErrAborted` |
| Key typed at the terminal | never echoed to ErrOut or Out |

## Definition of Done

- [ ] `internal/prompt/prompt_test.go` passes
- [ ] the secret value is never written to any stream by `Secret`
- [ ] lint + vet clean
