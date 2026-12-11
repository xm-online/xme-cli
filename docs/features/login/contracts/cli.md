---
status: Draft
owner: "XME CLI lead"
contract_version: "2.0.0"
surface: cli
updated_at: "2026-12-11"
derived_from: [spec.md, sad.md §6, data-model.md, adr/0001, adr/0002, adr/0003]
supersedes_parts_of: ../../env-profiles/contracts/cli.md (1.0.0)
---

# CLI contract — login

> Derived, not hand-written: [data-model.md](../data-model.md) (key and creation-date fields, key states) + [sad.md](../sad.md) §6 Flows 1-6 and the redaction flow (branches) + [spec.md](../spec.md) §4/§5 (outcomes). Drift check: [api-sync-report.md](./api-sync-report.md).
>
> **Delta contract.** Everything in the [env-profiles CLI contract 1.0.0](../../env-profiles/contracts/cli.md) still holds unless this file changes it. Sections below name the env-profiles section they replace or extend.

**Why this surface changes.** A saved profile now carries its own API key, saved once through interactive add, so engineers stop exporting keys per environment; every environment-targeting command gets its key from one resolver in the order key flag > stored key > `XME_API_KEY` (spec §1).

**Stability.** Same rules as env-profiles: JSON shapes, `reason` / warning codes, `source` values, exit codes, flag and variable names are a contract; adding a field or code is non-breaking, renaming or removing is breaking. **2.0.0 is breaking** (accepted in spec §1): `env.api_key_unused` and `profile.credentials_not_discarded` are removed, `--api-key` with a saved profile becomes valid, and the last 4 characters of a key are now printed in data output.

## 1. Command tree — unchanged

Same commands. `profile add` gains the hidden key step under `--interactive` (§3.1). No login, logout, rotate or set-key command (spec §3).

## 2. Global flags and environment variables (replaces env-profiles §2 rows and §2.1 "API key" rules)

| Flag | Env var | Type / constraint | Meaning |
|---|---|---|---|
| `--api-key <key>` | `XME_API_KEY` | non-empty string, used **as given** (no key rules, spec AC-05, AC-06) | Per-run key for any winning profile, saved or ad-hoc. Help text: "API key for this run only; overrides a stored key. Prefer XME_API_KEY for profiles without a stored key: the flag is visible in shell history and process lists" (spec §6.1) |

Empty flag or variable value counts as unset (unchanged).

### 2.1 Key resolution (new; profile precedence of env-profiles §2.1 unchanged)

After the winning profile is chosen, the key is chosen (ADR-0003, sad §6 Flow 1):

| Winner | Rank 1 | Rank 2 | Rank 3 | Nothing found |
|---|---|---|---|---|
| Saved profile | `--api-key` → source `flag` | stored key with state `stored` → source `stored` | `XME_API_KEY`, **only if the state is `none`** → source `env` | source `none` |
| Ad-hoc | `--api-key` → `flag` | — | `XME_API_KEY` → `env` | usage `env.api_key_missing` at resolve time (unchanged) |

- A stored key with state `invalid` is never presented and `XME_API_KEY` does not fill in; `--api-key` still wins (spec AC-14).
- A stored key beats `XME_API_KEY`, with no warning (spec AC-04).
- No key, or an invalid one, is **not** an error at resolve time for a saved profile; only commands that call the environment (step 4 on) fail, with `auth.key_missing` / `auth.key_invalid` (§5). `profile resolve` succeeds (spec AC-07, AC-08).
- `env.api_key_unused` no longer exists: `--api-key` with a saved winner is valid (spec §1).

### 2.2 Target diagnostic — unchanged

The key never appears in the diagnostic line.

## 3. Commands (changes only)

### 3.1 `xme profile add <name> <base-url>` (US-01; sad Flows 2, 3)

**Flags-only:** unchanged behaviour; the entry is written with `create_date` and no key. `--api-key` given → still succeeds, warning `profile.key_not_saved` (spec AC-03). `XME_API_KEY` set → no warning.

**`--interactive`:**

1. Name and address prompts as before (unless given as arguments). With piped input each prompt reads one line; a rejected line fails at once with usage `prompt.answer_rejected` (exit 2), naming the prompt but never the value or the rule text (a misordered pipe can put a key there; review-2026-12-11-2 R1). The same applies to every piped select and yes/no prompt.
2. All checks that do not need the key run first: name, address, case-insensitive duplicate, file readable. Any failure → the env-profiles error for it; the key is never asked (spec AC-01).
3. Key step, always shown:
   - input is a terminal → hidden prompt "API key (from XME Admin UI)", nothing echoed;
   - input is not a terminal → one line is read from input (piped key, spec §3).
   The answer is trimmed (surrounding spaces and line breaks) and must pass the key rules (§6). A blank or failing answer is rejected with "an API key is one unbroken line of printable characters" and asked again (spec AC-02); with piped input the rejection is not printed and the next line is read, so stderr stays empty on success, also with `-o json` (review-2026-12-11-3 S3).
