---
id: T14
title: "Redact JSON warnings and harden the redactor (blank keys, single pass)"
layer: "ports"
deps: []
acs: ["AC-09", "AC-14"]
files_hint: ["internal/output/redact.go", "internal/output/redact_test.go", "internal/output/output.go", "internal/cli/root.go", "internal/cli/redact_test.go", "internal/config/file.go"]
owner: "CLI lead"
estimate: "S"
status: "todo"
source: "review-2026-12-11 F1, F3, F5"
---

# T14 — Redact JSON warnings and harden the redactor

## Findings (source: [../_review/review-2026-12-11.md](../_review/review-2026-12-11.md))

- **F1 (stage 1, AC-09):** with `-o json`, warnings travel in the stdout result's `warnings` array and skip the redactor (only ErrOut is wrapped, `internal/cli/root.go:124-125`). A key in `--profile` / `--api-key` that ends up in a warning message is printed in clear. Warnings are produced in `internal/cli/profile/{use.go:104,list.go:49,show.go:73,add.go:179,remove.go:130,resolve.go:83}`.
- **F3 (medium):** a whitespace-only stored / flag / env key is registered in the redactor, so every space in stderr becomes `[redacted]` (`internal/config/file.go:61` RawKeys, `internal/output/redact.go:27`, `internal/cli/root.go:122,135,138`).
- **F5 (low):** sequential `strings.ReplaceAll` per key can match inside an earlier `[redacted]` mark (e.g. a key `dact`).

## Acceptance criteria

> **AC-09** Given a profile file with stored keys that is unreadable, malformed or rejected for any reason, When any command reports the problem, in any format, or any command fails for any other reason, including an environment response that echoes the key back, Then no message, warning or diagnostic quotes a key or part of one (the full value of every key known in the run, presented or stored, is removed before printing, including a key echoed by the environment); problems are described by profile name and rule only
>
> **AC-14 (part)** ... a blank stored key counts as no key (AC-06, AC-07 apply)
>
> — `spec.md §5, verbatim / abridged`

## Fix direction

- F1: every `output.Warning.Message` is redacted before serialisation in JSON mode. Preferred: one choke point (e.g. the redactor reaches the JSON writer through `Deps`, or `Execute` wraps stdout for JSON results / passes a redact hook to `output.JSON`). Do not redact the data payload in a way that breaks the key tail fields (only last 4 chars are ever in data; a full key never is).
- F3: register only values where `strings.TrimSpace(v) != ""`; register the trimmed value too if stored keys are trimmed before use.
- F5: single-pass replacement (`strings.NewReplacer` built longest key first) so a mark is never re-matched.

## Checklist (tests first)

- [ ] `internal/cli/redact_test.go`: JSON case: `--profile <key-like value>` / `--api-key` producing a warning with `-o json`; stdout contains no full key.
- [ ] `internal/output/redact_test.go`: `Add("   ")`, `Add("\t")` ignored (text with spaces unchanged); key that is a substring of `[redacted]` (e.g. `dact`, `red`) does not corrupt marks; overlapping keys still longest first.
- [ ] Execute-level: whitespace-only `XME_API_KEY` leaves stderr spaces intact.

## Definition of Done

- [ ] Tests above written first (RED), then pass; `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
