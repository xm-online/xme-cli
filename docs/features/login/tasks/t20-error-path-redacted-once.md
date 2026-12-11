---
id: T20
title: "Redact the error once and write it to the raw stderr"
layer: "ports"
deps: []
acs: ["AC-09"]
files_hint: ["internal/cli/root.go", "internal/cli/redact_test.go"]
owner: "CLI lead"
estimate: "XS"
status: "done"
source: "review-2026-12-11-2 R2"
---

# T20 — One redaction pass on the error path

## Finding (source: [../_review/review-2026-12-11-2.md](../_review/review-2026-12-11-2.md))

- **R2 (medium):** `cli.Execute` (`internal/cli/root.go:147-148`) redacts the message, then `output.Error` writes the encoded envelope through the redacting `LineWriter`, a second pass. `--api-key e -o json` breaks `{"error":…}`; a stored key `dact` turns `[redacted]` into `[re[redacted]ed]`.

## Acceptance criteria

> **AC-09 (part)** no message, warning or diagnostic quotes a key or part of one
>
> — `spec.md §5, abridged`; contract `contracts/cli.md` §5 error envelope

## Fix direction

- Keep the raw `deps.Streams.ErrOut`; on error, `errOut.Flush()` then write the already-redacted error with `output.Error` to the raw stream.

## Checklist (tests first)

- [ ] `internal/cli/redact_test.go` through `runExecute`: `--api-key e -o json` on a not-found path → stderr decodes as the envelope with `reason` `profile.not_found`; stored key `dact` → `[redacted]` intact in table and JSON.

## Definition of Done

- [ ] `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
