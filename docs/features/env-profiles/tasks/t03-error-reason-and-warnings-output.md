---
id: T3
title: "Carry an error reason through clierr and render reason and warnings"
layer: "ports"
deps: []
blocks: ["T8"]
acs: []
files_hint: ["internal/cli/clierr/clierr.go", "internal/cli/clierr/clierr_test.go", "internal/output/output.go", "internal/output/output_test.go", "internal/cli/root.go"]
owner: "<TBD lead>"
estimate: "S"
context_budget: "S"
status: "todo"
---

# T3 — Carry an error reason through clierr and render reason and warnings

## Place in the sequence

- **Blocked by:** — · **Blocks:** T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Wave:** 1 (no deps, starts immediately).
- **Lane:** shares `internal/cli/root.go` with T8 — serialized.

## Why (user story)

> **As an** AI agent
> **I want** a documented precedence between flags, environment variables and the current profile, and to check the resolved environment before acting
> **so that** I never act on an environment I did not intend.
>
> — `spec.md §4, US-06, verbatim` · full text: [spec.md](../spec.md)

Gives agents a machine-readable `reason` on every env-profiles error and one shared warnings rendering, per the contract decision of 2026-12-10. Enabler task: no AC of its own; the ACs are asserted in T9-T13.

## Inlined context

> `code` stays the `clierr` kind (unchanged contract); `reason` is new, optional, and absent for generic errors (e.g. unknown flag). Table: `Error: <message>`.
> Every profile-command JSON result has a top-level `warnings` array (empty when none). Table mode prints each warning to stderr as `Warning: <message>`.
>
> — `contracts/cli.md §4-§5, reason + warnings rules, abridged` · full text: [cli.md](../contracts/cli.md)

> ```json
> { "error": { "code": "not_found", "reason": "profile.not_found", "message": "profile \"qa\" (from --profile) not found" } }
> ```
>
> — `contracts/cli.md §5, JSON error shape, verbatim` · full text: [cli.md](../contracts/cli.md)

> Errors go to stderr; with `--output json` as `{"error":{"code","message"}}`. `cli.Execute` renders them; commands only return them.
>
> — `CLAUDE.md §Errors and exit codes, verbatim` · full text: [CLAUDE.md](../../../../CLAUDE.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes.

## API contract

- Error envelope gains optional `reason` (omitted when empty); `code` unchanged.
- `Warning{code, message}`; JSON results embed `warnings: []`; table mode prints `Warning: <message>` to stderr.

— `contracts/cli.md §4-§5, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

Enabler: no spec §5 AC of its own. The behaviour is asserted through the ACs of T9-T13; the contract decision it implements:

> `code` stays the `clierr` kind (unchanged contract); `reason` is new, optional, and absent for generic errors (e.g. unknown flag). Table: `Error: <message>`.
> Every profile-command JSON result has a top-level `warnings` array (empty when none). Table mode prints each warning to stderr as `Warning: <message>`.
>
> — `contracts/cli.md §4-§5, reason + warnings rules, abridged` · full text: [cli.md](../contracts/cli.md)

## Checklist

- [ ] `clierr.Error` gains `Reason string`; `WithReason(err, reason)` helper or a reason-taking constructor; `clierr.Reason(err) string` — `internal/cli/clierr/clierr.go`
- [ ] `output.Error(w, f, code, reason, err)` renders `reason` with `omitempty`; update `cli.Execute` call — `internal/output/output.go`, `internal/cli/root.go` (one-line call-site change)
- [ ] `output.Warning` type + `output.Warnings(w, f, []Warning)` printing table-mode warnings to stderr — `internal/output/output.go`
- [ ] Tests: reason survives `%w` wrapping; JSON with and without reason — `clierr_test.go`, `output_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| untyped error | `code: error`, no `reason` key |
| unknown flag (cobra) | `code: usage`, no `reason`; `version.txtar` still green |
| wrapped typed error | `reason` preserved |

## Definition of Done

- [ ] `version.txtar` still passes unchanged
- [ ] Unit tests for reason propagation and JSON rendering (with/without `reason`) pass
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
