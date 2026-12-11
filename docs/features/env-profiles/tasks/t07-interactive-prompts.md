---
id: T7
title: "Add the interactive prompt package (text, select, confirm)"
layer: "ports"
deps: []
blocks: ["T9", "T10", "T11", "T12"]
acs: ["AC-01b"]
files_hint: ["internal/prompt/", "go.mod", "go.sum"]
owner: "<TBD lead>"
estimate: "S"
context_budget: "S"
status: "todo"
---

# T7 — Add the interactive prompt package (text, select, confirm)

## Place in the sequence

- **Blocked by:** — · **Blocks:** T9 — Implement `xme profile add <name> <base-url>`, T10 — Implement `xme profile list` and `xme profile show <name>`, T11 — Implement `xme profile use <name>` with override warning, T12 — Implement `xme profile remove <name>` with --yes and --dry-run · **Wave:** 1 (no deps, starts immediately).
- **Lane:** shares `go.mod`, `go.sum` with T4 — serialized.

## Why (user story)

> **As an** Engineer
> **I want** to add a named profile with its environment's gateway address
> **so that** I can target that environment by name.
>
> — `spec.md §4, US-01, verbatim` · full text: [spec.md](../spec.md)

Provides the `--interactive` forms that fill the same options structs, injected so tests use a fake.

## Inlined context

> Each command has **one options struct** filled by flags, and one `run<Cmd>(deps, opts)` function.
> `--interactive` runs prompts (`internal/prompt`) that fill **the same struct**; the same run function executes. No separate interactive implementation.
> Without `--interactive`, missing required input fails with `clierr.Usage` (exit 2). Never prompt implicitly.
> Destructive commands: confirmation under `--interactive`, `--yes` otherwise, and support `--dry-run`.
> Dependencies (streams, config, token source, API client factory) come through `Deps`; no package globals.
>
> — `CLAUDE.md §Command shape, verbatim` · full text: [CLAUDE.md](../../../../CLAUDE.md)

> - Cobra for commands; charmbracelet/huh for `--interactive` prompts only; YAML for the profile file (root [ADR-0004](../../adr/0004-profiles-file-with-env-overrides.md), format part kept)
>
> — `sad.md §2, Technical constraints, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes.

## API contract

Internal — no CLI surface. Used by `add` (text), `show`/`use`/`remove` (select), `remove` (confirm).

— `contracts/cli.md §3.1, §3.3, §3.5, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-01b — error

> **Given** an Engineer adding a profile without a name or without an address
> **When** the command runs without interactive mode
> **Then** the system fails as a usage error listing what is missing; in interactive mode it asks for the missing values, validates them the same way, and then adds the profile
>
> — `spec.md §5, AC-01b, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add `github.com/charmbracelet/huh` — `go.mod`
- [ ] `Prompter` interface: `Text(title string, validate func(string) error) (string, error)`, `Select(title string, options []string) (string, error)`, `Confirm(title string) (bool, error)` — `internal/prompt/prompt.go`
- [ ] huh-backed implementation reading/writing `output.Streams`; fake for tests — `internal/prompt/huh.go`, `internal/prompt/fake.go`
- [ ] Unit test for the fake and validate passthrough — `internal/prompt/prompt_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| user aborts (Ctrl+C / Esc) | returns an error; caller exits non-zero, nothing saved |
| validate rejects input | prompt re-asks with the validation message |

## Definition of Done

- [ ] `go build ./...` + unit tests pass
- [ ] No implicit prompting: nothing in the package is called unless `--interactive` (enforced by callers, asserted in T9)
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
