---
updated_at: "2026-12-11"
contract: cli.md
contract_version: "2.0.0"
---

# API sync report — login

Contract form: `cli` (from `sad.md` `target_surfaces: [cli]`) → [cli.md](./cli.md), a delta over env-profiles `cli.md` 1.0.0. No async flow → no `events.md`. Size S, route standard. `data-model.md` present.

## A. Field origins

| schema_path | origin | confidence |
|---|---|---|
| global.--api-key / XME_API_KEY (any winner, as given) | ADR-0003, spec AC-05, AC-06, §1 decision 4 | high |
| add (interactive).key step | sad Flow 2, ADR-0002, spec AC-01, AC-02, §3 (piped input) | high |
| add.warning `profile.key_not_saved` | spec AC-03, AC-01; sad §8 | high |
| list/show/use/remove.warning `profile.key_unused` | spec §8 decision 2026-12-11 (this stage) | high |
| Profile.key.state | data-model `profile.api_key` → key state; sad Flow 6 | high |
| Profile.key.tail | data-model `profile.api_key`; spec AC-08 (> 8 chars) | high |
| Environment.key.source | data-model `environment.key_source` | high |
| Environment.key.state | data-model `environment.key_state` | high |
| Environment.key.tail | data-model `environment.api_key`; spec AC-08 (chosen key, any source) | high |
| remove.credentials_stored (from the entry) | ADR-0001; spec AC-10 | high |
| error `auth.key_missing` | sad Flow 1 branch "no key at all"; spec AC-07; `clierr.Auth` kind `auth` exit 3 | high |
| error `auth.key_invalid` | sad Flow 1 branch "stored key invalid"; spec AC-14 | high |
| redaction `[redacted]` marker | sad §8 secrets row, cross-cutting flow; spec AC-09 | medium (marker text is a new convention) |
| stored-key rule printable ASCII 0x21–0x7E | spec §8 decision 2026-12-11 (this stage) | high |
| `create_date` (in no output) | data-model `profile.create_date`; spec AC-15 | high |
| error `prompt.answer_rejected` (usage, exit 2) | sad Flow 2 branch "piped answer rejected"; spec AC-01, AC-09; review-2026-12-11-2 R1 | high |
| aborted key step → exit 1 untyped | existing code: `prompt.ErrAborted` is not mapped by any command (internal/prompt/prompt.go:7) | medium (unchanged behaviour, not a new decision) |

## B. Drift checklist

1. **Command ↔ data-model** (core) ✓: add writes `profile.api_key` (interactive) and `profile.create_date` (all adds); list/show read the key state; remove drops the entry; resolve produces `environment.key_*`. Every field in §4 of the contract has a data-model origin; `create_date` deliberately has no output field.
2. **Error code ↔ repo** (core) ✓ with change: `auth` kind and exit 3 exist (`internal/cli/clierr/clierr.go`, `Auth`); `auth.key_missing` / `auth.key_invalid` reasons are new; `env.api_key_unused` (`internal/config/errors.go`) and `profile.credentials_not_discarded` must be deleted. CLAUDE.md reason list to be updated (sad §2). Carry into tasks.
3. **Validation ↔ constraint** (core) ✓: key rule (trim, printable ASCII, one line) matches data-model and sad §8; per-run keys as given matches spec AC-05/AC-06; tail rule (> 8 chars, any source) matches spec AC-08.
4. **Contract ↔ sequence** (core) ✓: every `alt` branch in sad Flows 1, 2, 3, 4, 5, 6 and the redaction flow has an outcome row or a rule (Flow 1: ad-hoc no key → `env.api_key_missing`; no key → `auth.key_missing`; invalid → `auth.key_invalid`; Flow 2: piped name/address answer rejected → `prompt.answer_rejected`; checks fail → env-profiles errors, abort/end of input → exit 1, key rejected → re-ask (piped: not printed); Flow 3: key-flag warning; Flow 5: dry run / confirmed / not found; Flow 6: none / invalid / stored states; redaction: file errors without parser text).

## C. Back-feed (coverage)

| Spec AC | Contract |
|---|---|
| AC-01, AC-02 | §3.1 interactive steps 2-4 |
| AC-03 | §3.1 flags-only, warning `profile.key_not_saved` |
| AC-04, AC-05, AC-06 | §2.1 key resolution table |
| AC-07 | §2.1, §5 `auth.key_missing` |
| AC-08 | §3.2, §3.3, §3.6, §4 |
| AC-09 | §5 redaction + file-error messages |
| AC-10 | §3.5 |
| AC-11, AC-12 | removed in spec |
| AC-13 | §2.1 (single resolver; no command group reads keys) |
| AC-14 | §2.1, §5 `auth.key_invalid` |
| AC-15 | §3.1 step 5, §6 `create_date`, §4 note |

Every command maps to a §4 user story (US-01 add, US-02/US-03 key resolution through resolve and later commands, US-04 list/show/resolve, US-05 remove). **Sequence gaps:** none. `profile.key_unused` on use has no sad flow (use is unchanged), acceptable: a warning on an existing path, no new branch.

## D. Resolved here

- Spec §8 "allowed key characters": printable ASCII `0x21`–`0x7E`, tail in characters (user, 2026-12-11).
- Spec §8 "`--api-key` on list/show/use/remove": warning `profile.key_unused`, exit unchanged (user, 2026-12-11; differs from the spec default "ignored silently").

## E. Lint

No OpenAPI document (CLI surface), so spectral does not apply. The JSON examples in `cli.md` were checked by eye against §4; testscript fixtures in `tasks` will pin them.
