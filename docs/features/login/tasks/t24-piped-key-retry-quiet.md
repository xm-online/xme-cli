---
id: T24
title: "Keep stderr clean on a rejected piped key"
layer: "ports"
deps: []
acs: ["AC-02"]
files_hint: ["internal/prompt/huh.go", "internal/prompt/prompt_test.go", "internal/cli/testdata/script/profile_add_interactive_piped.txtar", "docs/features/login/contracts/cli.md"]
owner: "CLI lead"
estimate: "XS"
status: "done"
source: "review-2026-12-11-3 S3"
---

# T24 — Piped key retry writes nothing to stderr

## Finding (source: [../_review/review-2026-12-11-3.md](../_review/review-2026-12-11-3.md))

- **S3 (low):** `pipedLine` (`internal/prompt/huh.go:146-149`) prints the key-rule message as plain text on stderr with `-o json`; the command exits 0. No leak.

## Acceptance criteria

> **AC-02 (part)** a blank or failing key is rejected and asked again
>
> — `spec.md §5, abridged`; contract `contracts/cli.md` §4 step 3

## Fix direction

- On non-terminal input, do not print the retry message; read the next line. Update `cli.md` §4 step 3.

## Checklist (tests first)

- [x] `prompt_test.go`: piped secret with a bad then a good line writes nothing to ErrOut.
- [x] `profile_add_interactive_piped.txtar` retry case with `-o json`: `! stderr .`, stdout is the JSON result.

## Definition of Done

- [x] `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
