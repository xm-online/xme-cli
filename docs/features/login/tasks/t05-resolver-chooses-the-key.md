---
id: T5
title: "Choose the key in config.Resolver: flag > stored > XME_API_KEY, with source and state"
layer: "app"
deps: ["T2"]
blocks: ["T6", "T8"]
acs: ["AC-04", "AC-05", "AC-06", "AC-14"]
files_hint: ["internal/config/resolve.go", "internal/config/resolve_test.go", "internal/config/errors.go"]
owner: "CLI lead"
estimate: "M"
context_budget: "M"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T5 — Choose the key in config.Resolver: flag > stored > XME_API_KEY, with source and state

## Place in the sequence

- **Blocked by:** T2 — Load and keep api_key and create_date in the v1 profile file; file errors without parser text · **Blocks:** T6 — Add RequireKey with auth.key_missing / auth.key_invalid and the new --api-key help text, T8 — Show key state, tail and source in profile list, show and resolve; warn profile.key_unused · **Wave:** 3.
- **Lane:** shares `internal/config/errors.go` with T3 — serialized.

## Why (user story)

> **As an** Engineer or AI agent **I want** commands that target a saved profile to use the key stored for it **so that** I only choose the profile, never the key.
>
> — `spec.md §4, US-02, verbatim` · full text: [spec.md](../spec.md)

It is the single place that decides which key a command presents, and reports where it came from.

## Inlined context

> **Chosen:** Option 1. The resolver already reads the flag, the env var and the winning entry, so precedence stays in one package and `ResolveTarget` stays the single call. [...] An invalid stored key is not presented and the env var does not fill in; the key flag still wins (AC-14). Per-run keys from the flag or the env var are used as given, without the key rules (AC-05, AC-06).
>
> — `adr/0003, Decision outcome, abridged` · full text: [adr](../adr/)

> alt ad-hoc target with no key flag and no env var → usage error, missing API key for ad-hoc target
> else key flag given → environment, key from flag as given, source flag
> else stored key valid → environment, stored key, source stored
> else stored key invalid → environment, no key, source none, state invalid
> else no stored key and env var set → environment, key from env var as given, source env
> else no key anywhere → environment, no key, source none, state none
>
> — `sad.md §6, Flow 1 resolver branches, abridged` · full text: [sad.md](../sad.md)

> **Hard rule:**
> Key resolution overhead p95 ≤ 20 ms per command (unchanged from env-profiles), no network
>
> — `spec.md §6, NFR Key resolution overhead p95, abridged` · full text: [spec.md](../spec.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Notes | Change |
|---|---|---|---|
| `api_key` | secret string | Chosen key: flag (as given) > stored (trimmed, valid) > `XME_API_KEY` (as given, only when no key is stored); never serialized or formatted (`json:"-"`, `String`/`Format` hide it) | now also set for saved profiles |
| `key_source` | enum `flag` \| `stored` \| `env` \| `none` | Shown by resolve (spec AC-08) | added |
| `key_state` | enum `stored` \| `invalid` \| `none` | State of the winning saved profile's stored key; `none` for ad-hoc targets (spec AC-08) | added |

— `data-model.md §Entities, environment (in memory), abridged` · full text: [data-model.md](../data-model.md)

## API contract

> | Winner | Rank 1 | Rank 2 | Rank 3 | Nothing found |
> |---|---|---|---|---|
> | Saved profile | `--api-key` → source `flag` | stored key with state `stored` → source `stored` | `XME_API_KEY`, **only if the state is `none`** → source `env` | source `none` |
> | Ad-hoc | `--api-key` → `flag` | — | `XME_API_KEY` → `env` | usage `env.api_key_missing` at resolve time (unchanged) |
>
> - No key, or an invalid one, is **not** an error at resolve time for a saved profile [...]
> - `env.api_key_unused` no longer exists: `--api-key` with a saved winner is valid (spec §1).
>
> — `contracts/cli.md §2.1, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-04 (US-02) — authorization

> **Given** profile "dev" has a stored key and no key flag is given (the presentation rule: a stored key is presented for its own profile and an exported key never replaces it)
> **When** an Engineer or AI agent runs a command that targets "dev" (by profile flag, profile variable or as the current profile), even with the API key environment variable set
> **Then** the command uses the key stored for "dev" and reports the stored key as its key source; the ignored environment variable produces no warning
>
> — `spec.md §5, AC-04, verbatim` · full text: [spec.md](../spec.md)

### AC-05 (US-03) — happy path

> **Given** any winning profile, saved or ad-hoc
> **When** a CI pipeline or AI agent gives a key with the key flag
> **Then** the command uses that key for this run only, as given (the key rules of AC-02 apply to stored keys only), reports the flag as its key source, and saves nothing
>
> — `spec.md §5, AC-05, verbatim` · full text: [spec.md](../spec.md)

### AC-06 (US-03) — happy path

> **Given** saved profile "stage" has no stored key
> **When** a CI pipeline runs a command targeting "stage" with the API key environment variable set and no key flag
> **Then** the command uses the key from the environment variable as given (the key rules of AC-02 apply to stored keys only) and reports it as the key source
>
> — `spec.md §5, AC-06, verbatim` · full text: [spec.md](../spec.md)

### AC-14 (US-02) — error

> **Given** the entry of profile "dev" holds a stored key that breaks the key rules of AC-02 after the same trimming (edited by hand)
> **When** a command targets "dev" with no key flag, with or without the API key environment variable set
> **Then** the system does not present that key and the environment variable does not fill in; a command that calls the environment fails as an authentication problem, names the profile, says its stored key is invalid, and lists the remedies (re-add the profile with its key, or give a key with the key flag, which still wins over an invalid stored key); a blank stored key counts as no key (AC-06, AC-07 apply); other profiles keep working
>
> — `spec.md §5, AC-14, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add `KeySource` (`flag|stored|env|none`) and `KeyState` to `Environment`; `APIKey` now set for saved winners too; keep `json:"-"` and the `String`/`GoString`/`Format` guards — `internal/config/resolve.go`
- [ ] Implement the rank table above using the winning entry's key state from T2; the env var fills in only when the state is `none` — `internal/config/resolve.go`
- [ ] Delete the `env.api_key_unused` branch and `ReasonEnvAPIKeyUnused` — `internal/config/resolve.go`, `internal/config/errors.go`
- [ ] Table tests over flag × stored(valid/blank/invalid/non-text/hand-replaced) × env, saved and ad-hoc; assert `%v`, `%+v`, `%#v` of the environment never contain the key — `internal/config/resolve_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| Valid stored key and `XME_API_KEY` set | stored key, source `stored`, no warning (AC-04) |
| Invalid stored key, `XME_API_KEY` set, no flag | no key, source `none`, state `invalid`; env var ignored (AC-14) |
| Invalid stored key and `--api-key` | flag key as given, source `flag`, state `invalid` |
| `--api-key` with inner spaces | used as given, no key rules (AC-05) |
| Ad-hoc winner, no flag, no env var | `env.api_key_missing` usage error, unchanged |
| Ad-hoc winner | state `none` always |

## Definition of Done

- [ ] `internal/config/resolve_test.go` passes
- [ ] `internal/cli/p95_test.go` / latency test still passes (≤ 20 ms p95)
- [ ] every Hard Rule inlined above still holds
- [ ] lint + vet clean