4. Abort (Ctrl+C / Esc) or end of piped input → nothing saved, exit 1 as for any aborted prompt (unchanged env-profiles behaviour, untyped error). When piped key lines were rejected before the input ended, the error message adds the last rule broken, never the value.
5. Write the entry with name, address, key and `create_date` (RFC 3339 UTC), atomically.
6. `--api-key` given as well → ignored, warning `profile.key_not_saved`.

| Outcome | Exit | `reason` / warning | AC |
|---|---|---|---|
| Added with a key (interactive) | 0 | `profile.key_not_saved` if `--api-key` was given; existing warnings unchanged | AC-01, AC-15 |
| Added without a key (flags-only) | 0 | `profile.key_not_saved` if `--api-key` was given | AC-03, AC-15 |
| Key rejected | — | not an outcome: asked again | AC-02 |
| Piped name / address answer rejected | 2 | `prompt.answer_rejected` (usage) | AC-01, AC-09 |
| Aborted / end of input at key step | 1 | none (untyped) | AC-01 |
| Other outcomes | as env-profiles §3.1 | | |

Table: `Added profile "dev" (https://dev.xme.example.test) with a stored key, now current`. The key and its tail are not printed here.

JSON: env-profiles shape, `Profile` gains `key` (§4):

```json
{
  "profile": { "name": "dev", "base_url": "https://dev.xme.example.test", "current": true,
               "key": { "state": "stored", "tail": "dev1" } },
  "warnings": []
}
```

### 3.2 `xme profile list` and 3.3 `xme profile show <name>` (US-04; sad Flows 4, 6)

Each `Profile` gains `key` (§4). `--api-key` given → warning `profile.key_unused` (exit unchanged). `create_date` is not shown.

Table, list:

```
CURRENT  NAME    BASE URL                        KEY
*        dev     https://dev.xme.example.test    stored …dev1
         stage   https://stage.xme.example.test  none
         legacy  https://legacy.xme.example.test invalid
```

Table, show: adds `KEY  stored …dev1` (or `none`, `invalid`). A stored key of 8 characters or fewer shows `stored` with no tail.

### 3.4 `xme profile use <name>` — `--api-key` given → warning `profile.key_unused`; otherwise unchanged.

### 3.5 `xme profile remove <name> [--yes] [--dry-run]` (US-05; sad Flow 5)

- The entry is removed in one atomic write, its key with it; no `CredentialStore` (ADR-0001).
- `--dry-run`: `credentials_stored` = `true` when the entry's key state is `stored` or `invalid` (a key would be removed), else `false`. Table: `Would remove profile "old" (https://old.xme.example.test) and its stored key`.
- Outcome row "Removed, credential discard failed / `profile.credentials_not_discarded`" is **removed**.
- `--api-key` given → warning `profile.key_unused`.

### 3.6 `xme profile resolve` (US-04; sad Flows 1, 4)

Same resolver as every command; `--api-key` is used (source `flag`), never warned. `Environment` gains `key` (§4). Outcome row `env.api_key_unused` is **removed**. A saved profile with key state `none` or `invalid` resolves successfully with source `none` (unless the flag is given).

Table:

```
PROFILE  dev
ADDRESS  https://dev.xme.example.test
SOURCE   --profile
KEY      stored …dev1
```

`KEY` row: `<source> …<tail>` (`flag`, `stored`, `XME_API_KEY`), `none`, or `none (stored key invalid)`.

JSON:

```json
{
  "environment": { "kind": "saved", "name": "dev", "address": "https://dev.xme.example.test", "source": "profile_flag",
                   "key": { "source": "stored", "state": "stored", "tail": "dev1" } },
  "warnings": []
}
```

## 4. Output schemas (extends env-profiles §4)

| Schema | Field | Type | Origin |
|---|---|---|---|
| `Profile` | `key` | `ProfileKey` | `profile.api_key` (data-model) |
| `ProfileKey` | `state` | enum `stored` \| `invalid` \| `none` | key state derived on load (data-model, sad Flow 6) |
| | `tail` | string (4 chars) \| null | last 4 characters of the stored key when `state` = `stored` and the key is longer than 8 characters; else `null` |
| `Environment` | `key` | `EnvironmentKey` | `environment.key_source`, `environment.key_state`, `environment.api_key` |
| `EnvironmentKey` | `source` | enum `flag` \| `stored` \| `env` \| `none` | `environment.key_source` |
| | `state` | enum `stored` \| `invalid` \| `none` | `environment.key_state`; `none` for ad-hoc |
| | `tail` | string (4 chars) \| null | last 4 characters of the **chosen** key when longer than 8 characters, any source; `null` when no key or ≤ 8 characters |

