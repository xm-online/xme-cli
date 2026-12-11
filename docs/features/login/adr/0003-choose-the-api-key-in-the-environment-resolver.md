---
status: Accepted
owner: "XME CLI lead"
reviewers: ["Tech Lead"]
updated_at: "2026-12-11"
feature_size: "S"
ticket: ""
---

# 0003 — Choose the API key in the environment resolver

- **Status:** Accepted (amended 2026-12-11 after the spec revision: key state stored / invalid / none, `auth.key_invalid` replaces `auth.key_unbound`, per-run keys used as given)
- **Date:** 2026-12-11
- **Deciders:** CLI lead, during the design walk

## Context

Every environment-targeting command needs one key chosen in the order key flag > stored key > `XME_API_KEY` (spec §1 decision 4), with its source and state visible in resolve output (AC-08). No command group may read keys itself (AC-13). Today `config.Resolver` picks the environment, holds a key for ad-hoc targets only, and rejects the key flag with a saved profile (`env.api_key_unused`).

## Decision drivers

- One entry point for later command groups (spec AC-13, env-profiles ADR-0001)
- Precedence owned in one place and testable as a table (QG-2)
- Key resolution overhead p95 ≤ 20 ms per command, no network (spec §6)

## Considered options

1. **Extend `config.Resolver`** — `Resolve()` returns the environment with `APIKey`, `KeySource` (flag / stored / env / none) and `KeyState` (stored / invalid / none); `env.api_key_unused` removed.
2. **Separate key resolver in `internal/auth`** — `config.Resolver` returns the environment; `auth.KeyResolver` picks the key from flag, entry and env var.

## Decision outcome

**Chosen:** Option 1. The resolver already reads the flag, the env var and the winning entry, so precedence stays in one package and `ResolveTarget` stays the single call. A helper `RequireKey(env)` in `internal/cli` turns "no usable key" into an Auth error (`auth.key_missing` / `auth.key_invalid`) for commands that call the environment; commands that do not call it keep working (AC-07). An invalid stored key is not presented and the env var does not fill in; the key flag still wins (AC-14). Per-run keys from the flag or the env var are used as given, without the key rules (AC-05, AC-06).

## Consequences

**Positive**
- One resolver, one struct for resolve output and for step 4
- The whole precedence table is unit-testable without the CLI

**Negative**
- `config` grows key logic; `internal/auth` stays empty

**Neutral**
- Breaking for the shipped contract: the key flag with a saved profile becomes valid (accepted in spec §1 decision 4)

## Links

- Spec: [[../spec.md]] §1 decision 4, AC-04 to AC-08, AC-13, AC-14
- SAD: [[../sad.md]] §4, §6 flow 1, §8
- Related ADR: env-profiles [[../../env-profiles/adr/0001-resolve-environment-lazily-through-an-injected-resolver]], [[0002-keep-the-stored-key-in-the-entry-without-a-binding-record]]
