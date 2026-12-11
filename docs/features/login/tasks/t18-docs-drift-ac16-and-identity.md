---
id: T18
title: "Fix docs drift: env-profiles AC-16 superseded note and dead Identity.Key"
layer: "docs"
deps: []
acs: []
files_hint: ["docs/features/env-profiles/spec.md", "internal/config/identity.go", "internal/config/identity_test.go"]
owner: "CLI lead"
estimate: "XS"
status: "done"
source: "review-2026-12-11 F10"
---

# T18 — Fix docs drift vs login ADR-0002

## Finding (source: [../_review/review-2026-12-11.md](../_review/review-2026-12-11.md))

- **F10:** `docs/features/env-profiles/spec.md:227` marks AC-16 "Closed by login T12" though no test exists; AC-16 itself (`:178`) carries no superseded note. `internal/config/identity.go:15,22` comments describe a credential binding that login ADR-0002 (`docs/features/login/adr/0002-keep-the-stored-key-in-the-entry-without-a-binding-record.md`) removed; `Identity.Key()` is dead code.

## Fix

- Row 227: AC-16 → obsolete (no binding record, login ADR-0002), not "closed by T12". Add a one-line superseded note under AC-16 pointing at login ADR-0002.
- `identity.go`: drop `Identity.Key()` (confirm no caller: `grep -rn '\.Key()' internal/`) and its tests, reword the comments so they describe identity only.

## Definition of Done

- [ ] Removing `Key()` compiles; `go test ./...`, `go vet ./...`, `golangci-lint run` clean. (No RED: docs + dead-code removal; the gate is the check.)
