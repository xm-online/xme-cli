---
status: Draft
owner: "XME CLI lead"
reviewers: []
updated_at: "2026-12-11"
feature_size: "S"
---

# Data model — login

> No database (architecture-map `migration_tool: ""`). The only persisted data is the saved-profile file `~/.xme-cli/config.yaml`, format version 1, defined by env-profiles [data-model](../env-profiles/data-model.md). This feature adds two **optional** fields to each profile entry ([ADR-0002](./adr/0002-keep-the-stored-key-in-the-entry-without-a-binding-record.md)) and the key fields of the in-memory environment ([ADR-0003](./adr/0003-choose-the-api-key-in-the-environment-resolver.md)). **Zero SQL migrations, no version bump**; compatibility is handled by optional fields and unknown-key preservation.

## ER diagram

```mermaid
erDiagram
    PROFILE_FILE ||--o{ PROFILE : contains
    PROFILE_FILE |o--o| PROFILE : "current points to"
    PROFILE ||--o{ ENVIRONMENT : "resolves to"
    ENVIRONMENT ||--|| IDENTITY : carries
    PROFILE_FILE {
        int version
        string current
    }
    PROFILE {
        string name
        string base_url
        string api_key
        string create_date
    }
    ENVIRONMENT {
        string source
        string api_key
        string key_source
        string key_state
    }
    IDENTITY {
        string kind
        string name
        string address
    }
```

`PROFILE_FILE` and `PROFILE` are persisted; `ENVIRONMENT` and `IDENTITY` exist in memory only. New in this feature: `PROFILE.api_key`, `PROFILE.create_date`, `ENVIRONMENT.key_source`, `ENVIRONMENT.key_state`; `ENVIRONMENT.api_key` now also carries a stored or env-var key for saved profiles.

## Entities

### `profile_file` (persisted, aggregate root) — unchanged

Same as env-profiles: `version` (required, `1`), `current`, `profiles`, unknown keys preserved. Folder `0700`, file `0600`, atomic replace. **Aggregate root:** all writes go through it (load → change → atomic replace).

### `profile` (persisted, owned by `profile_file`) — two optional fields added

| Field | Type | Constraints | Notes |
|---|---|---|---|
| `name` | string | unchanged: required, `[A-Za-z0-9_-]{1,64}`, unique case-insensitive | |
| `base_url` | string | unchanged: required, normalized address | |
| `api_key` | string | optional; written only by interactive add, trimmed, one unbroken line (key rules, spec AC-02; each character printable ASCII `0x21`–`0x7E`, spec §8 decision 2026-12-11) | Absent, `null` or blank → key state `none`. Other non-string values or breaking the key rules after trimming → `invalid` for this profile only; the file still loads (spec AC-14). Hand-replaced or hand-added text that passes the rules → `stored` (spec AC-15). Never printed beyond the last-4 tail (keys > 8 characters) |
| `create_date` | string, RFC 3339 UTC timestamp | optional; written by every add (interactive and flags-only) from `Deps.Now` | Never back-filled for older entries; missing or unparsable → ignored, never an error; appears in no output (spec AC-15) |
| *(unknown keys)* | any | preserved on rewrite | Unchanged from env-profiles |

**Aggregate root:** `profile_file`. No binding fields (ADR-0002): the key moves with the entry on rename, copy or address edit.

### `environment` (in memory, produced by the resolver) — key fields added

| Field | Type | Notes |
|---|---|---|
| `identity` | `identity` | Unchanged |
| `source` | enum (unchanged) | Winning profile source |
| `api_key` | secret string | Chosen key: flag (as given) > stored (trimmed, valid) > `XME_API_KEY` (as given, only when no key is stored); never serialized or formatted (`json:"-"`, `String`/`Format` hide it) |
| `key_source` | enum `flag` \| `stored` \| `env` \| `none` | Shown by resolve (spec AC-08) |
| `key_state` | enum `stored` \| `invalid` \| `none` | State of the winning saved profile's stored key; `none` for ad-hoc targets (spec AC-08) |

### `identity` (in memory) — unchanged

`kind`, `name`, `address`. No longer a credential-store key: `CredentialStore` is retired ([ADR-0001](./adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md)).

## Format versioning (replaces migrations)

| Case on read | Behaviour |
|---|---|
| env-profiles v1 file without the new fields | Loads unchanged; every profile has key state `none`, no creation date (spec §6 format compatibility) |
| v1 file with `api_key` / `create_date`, read by this release | Loads; key state per profile as above |
| v1 file with `api_key` / `create_date`, read by the shipped env-profiles release | Loads with 0 errors: both are unknown keys, preserved on rewrite and ignored (keys never presented by the older CLI) |
| `api_key` of a wrong YAML type, or breaking the key rules | Only that profile is `invalid`; no file error |
| `create_date` missing or unparsable | Ignored |
| Malformed YAML, missing or newer `version`, invalid name or address | Unchanged from env-profiles: refuse, exit 1, file untouched; **the error reports the file and line, plus the profile name and rule when known (a YAML syntax error has neither), never the YAML parser's message** (spec AC-09, sad §8, contracts/cli.md §5) |

Writes: unchanged (temp file, fsync, rename; `0600` / `0700`). Every command also sweeps temp save files older than 10 s (the grace protects a live concurrent save) and tightens an existing folder to `0700` on POSIX. Removing a profile drops its entry, so the key goes in the same write (spec AC-10).

Example (version 1):

```yaml
version: 1
current: dev
profiles:
  - name: dev
    base_url: https://dev.xme.example.test
    api_key: test-key-0000000000000000dev1
    create_date: "2026-12-11T09:30:00Z"
  - name: stage
    base_url: https://stage.xme.example.test/gw
    create_date: "2026-12-11T09:31:12Z"
  - name: legacy
    base_url: https://legacy.xme.example.test
```

## Indexes

<!-- N/A: no database; the file is loaded whole (tens of entries), lookups are in-memory linear scans by case-insensitive name. -->

## Test fixtures

Not in any migration folder; Go test helpers and testscript files, addresses on `example.test`, keys are obvious test strings (`test-key-…`), never real-looking:

- `testdata/config/v1-with-keys.yaml` — stored, blank, invalid (inner space, non-string) keys plus valid and unparsable `create_date` (key-state and format-compatibility tests).
- `testdata/config/v1-hand-edited-key.yaml` — key replaced and key added by hand (spec AC-15).
- The env-profiles fixtures (`v1-valid.yaml`, `v1-unknown-keys.yaml`, …) reused unchanged for "100% load unchanged".
- A fixed clock through `Deps.Now` for `create_date` assertions; the shared key-leak scan helper (QG-1) runs over every output these fixtures produce.
