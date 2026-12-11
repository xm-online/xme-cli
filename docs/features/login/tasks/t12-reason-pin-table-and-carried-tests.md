---
id: T12
title: "Pin every error reason to its exit code and close the env-profiles carried test gaps"
layer: "tests"
deps: ["T3", "T6"]
blocks: ["T13"]
acs: ["AC-07", "AC-13"]
files_hint: ["internal/cli/errmap_test.go", "internal/cli/envtarget_test.go", "internal/cli/testdata/script/profile_adhoc_malformed_file.txtar", "internal/cli/profile/add_test.go"]
owner: "CLI lead"
estimate: "S"
context_budget: "S"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T12 — Pin every error reason to its exit code and close the env-profiles carried test gaps

## Place in the sequence

- **Blocked by:** T3 — Retire CredentialStore and back remove --dry-run with the entry's key, T6 — Add RequireKey with auth.key_missing / auth.key_invalid and the new --api-key help text · **Blocks:** T13 — Update CLAUDE.md, root ADR-0004, internal/auth doc and the carried open-question rows · **Wave:** 5.
- **Lane:** shares `internal/cli/envtarget_test.go` with T6; shares `internal/cli/profile/add_test.go` with T9 — serialized.

## Why (user story)

> **As an** Engineer or AI agent **I want** commands that target a saved profile to use the key stored for it **so that** I only choose the profile, never the key.
>
> — `spec.md §4, US-02, verbatim` · full text: [spec.md](../spec.md)

It locks the error contract agents rely on and closes the test gaps env-profiles left for this step.

## Inlined context

> Carried from env-profiles §8 (due "before the step 3 spec"): error-reason pin table; `env.api_key_unused` AC (now reversed by this spec); missing tests for env-profiles AC-10, AC-11, AC-16, AC-18; typed reason for a failed dry-run credentials check (T4-1). Default now: resolve in this feature's tasks; T4-1 no longer applies (credential store retired, ADR-0001).
>
> — `spec.md §8, row 7, verbatim` · full text: [spec.md](../spec.md)

> Add a unit table pinning every cli.md §5 error reason to its exit code and JSON `code`; txtar scripts check only for a non-zero exit (review #8)
> Missing tests: AC-16 hand-edited address does not reuse credentials; AC-10 re-added profile starts logged out; AC-11 ad-hoc resolve ignores a malformed file present (e2e); AC-18 single reader of selection sources (review #11-#13)
>
> — `env-profiles/spec.md §8, rows 1 and 3, abridged` · full text: [spec.md](../../env-profiles/spec.md)

**Mapping now:** AC-10 → re-added profile (flags-only) has key state `none`; AC-11 → e2e as written; AC-18 → test that `config.NewResolver` is called only from `internal/cli/envtarget.go`; AC-16 and the `env.api_key_unused` AC → obsolete (no binding, ADR-0002; reversed, spec §1); T4-1 → obsolete (ADR-0001).

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. (No database in this repo; the profile file format is untouched by this task.)

## API contract

Pins the `reason` → `code` → exit rows of env-profiles contracts/cli.md §5 plus login contracts/cli.md §5 (`auth.key_missing` and `auth.key_invalid` → `auth` → 3; `env.api_key_unused`, `profile.credentials_not_discarded` absent).

## Acceptance criteria

### AC-07 (US-03) — error

> **Given** saved profile "stage" has no stored key
> **When** an AI agent runs a command that calls the environment with no key flag and no API key environment variable
> **Then** the system fails as an authentication problem, names the profile, and lists the ways to provide a key (re-add the profile interactively, the key flag, the environment variable); commands that do not call the environment still work
>
> — `spec.md §5, AC-07, verbatim` · full text: [spec.md](../spec.md)

### AC-13 (US-02) — cross-context

> **Given** a later command group (tenants, step 4) calls an environment
> **When** it needs credentials
> **Then** it receives the key chosen by these rules together with the resolved environment, and no command group reads a key from flags, variables or the file on its own
>
> — `spec.md §5, AC-13, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Table test: every reason constant → `clierr` exit code and JSON `code`, including the two auth reasons — `internal/cli/errmap_test.go`
- [ ] Test: remove a keyed profile, re-add it flags-only, key state `none` — `internal/cli/profile/add_test.go`
- [ ] e2e: `XME_BASE_URL` + `XME_API_KEY` with a malformed profile file present → resolve succeeds as ad-hoc, file untouched — `testdata/script/profile_adhoc_malformed_file.txtar`
- [ ] Single-reader test (AST or grep over `internal/`): only `internal/cli/envtarget.go` constructs the resolver — `internal/cli/envtarget_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| A reason constant added later without a pin row | the table test fails (iterate over all constants) |
| Removed reasons | asserted absent |

## Definition of Done

- [ ] `go test ./internal/cli/...` passes
- [ ] spec §8 row 7 items each map to a test or an obsolete note (T13 records it)
- [ ] lint + vet clean
