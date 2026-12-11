---
id: T19
title: "Fail a rejected piped name, address, select or confirm answer without quoting it"
layer: "ports"
deps: []
acs: ["AC-01", "AC-09"]
files_hint: ["internal/prompt/huh.go", "internal/prompt/prompt.go", "internal/prompt/prompt_test.go", "internal/cli/errmap.go", "internal/cli/errmap_test.go", "internal/cli/testdata/script/profile_add_interactive_piped.txtar", "docs/features/login/contracts/cli.md"]
owner: "CLI lead"
estimate: "S"
status: "todo"
source: "review-2026-12-11-2 R1"
---

# T19 — Piped rejection fails fast, value never quoted

## Finding (source: [../_review/review-2026-12-11-2.md](../_review/review-2026-12-11-2.md))

- **R1 (high):** `pipedLine` (`internal/prompt/huh.go:130`) prints `verr.Error()` to the raw, unredacted stderr. `config.ValidateName` / `config.NormalizeAddress` quote their input, so `echo "$KEY" | xme profile add --interactive` (or a missing address argument) prints the full key. Regression from T16.

## Acceptance criteria

> **AC-01 (part)** ... a key piped on input instead of typed is accepted the same way ...; aborting at the key prompt saves nothing
>
> **AC-09 (part)** no message, warning or diagnostic quotes a key or part of one
>
> — `spec.md §5, abridged`

## Fix direction (decided in review, "fail fast")

- Non-terminal `Text`, `Select`, `Confirm`: the first rejected line returns a typed error (`prompt.ErrRejected`) whose message names the prompt title and never the value or the validator text. Nothing is printed by the prompter.
- `Secret` keeps re-reading the next line on rejection (AC-02); its rule message never quotes the value.
- `mapError` maps `prompt.ErrRejected` to `clierr.Usage` (exit 2), reason `prompt.answer_rejected`; the error goes through the redacted error path of `cli.Execute`.
- Contract: login `contracts/cli.md` §4 outcome row + §5 reason row; pin in `TestReasonPinTable`.

## Checklist (tests first)

- [ ] `internal/prompt/prompt_test.go`: piped Text/Select/Confirm reject → `ErrRejected`, ErrOut empty, error text excludes the line; Secret still re-asks.
- [ ] `profile_add_interactive_piped.txtar`: only a key piped, with and without the name argument → exit 2, `keyleak`, `-o json` stderr is the JSON envelope with reason `prompt.answer_rejected`.
- [ ] `errmap_test.go`: reason pinned to exit 2.

## Definition of Done

- [ ] `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
