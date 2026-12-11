---
status: Accepted
owner: "XME CLI lead"
reviewers: ["Security Lead"]
updated_at: "2026-12-11"
feature_size: "S"
ticket: ""
---

# 0001 — Retire the credential store and keep the key in the profile entry

- **Status:** Accepted
- **Date:** 2026-12-11
- **Deciders:** CLI lead, during the design walk

## Context

env-profiles ADR-0002 defined `CredentialStore {Has, Discard}` in `internal/config`, wired to a no-op "until login", with profile remove calling `Discard` and a `profile.credentials_not_discarded` failure branch. Login stores the key inside the profile entry (spec §1 decision 2), so removing the entry already removes the key in the same atomic file write. Spec §8 asked to keep, repoint or retire that contract before design.

## Decision drivers

- Removal deletes the key with its profile, leaving no copy in the profile folder (spec AC-10)
- Dry-run reports that a stored key would be removed (spec AC-10)
- Dependencies through `Deps`, no dead seams (root ADR-0002, CLAUDE.md)

## Considered options

1. **Retire** — delete `CredentialStore`, `NoopCredentialStore`, `Deps.Creds` and the `credentials_not_discarded` reason and branch; dry-run reads the entry.
2. **Repoint at the profile entry** — keep the interface; `Has` reads the entry, `Discard` does nothing because the entry is already gone.

## Decision outcome

**Chosen:** Option 1. With the key inside the entry there is no second store that can fail, so the interface and its error branch would only carry an unreachable path. Retiring it supersedes env-profiles ADR-0002.

## Consequences

**Positive**
- AC-10 holds by construction: one atomic write removes profile and key together
- Less code; one error reason and one dependency fewer

**Negative**
- If an OS keychain is reintroduced later, a store interface must be added again

**Neutral**
- `Identity` stays (resolve output and binding comparison use it); the dry-run JSON field `credentials_stored` keeps its name, now backed by the entry
- Breaking for the shipped contract: `profile.credentials_not_discarded` disappears (accepted in spec §1)

## Links

- Spec: [[../spec.md]] §1 decision 2, AC-10, §8
- SAD: [[../sad.md]] §4, §5
- Supersedes: env-profiles [[../../env-profiles/adr/0002-define-credential-store-contract-in-config-with-no-op-until-login]]
- Related ADR: [[0002-record-the-key-binding-as-plain-name-and-address-fields]]
