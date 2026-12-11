---
id: T13
title: "Update CLAUDE.md, root ADR-0004, internal/auth doc and the carried open-question rows"
layer: "docs"
deps: ["T6", "T10", "T12"]
blocks: []
acs: ["AC-13"]
files_hint: ["CLAUDE.md", "docs/adr/0004-profiles-file-with-env-overrides.md", "internal/auth/doc.go", "docs/features/env-profiles/spec.md", "docs/features/login/spec.md", "docs/features/login/sad.md"]
owner: "CLI lead"
estimate: "S"
context_budget: "S"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T13 — Update CLAUDE.md, root ADR-0004, internal/auth doc and the carried open-question rows

## Place in the sequence

- **Blocked by:** T6 — Add RequireKey with auth.key_missing / auth.key_invalid and the new --api-key help text, T10 — Redact every known key from errors, warnings and diagnostics, T12 — Pin every error reason to its exit code and close the env-profiles carried test gaps · **Blocks:** nothing · **Wave:** 6.
- **Lane:** own lane.

## Why (user story)

> **As an** Engineer or AI agent **I want** commands that target a saved profile to use the key stored for it **so that** I only choose the profile, never the key.
>
> — `spec.md §4, US-02, verbatim` · full text: [spec.md](../spec.md)

It keeps the rules every later command group reads (CLAUDE.md) consistent with what this feature built.

## Inlined context

> CLAUDE.md "Local state" ("the key is never stored") and root ADR-0004 (token storage, "secrets never stored in plain config files") are reversed by this feature and must be updated in the same change; the CLAUDE.md "Errors and exit codes" reason list too (remove `env.api_key_unused`, add `auth.key_missing`, `auth.key_invalid`)
>
> — `sad.md §2, Conventions bullet 3, verbatim` · full text: [sad.md](../sad.md)

> `internal/auth` stays empty (its package comment is updated); step 4's `internal/api` wrapper consumes the key from the resolved environment.
>
> — `sad.md §5, intro, abridged` · full text: [sad.md](../sad.md)

> Superseded elsewhere: env-profiles ADR-0002 (by 0001); root ADR-0004 token storage part and "secrets never stored in plain config files" (by spec §1 decision 2 and 0001).
>
> — `sad.md §9, footer, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. (No database in this repo; the profile file format is untouched by this task.)

## API contract

Documents the reason list of contracts/cli.md §5; no surface change.

## Acceptance criteria

### AC-13 (US-02) — cross-context

> **Given** a later command group (tenants, step 4) calls an environment
> **When** it needs credentials
> **Then** it receives the key chosen by these rules together with the resolved environment, and no command group reads a key from flags, variables or the file on its own
>
> — `spec.md §5, AC-13, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] CLAUDE.md: Local state (key stored in the profile entry via interactive add, order flag > stored > `XME_API_KEY`, owner-only file), reason examples (drop `env.api_key_unused`, add `auth.key_missing`), `RequireKey` for environment callers, Deps (`Creds` removed, `Now` added) — `CLAUDE.md`
- [ ] ADR-0004: status note "Partly superseded by login ADR-0001 (keys in the profile file)" — `docs/adr/0004-profiles-file-with-env-overrides.md`
- [ ] Package comment: empty until a non-key auth method is needed — `internal/auth/doc.go`
- [ ] Close env-profiles §8 carried rows and login spec §8 row 7 + sad §11 row with pointers to T12 / obsolete notes — `docs/features/env-profiles/spec.md`, `docs/features/login/spec.md`, `docs/features/login/sad.md`

## Edge cases

| Case | Behaviour |
|---|---|
| CLAUDE.md example reason no longer exists in code | replaced; grep the reason list against `internal/config/errors.go` and `envtarget.go` |

## Definition of Done

- [ ] Every reason named in CLAUDE.md exists in code; none removed by this feature remains
- [ ] `go build ./...` still passes (doc.go)
- [ ] markdown renders (no broken links in the touched files)
- [ ] lint + vet clean
