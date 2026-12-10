# Epic — env-profiles

> **Spec:** [spec.md](../spec.md) · **Design:** [sad.md](../sad.md) · **Data model:** [data-model.md](../data-model.md) · **CLI contract:** [cli.md](../contracts/cli.md) · **ADRs:** [adr/](../adr/)

## Goal

Any role points any xme command at the intended XME environment in a predictable, documented way: saved profiles in `~/.xme-cli/config.yaml` with a current one, or an ad-hoc address + API key from flags or env vars. Later steps (login, tenants) consume one resolver without changing the profile format or selection rules (spec §2).

## Scope

- **In:** `internal/config` (rules, file, store, resolver, identity contract), `internal/cli` (global flags, `ResolveTarget`, `profile` group with add/list/show/use/remove/resolve), `internal/output`, `internal/prompt`, `clierr` `reason`, CI matrix, CLAUDE.md.
- **Out:** production guard, per-service address overrides, storing credentials or API keys, API keys with saved profiles, rename / change-address commands (spec §3).

## Task map

```mermaid
flowchart LR
    T1["T1 domain"]
    T2["T2 domain"]
    T3["T3 ports"]
    T4["T4 infra"]
    T5["T5 app"]
    T6["T6 app"]
    T7["T7 ports"]
    T8["T8 wiring"]
    T9["T9 ports"]
    T10["T10 ports"]
    T11["T11 ports"]
    T12["T12 ports"]
    T13["T13 ports"]
    T14["T14 tests"]
    T15["T15 docs"]
    T1 --> T4
    T1 --> T5
    T2 --> T5
    T4 --> T5
    T1 --> T6
    T2 --> T6
    T4 --> T6
    T3 --> T8
    T5 --> T8
    T6 --> T8
    T7 --> T9
    T8 --> T9
    T7 --> T10
    T8 --> T10
    T7 --> T11
    T8 --> T11
    T7 --> T12
    T8 --> T12
    T8 --> T13
    T9 --> T14
    T10 --> T14
    T11 --> T14
    T12 --> T14
    T13 --> T14
    T8 --> T15
```

Waves: 1 = T1, T2, T3, T7 (parallel) · 2 = T4 · 3 = T5, T6 (parallel) · 4 = T8 · 5 = T9-T13, T15 (T9-T13 share `internal/cli/profile/profile.go`, serialized) · 6 = T14.

## Tasks

See [tracker.md](./tracker.md) for status. Machine contract: [tasks.json](../tasks.json).

| # | Task | Layer | Blocked by | DoD (short) |
|---|---|---|---|---|
| T1 | [Add profile name and address rules with typed config errors](./t01-profile-name-and-address-rules.md) | domain | — | Table-driven unit tests for name and address rules pass, covering every edge case above |
| T2 | [Define Identity and the CredentialStore contract with a no-op store](./t02-identity-and-credential-store-contract.md) | domain | — | Unit tests for `Identity.Key()` pass for every edge case above |
| T3 | [Carry an error reason through clierr and render reason and warnings](./t03-error-reason-and-warnings-output.md) | ports | — | `version.txtar` still passes unchanged |
| T4 | [Load and atomically save the versioned profile file](./t04-versioned-profile-file.md) | infra | T1 | Fixture tests load every `v1-*` fixture with 0 errors |
| T5 | [Implement the profile store: add, list, get, set current, remove](./t05-profile-store.md) | app | T1, T2, T4 | Store unit tests pass for every AC listed and every edge case above |
| T6 | [Implement the environment resolver with flag-first precedence](./t06-environment-resolver.md) | app | T1, T2, T4 | 32-combination table test passes |
| T7 | [Add the interactive prompt package (text, select, confirm)](./t07-interactive-prompts.md) | ports | — | `go build ./...` + unit tests pass |
| T8 | [Wire global flags, Deps and the shared target helper with its diagnostic line](./t08-root-wiring-and-target-diagnostic.md) | wiring | T3, T5, T6 | Unit tests for diagnostic line and kind→exit mapping pass |
| T9 | [Implement `xme profile add <name> <base-url>`](./t09-profile-add-command.md) | ports | T7, T8 | `profile_add.txtar` passes, covering every listed AC |
| T10 | [Implement `xme profile list` and `xme profile show <name>`](./t10-profile-list-and-show-commands.md) | ports | T7, T8 | `profile_list.txtar` passes covering AC-04, AC-04b, AC-05 |
| T11 | [Implement `xme profile use <name>` with override warning](./t11-profile-use-command.md) | ports | T7, T8 | `profile_use.txtar` passes covering AC-06, AC-07 |
| T12 | [Implement `xme profile remove <name>` with --yes and --dry-run](./t12-profile-remove-command.md) | ports | T7, T8 | `profile_remove.txtar` passes covering AC-08, AC-09 |
| T13 | [Implement `xme profile resolve`](./t13-profile-resolve-command.md) | ports | T8 | `profile_resolve.txtar` passes covering every listed AC |
| T14 | [Run the profile suite on six OS/arch targets and time profile commands](./t14-cross-platform-ci-and-latency.md) | tests | T9, T10, T11, T12, T13 | CI green on all 6 targets |
| T15 | [Update CLAUDE.md for saved-profile location, env vars and error reasons](./t15-update-claude-md-local-state.md) | docs | T8 | CLAUDE.md states the new location, env vars, precedence and `reason` field |

## Risks / Hard rules

- `config` imports nothing from `cli`, `auth` or `api` (sad §5).
- API key never written, logged or printed (spec §6.1, sad §8).
- File never modified on a refused read; writes are temp + fsync + rename, `0700`/`0600` (data-model, sad §8).
- Resolution p95 ≤ 20 ms; profile commands p95 ≤ 100 ms, no network; 3 OS/arch targets (spec §6).
- Only `ResolveTarget` resolves environments (ADR-0001, AC-18).
- Open upstream: OQ-1 (spec AC for API key with a saved winner), OQ-2 (write-failure branch in sad §6), spec §8 rename/change-address (default: none). Tasks follow the contract defaults.
