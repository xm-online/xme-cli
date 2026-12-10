---
status: Draft
owner: "XME CLI lead"
contract_version: "1.0.0"
surface: cli
updated_at: "2026-12-10"
derived_from: [spec.md, sad.md §6, data-model.md, adr/0001, adr/0002, adr/0003]
---

# CLI contract — env-profiles

> Derived, not hand-written: [data-model.md](../data-model.md) (field types, constraints) + [sad.md](../sad.md) §6 flows 1-7 (error branches) + [spec.md](../spec.md) §4/§5 (commands, outcomes). Drift check: [api-sync-report.md](./api-sync-report.md).

**Why this surface exists.** Every xme command needs one predictable way to know which XME environment it targets. Engineers keep saved profiles (name + gateway address) in `~/.xme-cli/config.yaml` with a current one; AI agents and CI target an environment ad hoc with an address and API key from flags or environment variables, leaving nothing on disk (spec §1).

**Stability.** The JSON output shapes, `reason` codes, `source` values, exit codes, flag names and environment variable names below are a contract for agents and CI. Adding a field or a `reason`/warning code is non-breaking; renaming or removing one is breaking. Table output and message text are for humans and may change.

## 1. Command tree

```
xme [global flags]
└── profile
    ├── add <name> <base-url>          US-01
    ├── list                           US-02
    ├── show <name>                    US-02
    ├── use <name>                     US-03
    ├── remove <name> [--yes] [--dry-run]   US-04
    └── resolve                        US-06 (resolves like any environment-targeting command)
```

No rename or change-address command (spec §3 non-goal; spec §8 question closed in review 2026-12-10: remove and re-add, or edit the file by hand).

`add` takes the address as a positional argument, not a flag: the persistent `--base-url` flag means "ad-hoc target" on every command and must not be overloaded.

## 2. Global flags and environment variables

| Flag | Env var | Type / constraint | Meaning |
|---|---|---|---|
| `--profile <name>` | `XME_PROFILE` | `[A-Za-z0-9_-]{1,64}`, matched case-insensitively | Saved profile to target |
| `--base-url <url>` | `XME_BASE_URL` | absolute `http`/`https`, no userinfo/query/fragment | Ad-hoc target address |
| `--api-key <key>` | `XME_API_KEY` | non-empty secret string | API key for an ad-hoc target. Help text: "prefer XME_API_KEY; the flag is visible in shell history and process lists" |
| `--output`, `-o` | | `table` \| `json` | Existing |
| `--interactive` | | bool | Existing: prompt for missing input |

An empty flag value or an empty environment variable counts as unset.

### 2.1 Resolution precedence (environment-targeting commands)

First set source wins; lower sources are not read or validated (AC-13):

| Rank | Source | `source` value | Result |
|---|---|---|---|
| 1 | `--profile` | `profile_flag` | saved profile |
| 2 | `--base-url` | `address_flag` | ad-hoc |
| 3 | `XME_BASE_URL` | `address_env` | ad-hoc |
| 4 | `XME_PROFILE` | `profile_env` | saved profile |
| 5 | `current` in `~/.xme-cli/config.yaml` | `current_profile` | saved profile |

Rules:

- **Ad-hoc** (rank 2-3): address validated and normalized per §6; API key required from `--api-key`, else `XME_API_KEY`. The profile file is never opened or created (AC-11).
- **Saved** (rank 1, 4, 5): the file is opened only now. A name that does not exist fails as not found naming the source; no fallback to a lower source (AC-14).
- **API key with a saved winner:** `XME_API_KEY` is ignored silently; an explicit `--api-key` is a usage error `env.api_key_unused` (decision 2026-12-10, see sync report OQ-1).
- **Identity** (AC-16): saved → `kind: saved`, `name` as stored, `address` = normalized `base_url`; ad-hoc → `kind: ad_hoc`, `name: null`. The API key is never part of any output.

### 2.2 Target diagnostic (AC-17)

Every environment-targeting command (in step 2: `profile resolve` only renders it as data; later groups such as tenants print it) in **table** mode writes one line to stderr before its data:

```
Target: dev (https://dev.xme.example.test) via --profile
Target: ad-hoc (https://stage.xme.example.test/gw) via XME_BASE_URL
```

plus, for an `http` address:

```
Warning: http://dev.xme.example.test is not encrypted; credentials sent to it travel in plain text
```

