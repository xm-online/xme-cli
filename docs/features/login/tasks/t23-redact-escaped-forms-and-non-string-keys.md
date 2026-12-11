---
id: T23
title: "Redact escaped key forms and skip non-string stored keys"
layer: "ports"
deps: []
acs: ["AC-09", "AC-14"]
files_hint: ["internal/output/redact.go", "internal/output/redact_test.go", "internal/config/file.go", "internal/config/file_test.go", "internal/cli/testdata/script/login_key_leak.txtar", "docs/features/login/contracts/cli.md"]
owner: "CLI lead"
estimate: "S"
status: "todo"
source: "review-2026-12-11-3 S2, S5"
---

# T23 — Redaction covers escaped forms, ignores non-keys

## Finding (source: [../_review/review-2026-12-11-3.md](../_review/review-2026-12-11-3.md))

- **S2 (low):** a key with `"` or `\` escapes redaction when a message uses `%q` (`internal/config/store.go:95`, `resolve.go:185`) or JSON escaping; the redactor (`internal/output/redact.go:47-57`) matches only the literal key.
- **S5 (low):** `RawKeys` (`internal/config/file.go:55-66`) registers `!!null`, `!!int`, `!!bool` scalars; `api_key: 1` redacts every `1` in stderr.

## Acceptance criteria

> **AC-09 (part)** no message, warning or diagnostic quotes a key or part of one
>
> **AC-14 (part)** a stored key that breaks the key rules is reported as invalid
>
> — `spec.md §5, abridged`; contract `contracts/cli.md` §5

## Fix direction

- `Redactor.Add`: also register the `strconv.Quote` inner form and the JSON-escaped form when they differ from the raw key.
- `RawKeys`: skip `!!null`; decide non-`!!str` scalars and record it in `cli.md` §5 (recommended: redact `!!str` only).

## Checklist (tests first)

- [ ] `redact_test.go`: key with `"` and `\` redacted in `%q` and JSON-encoded text.
- [ ] `login_key_leak.txtar`: flag and env key with `"` and `\`, error path in table and JSON, `keyleak`.
- [ ] `file_test.go`: `api_key: null` and `api_key: 1` leave unrelated message text intact.

## Definition of Done

- [ ] `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
