---
status: Draft
owner: "XME CLI lead"
reviewers: []
updated_at: "2026-12-10"
feature_size: "S"
---

# Data model — env-profiles

> No database (architecture-map `migration_tool: ""`). The only persisted data is the saved-profile file `~/.xme-cli/config.yaml` ([ADR-0003](./adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md)). This document fixes its format version 1 and the in-memory types the resolver produces. **Zero SQL migrations**; the migration concern is the file's `version` field and upgrade rule (below).

## ER diagram

```mermaid
erDiagram
    PROFILE_FILE ||--o{ PROFILE : contains
    PROFILE_FILE |o--o| PROFILE : "current points to"
    ENVIRONMENT ||--|| IDENTITY : carries
    PROFILE ||--o{ ENVIRONMENT : "resolves to"
    PROFILE_FILE {
        int version
        string current
    }
    PROFILE {
        string name
        string base_url
    }
    ENVIRONMENT {
        string source
        string api_key
    }
    IDENTITY {
        string kind
        string name
        string address
    }
```

`PROFILE_FILE` and `PROFILE` are persisted; `ENVIRONMENT` and `IDENTITY` exist in memory only (an ad-hoc environment has no `PROFILE`).

## Entities

### `profile_file` (persisted, aggregate root)

File `~/.xme-cli/config.yaml`; folder mode `0700`, file mode `0600`.

| Field | Type | Constraints | Notes |
|---|---|---|---|
| `version` | integer | required, `1` for this format | Unknown higher value → refuse read-only (spec AC-05); missing → treat file as malformed |
| `current` | string | optional; empty or the name of an existing profile (case-insensitive match) | A dangling name is not repaired on read; resolving through it fails as not found (spec AC-14) |
| `profiles` | list of `profile` | optional; absent = empty | Order = insertion order |
| *(unknown keys)* | any | preserved on rewrite | So a newer optional v1 field survives a write by an older v1.x CLI |

**Aggregate root:** root. All writes go through it (load → change → atomic replace).
**Access patterns:** load whole file (small: tens of profiles); no partial reads.
**Constraints:** at most one profile per name, case-insensitive (spec AC-03); enforced by the profile store on write and checked on load (a hand-edited case collision → malformed-file error naming the names).

### `profile` (persisted, owned by `profile_file`)

| Field | Type | Constraints | Notes |
|---|---|---|---|
| `name` | string | required, `[A-Za-z0-9_-]{1,64}`, unique case-insensitive | Stored as typed (spec AC-02, AC-03) |
| `base_url` | string | required, absolute `http`/`https`, host, optional port and path; no userinfo, query or fragment | Stored normalized: lowercase scheme and host, default port and trailing slash removed (spec AC-02c) |
| *(unknown keys)* | any | preserved on rewrite | Room for later optional fields (e.g. per-service overrides, production guard) |

**Aggregate root:** `profile_file`.

### `environment` (in memory, produced by the resolver)

| Field | Type | Notes |
|---|---|---|
| `identity` | `identity` | Binding key for credentials (spec AC-16) |
| `source` | enum `profile_flag` \| `address_flag` \| `address_env` \| `profile_env` \| `current_profile` | Winning source (spec AC-13, AC-15, AC-17) |
| `api_key` | secret string | Ad-hoc only; never persisted, logged or printed (spec AC-11, §6.1) |

### `identity` (in memory; contract for step 3 per [ADR-0002](./adr/0002-define-credential-store-contract-in-config-with-no-op-until-login.md))

| Field | Type | Notes |
|---|---|---|
| `kind` | enum `saved` \| `ad_hoc` | Ad-hoc never carries a saved name |
| `name` | string | Saved profile name as stored; empty for ad-hoc |
| `address` | string | Normalized `base_url`; equality is exact string equality after normalization |

Credential lookup key in step 3 = (`kind`, lowercased `name`, `address`): an address changed by hand no longer matches, and cosmetic spellings of one address do.

## Format versioning (replaces migrations)

| Case on read | Behaviour |
|---|---|
| Home folder unknown (HOME / USERPROFILE unset) | Stop: reads fail as `profile.file_unreadable`, writes as `profile.file_write_failed`; never fall back to the working directory |
| File or folder absent | No saved profiles; nothing created until the first write |
| `version` = current (1) | Use as is; each `base_url` is validated and normalized in memory (a hand-edited spelling is rewritten on the next CLI write, without the upgrade notice) |
| `version` < current (future) | Use as is, read-only; first CLI write saves in the current format and prints a one-line upgrade notice (spec AC-05b) |
| `version` > current, malformed YAML, missing `version`, case-colliding names, invalid name, `base_url` failing the address rules, unreadable file | Stop with an error naming the file and the problem (exit 1); never modify the file (spec AC-05) |

Writes: serialize → temp file in `~/.xme-cli/` → fsync → rename over `config.yaml`. No lock; integrity guaranteed, lost entries under parallel writes accepted (spec §1 decision, sad §8).

Example (version 1):

```yaml
version: 1
current: dev
profiles:
  - name: dev
    base_url: https://dev.xme.example.test
  - name: Stage
    base_url: https://stage.xme.example.test/gw
```

## Indexes

<!-- N/A: no database; the file is loaded whole (tens of entries), lookups are in-memory linear scans by case-insensitive name. -->

## Test fixtures

Not in any migration folder; Go test helpers and testscript files, addresses on `example.test` only:

- `testdata/config/v1-valid.yaml` — two profiles, current set (format-compatibility fixture, NFR "100% of per-format fixture files load").
- `testdata/config/v1-unknown-keys.yaml` — unknown top-level and per-profile keys (preserve-on-rewrite test).
- `testdata/config/v2-future.yaml`, `malformed.yaml`, `case-collision.yaml`, `dangling-current.yaml` — refusal / not-found cases.
- `newProfileFile(t, profiles...)` helper writing a temp `~/.xme-cli/config.yaml` under a test home dir passed through `Deps`.