In **json** mode no diagnostic is written and the command's data output is unchanged. Profile commands carry warnings in their own `warnings` array (§4); later command groups emit none in json mode.

## 3. Commands

Common to all: data on stdout; diagnostics, warnings (table mode) and errors on stderr. Extra or missing positional arguments → usage (exit 2). Name arguments are matched case-insensitively; output shows the name as stored.

### 3.1 `xme profile add <name> <base-url>` (US-01, flow 3)

| Input | Missing, flags-only | Missing, `--interactive` |
|---|---|---|
| `<name>` | usage `profile.input_missing`, lists every missing value | text prompt, same validation |
| `<base-url>` | same | text prompt, same validation |

Behaviour: validate name (§6) and address (§6), normalize the address, load the file (absent = no profiles), reject a case-insensitive duplicate, write atomically. Becomes current if no current profile existed (AC-01). An older-format file is saved in the current format with an upgrade notice (AC-05b).

| Outcome | Exit | `reason` / warning | AC |
|---|---|---|---|
| Added | 0 | warning `profile.insecure_address` if http; `profile.file_upgraded` if upgraded | AC-01, AC-02b, AC-05b |
| Name or address missing | 2 | `profile.input_missing` | AC-01b |
| Name invalid | 2 | `profile.invalid_name` | AC-02 |
| Address invalid | 2 | `profile.invalid_address` | AC-02 |
| Name exists (any case) | 5 | `profile.name_taken` | AC-03 |
| File unreadable / malformed / newer | 1 | `profile.file_*` (§5) | AC-05 |
| File write failed | 1 | `profile.file_write_failed` | sad §8 |

Table output (stdout):

```
Added profile "dev" (https://dev.xme.example.test), now current
```

JSON output:

```json
{
  "profile": { "name": "dev", "base_url": "https://dev.xme.example.test", "current": true },
  "warnings": []
}
```

### 3.2 `xme profile list` (US-02, flow 4)

Reads only. Absent folder or file → empty list, exit 0 (AC-05).

| Outcome | Exit | `reason` | AC |
|---|---|---|---|
| Listed (possibly empty) | 0 | | AC-04 |
| File unreadable / malformed / newer | 1 | `profile.file_*` | AC-05 |

Table:

```
CURRENT  NAME   BASE URL
*        dev    https://dev.xme.example.test
         prod   https://prod.xme.example.test
```

JSON (insertion order):

```json
{
  "profiles": [
    { "name": "dev", "base_url": "https://dev.xme.example.test", "current": true },
    { "name": "prod", "base_url": "https://prod.xme.example.test", "current": false }
  ],
  "warnings": []
}
```

A dangling `current` (hand-edited) marks no row; it is not repaired on read.

### 3.3 `xme profile show <name>` (US-02, flow 4)

`<name>` missing: usage `profile.input_missing`; under `--interactive`, select prompt over existing names.

| Outcome | Exit | `reason` | AC |
|---|---|---|---|
| Shown | 0 | | AC-04b |
| Not found | 4 | `profile.not_found` (names the profile) | AC-04b |
| File problem | 1 | `profile.file_*` | AC-05 |

Table:

```
NAME      dev
BASE URL  https://dev.xme.example.test
CURRENT   yes
```

JSON: `{ "profile": Profile, "warnings": [] }` (§4).

### 3.4 `xme profile use <name>` (US-03, flow 5)

`<name>` missing: as `show`. Writes the `current` pointer atomically; stores the name as stored in the file.

| Outcome | Exit | `reason` / warning | AC |
|---|---|---|---|
| Switched | 0 | warning `profile.current_overridden` naming the active higher source; `profile.file_upgraded` if upgraded | AC-06, AC-05b |
| Not found | 4 | `profile.not_found`; message lists existing names; current unchanged | AC-07 |
| File problem | 1 | `profile.file_*` / `profile.file_write_failed` | AC-05 |

"Higher source active" = any of `--profile`, `--base-url`, `XME_BASE_URL`, `XME_PROFILE` set (empty = unset).

Table: `Current profile is now "stage"` + on stderr `Warning: XME_PROFILE=dev overrides the current profile for commands in this shell`.

JSON:

```json
{
  "profile": { "name": "stage", "base_url": "https://stage.xme.example.test", "current": true },
  "overridden_by": "profile_env",
  "warnings": [
    { "code": "profile.current_overridden", "message": "XME_PROFILE=dev overrides the current profile for commands in this shell" }
  ]
}
```

