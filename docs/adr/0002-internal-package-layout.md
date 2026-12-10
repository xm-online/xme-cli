---
status: Accepted
owner: "Architect"
reviewers: []
updated_at: "2026-12-10"
feature_size: ""
ticket: ""
---

# 0002 — Organize code as cmd/xme plus injected internal packages, one options struct per command

- **Status:** Accepted
- **Date:** 2026-12-10
- **Deciders:** CLI lead, during the survey foundation session

## Context

The CLI must serve three audiences (engineers, agents, CI) with separate input modes: flags-only by default and an explicit `--interactive` ([idea-brief §6](../idea-brief.md)). It must also be a cheap base for new command groups. The layout and command shape decide whether both goals hold as the command tree grows.

## Decision drivers

- Interactive and flags-only paths must not drift apart (idea-brief §6 risk)
- New command groups added without touching unrelated code
- Commands testable without a real terminal, network or keychain

## Considered options

1. **`cmd/xme` + `internal/{cli,config,auth,api,output,prompt}`, dependencies injected, one options struct per command filled by flags or prompts** — one execution path per command.
2. **Cobra-generator default layout (`cmd/` package with globals, Viper-bound flags)** — less upfront structure, global state hampers tests.
3. **Separate interactive command implementations** — simplest per command, two code paths that drift.

## Decision outcome

**Chosen:** Option 1. A single options struct and `Run(opts)` per command removes the drift risk; injection keeps commands testable with fakes.

## Consequences

**Positive**
- Prompts are only an alternative filler of the same struct; tests cover `Run` once
- Typed errors map uniformly to exit codes (0 ok, 1 general, 2 usage, 3 auth, 4 not found, 5 conflict/precondition)

**Negative**
- Slightly more boilerplate per command (options struct, constructor)

**Neutral**
- No Viper; env overrides are read explicitly in `internal/config`

## Links

- [architecture-map.md](../architecture-map.md) · [ADR-0001](0001-use-go-and-cobra.md)
