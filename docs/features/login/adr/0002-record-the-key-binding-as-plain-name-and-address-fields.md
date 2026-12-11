---
status: Accepted
owner: "XME CLI lead"
reviewers: ["Security Lead"]
updated_at: "2026-12-11"
feature_size: "S"
ticket: ""
---

# 0002 — Record the key binding as plain name and address fields

- **Status:** Accepted
- **Date:** 2026-12-11
- **Deciders:** CLI lead, during the design walk

## Context

A stored key must be presented only for the profile name and normalized address it was saved for (spec §1 decision 6, AC-11). Copied, renamed or address-edited entries must be detected; replacing only the key text in a CLI-saved entry keeps the binding (AC-12); a rename that only changes letter case is not a rename. The on-disk shape lives in profile file version 1 and is hard to change once users have files.

## Decision drivers

- A key never reaches another environment (spec §2 goal 2, US-06)
- The file stays v1 with optional fields and loads in the shipped release (spec §6 format compatibility)
- Errors must say why a key is unbound without quoting it (spec AC-08, AC-09, AC-11)

## Considered options

1. **Plain fields** — the entry gains `api_key` and `api_key_saved_for: {name, address}` written by interactive add.
2. **Fingerprint** — the entry gains `api_key` and a hash of the lowercased name and the normalized address.

## Decision outcome

**Chosen:** Option 1. Readable and debuggable, and the reason can name which part changed (name or address). A fingerprint is no more tamper-proof (anyone can recompute it) and can only report "mismatch". Comparison on load: name ignoring letter case, address after normalization; a blank key counts as no key (the env var fills in); otherwise a missing or mismatched record, or a key breaking the key rules, makes the key unbound. Final field names are fixed at the `api` / data-model stage.

## Consequences

**Positive**
- AC-11 and AC-12 hold with a simple comparison; the binding does not include the key, so editing the key text keeps it
- Unknown-key preservation lets the shipped CLI round-trip the new fields

**Negative**
- The binding is visible and forgeable by hand; it guards against accidents, not tampering (spec §6.1)

**Neutral**
- An address edit that only changes normalization-insignificant parts (case, default port, trailing slash) keeps the binding

## Links

- Spec: [[../spec.md]] §1 decision 6, AC-11, AC-12, §6.1
- SAD: [[../sad.md]] §4, §5
- Related ADR: [[0001-retire-credential-store-and-keep-the-key-in-the-profile-entry]], [[0003-choose-the-api-key-in-the-environment-resolver]]
