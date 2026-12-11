---
id: T17
title: "Close test gaps: leak scan after resolve, inner-space keys, benchmark winners"
layer: "tests"
deps: []
acs: ["AC-05", "AC-06", "AC-08", "AC-09"]
files_hint: ["internal/cli/testdata/script/login_key_resolution.txtar", "internal/config/resolve_test.go"]
owner: "CLI lead"
estimate: "S"
status: "todo"
source: "review-2026-12-11 F7, F8, F9"
---

# T17 — Close test gaps

Test-only task: production code is expected to pass already. If a new test passes on its first run, that is the expected outcome here (a coverage gap, not a bug); verify it is not vacuous by temporarily breaking the asserted behaviour (mutation check) and restoring it, and report that instead of a GOOD red.

## Findings (source: [../_review/review-2026-12-11.md](../_review/review-2026-12-11.md))

- **F7:** `internal/cli/testdata/script/login_key_resolution.txtar:16,45,52,60`: no `keyleak` scan after 3 table-mode `profile resolve` commands; the scan passes a shortened stored key instead of the full one.
- **F8:** `internal/config/resolve_test.go:294-296`: "used as given" (inner spaces kept) not tested when the winner is a saved profile (flag and env values with inner spaces).
- **F9:** `internal/config/resolve_test.go:241-262`: the p95 benchmark does not cover keyed / blank / invalid / ad-hoc winners.

## Acceptance criteria / NFR

> **AC-05** ... uses that key for this run only, as given (the key rules of AC-02 apply to stored keys only) ...; **AC-06** ... uses the key from the environment variable as given ...; **AC-08** ... no other part of the key ever appears; **AC-09** no message, warning or diagnostic quotes a key or part of one.
>
> **NFR** Key resolution overhead p95 ≤ 20 ms: 1,000 in-process resolutions across saved keyed, keyless, invalid and ad-hoc winners with a 20-profile file; assert p95 ≤ 20 ms and zero network calls.
>
> — `spec.md §5, §6 and test plan, abridged`

## Checklist

- [ ] txtar: `keyleak` after each table-mode `profile resolve`; pass the full stored key.
- [ ] `TestResolveSavedKeyChoice` (or neighbour): flag `"ab cd"` and env `"ab cd"` with a saved winner → `APIKey` equal to the given value.
- [ ] Latency test: 20-profile file seeded with keyed, blank and invalid entries; rotate keyed / keyless / invalid / ad-hoc winners over 1,000 runs; p95 ≤ 20 ms.

## Definition of Done

- [ ] `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