`overridden_by`: highest active `source` value, or `null`.

### 3.5 `xme profile remove <name> [--yes] [--dry-run]` (US-04, flow 2)

| Mode | Behaviour |
|---|---|
| `--dry-run` | Reports the profile and whether stored credentials exist (`CredentialStore.Has`); changes nothing. Wins over `--yes`. |
| `--interactive` | Confirmation prompt naming the profile and address; "no" → exit 0, nothing changed. |
| `--yes` | Removes without prompting. |
| none of the above | usage `profile.confirmation_required`, explains `--yes` |

Confirmed removal: write the file without the profile; clear `current` if it pointed at it (AC-09); then `CredentialStore.Discard(identity)` (AC-10, ADR-0002; no-op until step 3).

| Outcome | Exit | `reason` / warning | AC |
|---|---|---|---|
| Removed | 0 | warning `profile.current_cleared` if it was current; `profile.file_upgraded` if upgraded | AC-08, AC-09, AC-05b |
| Dry run | 0 | | AC-08 |
| No confirmation, flags-only | 2 | `profile.confirmation_required` | AC-08 |
| Not found | 4 | `profile.not_found` | flow 2 |
| Removed, credential discard failed | 1 | `profile.credentials_not_discarded`; message says the profile was removed and what was left | AC-10 |
| File problem | 1 | `profile.file_*` / `profile.file_write_failed` | AC-05 |

Table: `Removed profile "old" (https://old.xme.example.test)`; when it was current, stderr `Warning: no current profile; name one with --profile or run "xme profile use <name>"`. Dry run: `Would remove profile "old" (https://old.xme.example.test) and its stored credentials` (credentials clause only when present).

JSON:

```json
{
  "removed": { "name": "old", "base_url": "https://old.xme.example.test", "was_current": true },
  "dry_run": false,
  "credentials_stored": null,
  "warnings": [
    { "code": "profile.current_cleared", "message": "no current profile; name one with --profile or run \"xme profile use <name>\"" }
  ]
}
```

`credentials_stored`: boolean on `--dry-run`, `null` otherwise.

### 3.6 `xme profile resolve` (US-06, flows 1 and 7)

Runs the same resolver as every environment-targeting command (§2.1). No network call, never prints the API key. Fails exactly as any other command would (AC-15).

| Outcome | Exit | `reason` / warning | AC |
|---|---|---|---|
| Resolved | 0 | warning `profile.insecure_address` if http | AC-15, AC-16 |
| Nothing selected | 2 | `env.not_selected`; lists the ways to choose | AC-12 |
| Ad-hoc, no API key | 2 | `env.api_key_missing`; names the address source, lists `XME_API_KEY` / `--api-key` | AC-11b |
| Ad-hoc, address invalid | 2 | `env.invalid_address`; names the source and the required form | AC-11b |
| `--api-key` with a saved winner | 2 | `env.api_key_unused` | OQ-1 decision |
| Saved profile missing | 4 | `profile.not_found`; names the profile and its source | AC-14 |
| File problem (saved winner only) | 1 | `profile.file_*` | AC-05 |

Table (stdout; no separate Target line, the data is the diagnostic):

```
PROFILE  dev
ADDRESS  https://dev.xme.example.test
SOURCE   --profile
```

JSON:

```json
{
  "environment": { "kind": "ad_hoc", "name": null, "address": "https://stage.xme.example.test/gw", "source": "address_env" },
  "warnings": []
}
```

## 4. Output schemas

| Schema | Field | Type | Origin |
|---|---|---|---|
| `Profile` | `name` | string, `[A-Za-z0-9_-]{1,64}` | `profile.name` |
| | `base_url` | string, normalized URL | `profile.base_url` |
| | `current` | boolean | `profile_file.current` (case-insensitive match) |
| `RemovedProfile` | `name`, `base_url` | as `Profile` | `profile.*` |
| | `was_current` | boolean | `profile_file.current` before removal |
| `Environment` | `kind` | enum `saved` \| `ad_hoc` | `identity.kind` |
| | `name` | string \| null | `identity.name` |
| | `address` | string | `identity.address` |
| | `source` | enum `profile_flag` \| `address_flag` \| `address_env` \| `profile_env` \| `current_profile` | `environment.source` |
| `Warning` | `code` | string, `module.warning_name` | §5 |
| | `message` | string | human text, not a contract |

