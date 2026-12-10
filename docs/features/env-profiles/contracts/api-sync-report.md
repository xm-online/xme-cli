---
updated_at: "2026-12-10"
contract: cli.md
contract_version: "1.0.0"
---

# API sync report — env-profiles

Contract form: `cli` (from `sad.md` `target_surfaces: [cli]`) → [cli.md](./cli.md). No async flow → no `events.md`. Size S, route standard.

## A. Field origins

| schema_path | origin | confidence |
|---|---|---|
| global.--profile / XME_PROFILE | ADR-0003 + data-model `profile.name` | high |
| global.--base-url / XME_BASE_URL | ADR-0003 + data-model `profile.base_url` rules | high |
| global.--api-key / XME_API_KEY | ADR-0003 + data-model `environment.api_key` | high |
| add.<name> | data-model `profile.name` (`[A-Za-z0-9_-]{1,64}`) | high |
| add.<base-url> | data-model `profile.base_url` | high |
| remove.--yes / --dry-run | CLAUDE.md destructive-command rule, spec AC-08 | high |
| Profile.name | data-model `profile.name` | high |
| Profile.base_url | data-model `profile.base_url` (normalized) | high |
| Profile.current | data-model `profile_file.current` | high |
| RemovedProfile.was_current | data-model `profile_file.current` (before write), spec AC-09 | medium |
| remove.dry_run | spec AC-08 | medium |
| remove.credentials_stored | ADR-0002 `CredentialStore.Has`, spec AC-08 | medium |
| use.overridden_by | data-model `environment.source` enum, spec AC-06 | medium |
| Environment.kind | data-model `identity.kind` | high |
| Environment.name | data-model `identity.name` (empty → `null` for ad-hoc) | high |
| Environment.address | data-model `identity.address` | high |
| Environment.source | data-model `environment.source` | high |
| *.warnings[] | user decision 2026-12-10 (warnings in JSON data, AC-17 keeps stderr clean) | medium |
| error.reason | user decision 2026-12-10 (kind + reason); codes derived from §6 alt-branches | medium |
| "empty flag/env = unset" | derived convention, not in spec | low |

## B. Drift checklist

1. **Command ↔ data-model** (core) ✓: add/use/remove write `profile_file`; list/show read `profile`; resolve produces `environment` + `identity`. Every command maps to a §4 story (US-01..US-06; US-07/US-08 are cross-cutting: §2.2 diagnostic, single resolver).
2. **Error code ↔ repo** (core) ✓ with change: `code` values (`usage`, `not_found`, `conflict`, `error`) exist in `internal/cli/clierr/clierr.go`. `reason` and `warnings` are new: `clierr.Error` needs a `Reason` field and `output.Error` must render it. Carry into tasks.
3. **Validation ↔ constraint** (core) ✓: name pattern, address rules, normalization, case-insensitive uniqueness, version handling match data-model.md exactly; no conflict between spec and model.
4. **Contract ↔ sequence** (supporting) ✓ with gaps: every `alt` branch in flows 1-7 has an outcome row (flow 1 file / usage / not-found, flow 2 dry-run / confirmed / discard-failed, flow 3 missing / invalid / duplicate, flow 4 file / not-found, flow 5 not-found / override, flow 6 invalid / no key, flow 7 resolve fail). Gaps below.

### Back-feed (coverage)

| AC | Covered by |
|---|---|
| AC-01, AC-01b, AC-02, AC-02b, AC-02c, AC-03 | §3.1, §6 |
| AC-04, AC-04b | §3.2, §3.3 |
| AC-05, AC-05b | §5 `profile.file_*`, warning `profile.file_upgraded` |
| AC-06, AC-07 | §3.4 |
| AC-08, AC-09, AC-10 | §3.5 |
| AC-11, AC-11b, AC-12, AC-13, AC-14 | §2.1, §3.6 |
| AC-15, AC-16 | §3.6, §4 `Environment` |
| AC-17 | §2.2 |
| AC-18 | §2.1 (single resolver); architectural, verified in review |

All 24 ACs covered; every command traces to a story.

### Findings and resolutions

| # | Finding | Resolution |
|---|---|---|
| F1 | Repo `code` is a coarse kind; one kind covers several env-profiles failures | Fix the contract: keep `code`, add optional `reason` (user, 2026-12-10) |
| F2 | AC-17 forbids extra diagnostics in JSON mode, yet several ACs require warnings | Fix the contract: `warnings` array in profile-command JSON results (user, 2026-12-10) |
| F3 | Spec silent on an API key given while a saved profile wins | Decided: ignore `XME_API_KEY`, reject `--api-key` (`env.api_key_unused`); spec AC missing → OQ-1 |
| F4 | File write failure has no branch in any §6 flow | Contract adds `profile.file_write_failed` (from sad §8 atomic write) → OQ-2 |
| F5 | Flows 3-7 use generic participants (`<client>`, `<service>`) while flows 1-2 name components | Accept: matched on branches; cosmetic |
| F6 | Spec §8 OQ "rename / change-address commands" still open | Accept: contract follows default (no command); revisit before tasks |

### Open questions (upstream)

| ID | Question | Owner | Due |
|---|---|---|---|
| OQ-1 | Add an AC to spec §5 (US-05/US-06): `XME_API_KEY` is ignored when a saved profile wins; explicit `--api-key` then is a usage error | specify (CLI lead) | before the contract is finalized |
| OQ-2 | Add a "write failed" `alt` branch to sad §6 flows 2, 3, 5 (file untouched, exit 1) | sequences (CLI lead) | before the contract is finalized |

### Notes for tasks

- `clierr.Error` gains `Reason`; `output.Error` renders `reason` when set; extend `version.txtar`-style testscript for `reason`.
- CLAUDE.md "Local state" + "Errors" sections update in the same change (ADR-0003; new `reason`, `XME_BASE_URL`, `XME_API_KEY`).
- Lint: no spectral (not OpenAPI); contract examples should become testscript cases in `internal/cli/testdata/script/profile_*.txtar`.
