---
id: T2
title: "Define Identity and the CredentialStore contract with a no-op store"
layer: "domain"
deps: []
blocks: ["T5", "T6"]
acs: ["AC-16"]
files_hint: ["internal/config/identity.go", "internal/config/identity_test.go"]
owner: "<TBD lead>"
estimate: "S"
context_budget: "S"
status: "todo"
---

# T2 — Define Identity and the CredentialStore contract with a no-op store

## Place in the sequence

- **Blocked by:** — · **Blocks:** T5 — Implement the profile store: add, list, get, set current, remove, T6 — Implement the environment resolver with flag-first precedence · **Wave:** 1 (no deps, starts immediately).
- **Lane:** own lane.

## Why (user story)

> **As an** AI agent
> **I want** a documented precedence between flags, environment variables and the current profile, and to check the resolved environment before acting
> **so that** I never act on an environment I did not intend.
>
> — `spec.md §4, US-06, verbatim` · full text: [spec.md](../spec.md)

Fixes the identity that credentials bind to and the discard/has contract step 3 implements, so resolver and profile store can depend on it now.

## Inlined context

> `config` defines `Identity {Kind, Name, Address}` and `CredentialStore { Has(Identity) (bool, error); Discard(Identity) error }`; profile remove calls `Discard`, `remove --dry-run` calls `Has` (spec AC-08); step 2 wires `NoopCredentialStore` (Has → false). Dependency direction stays `auth → config`.
>
> — `adr/0002, Option 1 + Decision outcome, abridged` · full text: [0002-define-credential-store-contract-in-config-with-no-op-until-login.md](../adr/0002-define-credential-store-contract-in-config-with-no-op-until-login.md)

> | `kind` | enum `saved` \| `ad_hoc` | Ad-hoc never carries a saved name |
> | `name` | string | Saved profile name as stored; empty for ad-hoc |
> | `address` | string | Normalized `base_url`; equality is exact string equality after normalization |
>
> Credential lookup key in step 3 = (`kind`, lowercased `name`, `address`): an address changed by hand no longer matches, and cosmetic spellings of one address do.
>
> — `data-model.md §Entities, identity, verbatim` · full text: [data-model.md](../data-model.md)

> Layering follows root ADR-0002: Cobra commands in `internal/cli/<group>/` (ports), domain + persistence in `internal/config/` (app + infra), rendering in `internal/output/`. `config` imports nothing from `cli`, `auth` or `api`; `auth` (step 3) will import `config` for `Identity`.
>
> — `sad.md §5, building block view intro, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. In-memory type only:

| Field | Type | Change |
|---|---|---|
| `identity.kind` | enum `saved` \| `ad_hoc` | added |
| `identity.name` | string | added |
| `identity.address` | string | added |

— `data-model.md §Entities, identity, abridged` · full text: [data-model.md](../data-model.md)

## API contract

Internal — no CLI surface. Feeds `Environment.kind/name/address` in cli.md §4.

## Acceptance criteria

### AC-16 — authorization

> **Given** any command that targets an environment
> **When** the environment is resolved
> **Then** the result always carries the identity that credentials must be bound to: the saved profile name plus its address, or "ad-hoc" plus the address; an ad-hoc profile never carries a saved profile's identity, and a saved profile whose address was changed by hand no longer matches its stored credentials, so stored credentials are never presented to a different address; login (step 3) must bind credentials to this identity
>
> — `spec.md §5, AC-16, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `IdentityKind` (`saved`, `ad_hoc`), `Identity{Kind, Name, Address}`, `Identity.Key()` = kind + lowercased name + address — `internal/config/identity.go`
- [ ] `CredentialStore` interface `Has(Identity) (bool, error)`, `Discard(Identity) error`; `NoopCredentialStore` (Has → false, Discard → nil) — `internal/config/identity.go`
- [ ] Unit tests: key equality for `Dev`/`dev`, inequality across addresses and kinds — `internal/config/identity_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| same name, different address | different key (hand-edited address no longer matches) |
| ad-hoc and saved with the same address | different key (kind differs) |
| `Dev` vs `dev`, same address | same key |

## Definition of Done

- [ ] Unit tests for `Identity.Key()` pass for every edge case above
- [ ] `NoopCredentialStore` satisfies `CredentialStore` (compile-time assertion)
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
