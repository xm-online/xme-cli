---
status: Accepted
owner: "XME CLI lead"
reviewers: ["Security Lead"]
updated_at: "2026-12-11"
feature_size: "S"
ticket: ""
---

# 0002 — Keep the stored key in the entry without a binding record

- **Status:** Accepted (rewritten in place 2026-12-11; first version "Record the key binding as plain name and address fields" was reversed by the spec revision of the same day)
- **Date:** 2026-12-11
- **Deciders:** CLI lead, during the design walk and the specify revision

## Context

The key lives in the profile entry (ADR-0001). The first design bound it to the profile name and normalized address it was saved for, so a renamed, copied or address-edited entry would not present its key. The spec revision (spec §1 decision "no binding", §3) dropped that: the entry holds exactly name, address, key and creation date, and the key moves with the entry. The on-disk shape lives in profile file version 1 and is hard to change once users have files.

## Decision drivers

- Entry fields exactly name, address, key, creation date (spec §1, AC-15)
- File stays v1 with optional fields and loads in the shipped release; unknown keys preserved (spec §6 format compatibility, AC-15)
- A hand-edited key that breaks the key rules is not presented (spec AC-14)
- Simplicity over the accepted residual risk of misdirection by copy or address edit (spec §3, §6.1)

## Considered options

1. **No binding: `name`, `base_url`, `api_key`, `create_date`** — the key belongs to the entry; validity is checked by the key rules only.
2. **Plain binding fields** — the entry also holds `api_key_saved_for: {name, base_url}`; a mismatch makes the key unbound (the first version of this ADR).
3. **Fingerprint** — the entry holds a hash of the lowercased name and normalized address.

## Decision outcome

**Chosen:** Option 1 (user, specify revision 2026-12-11). Fewer fields and no unbound state; the misdirection risk is documented instead of mitigated. On load: a blank or absent `api_key` → state none; a non-string value or a key breaking the key rules after trimming → state invalid (only that profile); otherwise → stored. `create_date` is an RFC 3339 UTC timestamp written by every add, never back-filled, ignored when missing or unparsable, shown in no output.

## Consequences

**Positive**
- Simple shape, no comparison logic, no unbound state or reasons
- Unknown-key preservation lets the shipped CLI round-trip the new fields

**Negative**
- A copied block or an edited address sends the key to another environment (spec §6.1 residual risk, flagged to the security review)

**Neutral**
- Adding a binding later means a new optional field and treating existing keys as unbound or grandfathered: a v1-compatible change, but a behaviour change for users

## Links

- Spec: [[../spec.md]] §1, §3, AC-14, AC-15, §6.1
- SAD: [[../sad.md]] §4, §5, §8
- Related ADR: [[0001-retire-credential-store-and-keep-the-key-in-the-profile-entry]], [[0003-choose-the-api-key-in-the-environment-resolver]]
