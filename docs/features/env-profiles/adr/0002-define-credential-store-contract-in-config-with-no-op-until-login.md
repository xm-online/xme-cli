---
status: Superseded by login 0001
owner: "XME CLI lead"
reviewers: ["Security Lead"]
updated_at: "2026-12-11"
feature_size: "S"
ticket: ""
---

# 0002 — Define the credential-store contract in config, with a no-op until login

- **Status:** Superseded by [login ADR-0001](../../login/adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md) (the key lives in the profile entry; the credential store, its no-op and the discard-failure branch are retired)
- **Date:** 2026-12-10
- **Deciders:** CLI lead, during the design walk

## Context

Removing a profile must actively discard its stored credentials (spec AC-10), and credentials must be bound to an identity so they are never presented to a different address (spec AC-16). Login and the credential store arrive in roadmap step 3; step 2 must fix the contract so step 3 does not change the profile format or rules.

## Decision drivers

- Credential-to-environment binding is the sharpest risk found in ideation (spec §1, §6.1)
- Step 3 must build on profiles without breaking changes (spec §2 goal 3, §7 KPI 1)
- No package globals (root ADR-0002); `config` must not import `auth`

## Considered options

1. **Interface in `config`, no-op until step 3** — `config` defines `Identity {Kind, Name, Address}` and `CredentialStore { Has(Identity) (bool, error); Discard(Identity) error }`; profile remove calls `Discard`, `remove --dry-run` calls `Has` (spec AC-08); step 2 wires `NoopCredentialStore` (Has → false).
2. **Removal hooks registry** — `config` exposes "on profile removed" callbacks that packages register at startup.

## Decision outcome

**Chosen:** Option 1. Explicit dependency through `Deps`, testable now with a recording fake (including the discard-failure path of AC-10), and the dependency direction stays `auth → config`.

## Consequences

**Positive**
- AC-10 and AC-16 are verifiable in step 2
- Step 3 implements one small two-method interface; identity is already normalized

**Negative**
- If several stores need removal events later, the interface grows or becomes a composite

**Neutral**
- `Identity.Address` is the normalized form (sad.md §8), so cosmetic address edits do not orphan credentials while path changes do

## Links

- Spec: [[../spec.md]] AC-10, AC-16, §6.1
- SAD: [[../sad.md]] §4, §6 flow 2
- Related ADR: [[0001-resolve-environment-lazily-through-an-injected-resolver]]
