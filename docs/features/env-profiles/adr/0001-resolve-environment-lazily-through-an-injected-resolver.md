---
status: Accepted
owner: "XME CLI lead"
reviewers: []
updated_at: "2026-12-10"
feature_size: "S"
ticket: ""
---

# 0001 — Resolve the environment lazily through an injected resolver

- **Status:** Accepted
- **Date:** 2026-12-10
- **Deciders:** CLI lead, during the design walk

## Context

Every environment-targeting command (login, tenant commands) needs one resolved environment (sad.md §3). Profile commands must work without one, and CI ad-hoc runs must not read the profile file at all (spec AC-05, AC-11). Later command groups must not resolve environments on their own (spec AC-18).

## Decision drivers

- Determinism and one shared resolution for every command group (sad.md §1 QG-1, spec AC-18)
- File read only when a saved profile is needed (spec AC-05, AC-11)
- Dependencies through `Deps`, no package globals (root ADR-0002)

## Considered options

1. **Lazy resolver in `Deps`** — root builds a `Resolver` from global flags and env vars; environment-targeting commands call `Resolve()` once through a shared helper.
2. **Eager resolve in root pre-run** — `PersistentPreRunE` resolves for commands marked by a Cobra annotation and stores the result in `Deps`.

## Decision outcome

**Chosen:** Option 1. Laziness falls out of the design (nothing is read until `Resolve()` is called), it is trivially faked in tests, and command-level flag validation runs before resolution, keeping error ordering natural.

## Consequences

**Positive**
- CI ad-hoc runs never open the profile file
- One entry point (`ResolveTarget(deps)`) also prints the table-mode diagnostic, so the AC-17 line is consistent

**Negative**
- A new environment-targeting command must call the helper; mitigated by the helper being one line and by testscript coverage per command

**Neutral**
- Switching to eager resolution later means adding annotations and moving the call; no data or format change

## Links

- Spec: [[../spec.md]] AC-05, AC-11, AC-13, AC-18
- SAD: [[../sad.md]] §4, §5
- Related ADR: [[0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence]]