Every profile-command JSON result has a top-level `warnings` array (empty when none). Table mode prints each warning to stderr as `Warning: <message>`.

## 5. Errors and exit codes

Rendered by `cli.Execute` on stderr. JSON shape extends the existing envelope with an optional `reason`:

```json
{ "error": { "code": "not_found", "reason": "profile.not_found", "message": "profile \"qa\" (from --profile) not found" } }
```

`code` stays the `clierr` kind (unchanged contract); `reason` is new, optional, and absent for generic errors (e.g. unknown flag). Table: `Error: <message>`.

| `reason` | `code` | Exit | When | Spec |
|---|---|---|---|---|
| `profile.input_missing` | `usage` | 2 | name / address missing without `--interactive` | AC-01b |
| `profile.invalid_name` | `usage` | 2 | name fails §6 | AC-02 |
| `profile.invalid_address` | `usage` | 2 | address fails §6 (add) | AC-02 |
| `profile.confirmation_required` | `usage` | 2 | remove without `--yes` / `--dry-run` / `--interactive` | AC-08 |
| `env.not_selected` | `usage` | 2 | no source set | AC-12 |
| `env.api_key_missing` | `usage` | 2 | ad-hoc without API key | AC-11b |
| `env.invalid_address` | `usage` | 2 | `--base-url` / `XME_BASE_URL` fails §6 | AC-11b |
| `env.api_key_unused` | `usage` | 2 | `--api-key` while a saved profile wins | OQ-1 |
| `profile.not_found` | `not_found` | 4 | named profile missing (arg, `--profile`, `XME_PROFILE`, dangling current) | AC-04b, AC-07, AC-14 |
| `profile.name_taken` | `conflict` | 5 | case-insensitive duplicate | AC-03 |
| `profile.file_unreadable` | `error` | 1 | permission / IO error reading the file; home folder unknown, so `~/.xme-cli` cannot be located (message says to set HOME / USERPROFILE or use `--base-url`) | AC-05 |
| `profile.file_malformed` | `error` | 1 | bad YAML, missing `version`, case-colliding names, invalid saved name, saved `base_url` that fails §6 (message names the profile and the rule, never the raw value) | AC-05, data-model |
| `profile.file_version_unsupported` | `error` | 1 | `version` > 1 | AC-05 |
| `profile.file_write_failed` | `error` | 1 | temp write / fsync / rename failed, or home folder unknown; target file untouched | sad §8 (OQ-2) |
| `profile.credentials_not_discarded` | `error` | 1 | profile removed, discard failed | AC-10 |

File errors always name the file path (or, when the home folder is unknown, say so instead of falling back to the working directory); the file is never modified (AC-05).

**Warning codes:** `profile.insecure_address` (AC-02b, AC-17), `profile.file_upgraded` (AC-05b), `profile.current_cleared` (AC-09), `profile.current_overridden` (AC-06).

## 6. Value rules (from data-model.md)

- **Name:** `^[A-Za-z0-9_-]{1,64}$`; stored as typed; unique and matched case-insensitively.
- **Address:** absolute URL, scheme `http` or `https`, non-empty host, optional port and path; rejected if it has userinfo, a query or a fragment. Normalized: lowercase scheme and host, default port (`:80` http, `:443` https) removed, trailing slash removed. Equal after normalization = same address; a different path = different address (AC-02c).
- **API key:** never written, logged or printed, including in error messages and `--dry-run` output.

## 7. Examples (placeholder data)

```console
$ xme profile add dev https://dev.xme.example.test
Added profile "dev" (https://dev.xme.example.test), now current

$ xme profile add Dev https://other.xme.example.test -o json   # exit 5, stderr:
{ "error": { "code": "conflict", "reason": "profile.name_taken", "message": "profile \"dev\" already exists; names are unique regardless of letter case" } }

$ XME_BASE_URL=https://stage.xme.example.test/gw XME_API_KEY=<api-key> xme profile resolve -o json
{ "environment": { "kind": "ad_hoc", "name": null, "address": "https://stage.xme.example.test/gw", "source": "address_env" }, "warnings": [] }

$ XME_BASE_URL=https://stage.xme.example.test xme profile resolve   # exit 2, stderr:
Error: XME_BASE_URL is set but no API key was given; set XME_API_KEY (recommended) or pass --api-key

$ xme profile remove old   # exit 2, stderr:
Error: removing profile "old" needs confirmation; pass --yes, or --dry-run to preview
```
