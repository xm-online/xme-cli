---
id: T14
title: "Run the profile suite on six OS/arch targets and time profile commands"
layer: "tests"
deps: ["T9", "T10", "T11", "T12", "T13"]
blocks: []
acs: ["AC-13", "AC-05"]
files_hint: [".github/workflows/ci.yml", "internal/cli/profile_latency_test.go"]
owner: "<TBD lead>"
estimate: "S"
context_budget: "S"
status: "todo"
---

# T14 — Run the profile suite on six OS/arch targets and time profile commands

## Place in the sequence

- **Blocked by:** T9 — Implement `xme profile add <name> <base-url>`, T10 — Implement `xme profile list` and `xme profile show <name>`, T11 — Implement `xme profile use <name>` with override warning, T12 — Implement `xme profile remove <name>` with --yes and --dry-run, T13 — Implement `xme profile resolve` · **Blocks:** — · **Wave:** 6 (after its deps).
- **Lane:** own lane.

## Why (user story)

> **As an** AI agent
> **I want** a documented precedence between flags, environment variables and the current profile, and to check the resolved environment before acting
> **so that** I never act on an environment I did not intend.
>
> — `spec.md §4, US-06, verbatim` · full text: [spec.md](../spec.md)

Proves the NFRs that need CI: platform coverage and profile-command latency.

## Inlined context

> | Environment resolution overhead p95 | ≤ 20 ms per command | benchmark test in CI |
> | Profile command latency p95 (add/list/show/switch/remove) | ≤ 100 ms, no network | end-to-end test timing in CI |
> | Platform coverage | 100% of the profile test suite passes on 6 OS/arch targets (macOS, Linux, Windows × amd64, arm64) | CI matrix |
>
> — `spec.md §6, NFR rows latency + platform, verbatim` · full text: [spec.md](../spec.md)

> | Concurrent safety | 0 corrupted or partly written profile files across 5 parallel add/switch/remove operations (in-process) (lost entries accepted) | concurrency test in CI |
> | Format compatibility | 100% of per-format fixture files load with 0 errors in every v1.x CLI release | fixture tests in CI |
>
> — `spec.md §6, NFR rows Concurrent safety + Format compatibility, verbatim` · full text: [spec.md](../spec.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes.

## API contract

Internal — no CLI surface.

## Acceptance criteria

### AC-13 — happy path

> **Given** a current profile, a profile variable, an address variable, an address flag and a profile flag that each point at different environments
> **When** an AI agent runs a command, removing one source at a time
> **Then** the command targets, in order of priority: the profile flag, then the address flag, then the address variable, then the profile variable, then the current profile; sources that lose are not checked
>
> — `spec.md §5, AC-13, verbatim` · full text: [spec.md](../spec.md)

### AC-05 — error

> **Given** the profile file is unreadable, malformed, or was written by a newer xme version with an unknown format version
> **When** any role runs a command that reads saved profiles
> **Then** the system stops, names the file and the problem, and does not modify the file; a missing folder or file means no saved profiles, not an error
>
> — `spec.md §5, AC-05, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] CI matrix: ubuntu-latest, ubuntu-24.04-arm, macos-latest (arm64), macos-13 or another amd64 runner, windows-latest, windows-11-arm; run `make test` on each (lint once) — `.github/workflows/ci.yml`
- [ ] Latency test: run add/list/show/use/remove in-process N times, assert p95 ≤ 100 ms — `internal/cli/profile_latency_test.go`
- [ ] Make sure file-mode assertions (`0600`/`0700`) are skipped or adapted on Windows

## Edge cases

| Case | Behaviour |
|---|---|
| Windows paths / `HOME` vs `USERPROFILE` | home dir resolved via `os.UserHomeDir`, tests set both |
| arm64 runner unavailable | record it in the PR; do not drop the target silently |

## Definition of Done

- [ ] CI green on all 6 targets
- [ ] Latency test passes in CI
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
