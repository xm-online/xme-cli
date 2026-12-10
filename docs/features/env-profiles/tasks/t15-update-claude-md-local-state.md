---
id: T15
title: "Update CLAUDE.md for saved-profile location, env vars and error reasons"
layer: "docs"
deps: ["T8"]
blocks: []
acs: ["AC-18"]
files_hint: ["CLAUDE.md"]
owner: "<TBD lead>"
estimate: "S"
context_budget: "S"
status: "todo"
---

# T15 — Update CLAUDE.md for saved-profile location, env vars and error reasons

## Place in the sequence

- **Blocked by:** T8 — Wire global flags, Deps and the shared target helper with its diagnostic line · **Blocks:** — · **Wave:** 5 (after its deps).
- **Lane:** own lane.

## Why (user story)

> **As an** Engineer building a later command group
> **I want** one shared way to obtain the resolved environment
> **so that** new commands need no environment logic of their own and the profile format stays unchanged.
>
> — `spec.md §4, US-08, verbatim` · full text: [spec.md](../spec.md)

Keeps the repo rules aligned so later command groups consume the resolver instead of re-implementing it.

## Inlined context

> Profiles in `<user config dir>/xme/config.yaml` (non-secret only). Tokens in the OS keychain, `0600` file fallback. Env overrides: `XME_PROFILE`, `XME_TOKEN`, `XME_CLIENT_ID`, `XME_CLIENT_SECRET`. Never store passwords.
>
> — `CLAUDE.md §Local state, current text, verbatim` · full text: [CLAUDE.md](../../../../CLAUDE.md)

> `~/.xme-cli/config.yaml`, precedence `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current profile; API key via `XME_API_KEY` or `--api-key`, ad-hoc only.
>
> — `adr/0003, Option 1 (chosen), verbatim` · full text: [0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md](../adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md)

> | CLAUDE.md and architecture-map still describe the OS config dir and "env vars always win" (root ADR-0004 already marked superseded in part) | Medium | Update CLAUDE.md in the implementation change; refresh the map with `/sdd:survey`; due before sdd:review | CLI lead |
>
> — `sad.md §11, risk row CLAUDE.md, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes.

## API contract

Internal — no CLI surface. Documents cli.md §2 (flags/env) and §5 (`reason`).

## Acceptance criteria

### AC-18 — cross-context

> **Given** a later command group (login, tenants) runs
> **When** it needs an environment
> **Then** it receives the environment resolved by these rules and no command group resolves environments on its own
>
> — `spec.md §5, AC-18, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] §Local state: `~/.xme-cli/config.yaml`, `XME_BASE_URL`, `XME_API_KEY` (never stored), precedence line — `CLAUDE.md`
- [ ] §Errors: optional `reason` in the JSON envelope — `CLAUDE.md`
- [ ] §Command shape: environment-targeting commands get the environment only via `ResolveTarget` — `CLAUDE.md`

## Edge cases

| Case | Behaviour |
|---|---|
| `XME_TOKEN`/`XME_CLIENT_*` | leave as is; their precedence is an open step-3 decision (sad §11) |

## Definition of Done

- [ ] CLAUDE.md states the new location, env vars, precedence and `reason` field
- [ ] No remaining mention of `<user config dir>/xme/config.yaml`
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