`create_date` is in no schema (spec AC-15). No other key characters appear anywhere (spec AC-08, AC-09).

## 5. Errors and exit codes (changes to env-profiles §5)

Added:

| `reason` | `code` | Exit | When | Spec |
|---|---|---|---|---|
| `auth.key_missing` | `auth` | 3 | a command that calls the environment (step 4 on) has no key: no flag, no stored key, no `XME_API_KEY`. Message names the profile and lists: re-add the profile with `--interactive`, `--api-key`, `XME_API_KEY` | AC-07 |
| `auth.key_invalid` | `auth` | 3 | same, and the profile's stored key is invalid. Message names the profile, says the stored key is invalid, lists: re-add the profile with `--interactive`, or `--api-key` | AC-14 |
| `prompt.answer_rejected` | `usage` | 2 | a piped (non-terminal) text, select or yes/no answer fails its check. Message names the prompt and never quotes the value or the rule (review-2026-12-11-2 R1) | AC-01, AC-09 |

Removed: `env.api_key_unused`, `profile.credentials_not_discarded`.

Changed: `profile.file_malformed` and the other `profile.file_*` messages report the file and line, plus the profile name and rule when known, never the YAML parser's message (spec AC-09). A YAML syntax error has no reliable profile, so it reports file and line only (review-2026-12-11-2 R4).

**Redaction:** every error and warning message is passed through the redactor before printing; the full value of every key known in the run (flag, `XME_API_KEY`, every stored key in the loaded file) is replaced with `[redacted]` (spec AC-09). Each key is also removed in its Go-quoted (`%q`) and JSON-escaped forms, so a key holding `"` or `\` cannot slip through a quoted message (review-2026-12-11-3 S2). A stored `api_key: null` (state `none`) is not a key; a non-string stored value (number, boolean) is redacted only when it has 6 or more characters, so `api_key: 1` does not mask unrelated text (review-2026-12-11-3 S5).

**Warning codes added:** `profile.key_not_saved` ("API keys are saved only by `profile add --interactive`; --api-key was not saved", spec AC-03), `profile.key_unused` ("--api-key is not used by this command", spec §8 decision 2026-12-11).

## 6. Value rules (extends env-profiles §6)

- **Stored API key:** after trimming surrounding whitespace and line breaks, 1 or more characters, each printable ASCII `0x21`–`0x7E` (no spaces, no control or non-ASCII characters) (spec AC-02, §8 decision 2026-12-11). On load: absent, `null` or blank → state `none`; any other non-string value or failing the rule → `invalid` (that profile only); else `stored`.
- **Per-run key** (`--api-key`, `XME_API_KEY`): non-empty, used as given, no rule applied.
- **Tail:** last 4 characters (bytes, since stored keys are ASCII; a per-run key's tail is its last 4 runes), only when the key is longer than 8 characters, any source.
- **`create_date`:** RFC 3339 UTC timestamp, written by every add from the injected clock; never back-filled; missing or unparsable ignored.
- **The key** is never written to a log, never printed beyond the tail, and never part of the target diagnostic or `--dry-run` text.
- **File protection:** every command, before it runs, tightens an existing `~/.xme-cli/` folder to `0700` on POSIX and removes temporary save files (`.config-*.tmp`) older than 10 s; the grace period protects a live concurrent save. The folder is never created by this step. The profile file is set to `0600` by every save; reads do not change its mode.

## 7. Examples (placeholder data)

```console
$ xme profile add prod https://prod.xme.example.test --interactive
API key (from XME Admin UI): ········
Added profile "prod" (https://prod.xme.example.test) with a stored key

$ printf '%s\n' "$PROVISIONED_KEY" | xme profile add ci https://ci.xme.example.test --interactive -o json
{ "profile": { "name": "ci", "base_url": "https://ci.xme.example.test", "current": false, "key": { "state": "stored", "tail": "9f3a" } }, "warnings": [] }

$ xme profile add qa https://qa.xme.example.test --api-key <api-key>
Added profile "qa" (https://qa.xme.example.test)
Warning: API keys are saved only by "profile add --interactive"; --api-key was not saved

$ XME_API_KEY=<api-key> xme profile resolve --profile prod -o json
{ "environment": { "kind": "saved", "name": "prod", "address": "https://prod.xme.example.test", "source": "profile_flag", "key": { "source": "stored", "state": "stored", "tail": "a1b2" } }, "warnings": [] }

$ xme <step-4 command> --profile legacy   # illustrative: stored key invalid; exit 3, stderr:
Error: the stored API key of profile "legacy" is invalid; re-add the profile with "xme profile add --interactive", or pass --api-key
```
