# Tracker — login

> Status of every task in the epic. `implement` updates `done` as it commits each task.
> States: `todo` · `in_progress` · `blocked` · `review` · `done`.

| # | Task | Layer | Owner | Estimate | Blocked by | Status |
|---|---|---|---|---|---|---|
| T1 | [Add stored-key rules, key state and key tail in config](./t01-stored-key-rules-state-and-tail.md) | domain | CLI lead | S | — | done |
| T2 | [Load and keep api_key and create_date in the v1 profile file; file errors without parser text](./t02-profile-file-key-and-creation-date-fields.md) | infra | CLI lead | M | T1 | done |
| T3 | [Retire CredentialStore and back remove --dry-run with the entry's key](./t03-retire-credential-store.md) | app | CLI lead | M | T2 | done |
| T4 | [Make ProfileStore.Add write the key and create_date from an injected clock](./t04-store-add-writes-key-and-creation-date.md) | app | CLI lead | S | T3 | done |
| T5 | [Choose the key in config.Resolver: flag > stored > XME_API_KEY, with source and state](./t05-resolver-chooses-the-key.md) | app | CLI lead | M | T2 | done |
| T6 | [Add RequireKey with auth.key_missing / auth.key_invalid and the new --api-key help text](./t06-require-key-auth-errors-and-flag-help.md) | ports | CLI lead | S | T5 | done |
| T7 | [Add Prompter.Secret: hidden prompt on a terminal, one line from piped input](./t07-prompter-secret.md) | ports | CLI lead | S | — | done |
| T8 | [Show key state, tail and source in profile list, show and resolve; warn profile.key_unused](./t08-key-state-in-list-show-resolve.md) | ports | CLI lead | M | T3, T5 | done |
| T9 | [Add the key step to profile add --interactive and the profile.key_not_saved warning](./t09-interactive-add-key-step.md) | ports | CLI lead | M | T4, T7, T8 | done |
| T10 | [Redact every known key from errors, warnings and diagnostics](./t10-redact-known-keys.md) | ports | CLI lead | M | T2 | done |
| T11 | [Add the shared key-leak scan and end-to-end scripts for key resolution](./t11-key-leak-scan-and-login-e2e.md) | tests | CLI lead | M | T6, T9, T10 | done |
| T12 | [Pin every error reason to its exit code and close the env-profiles carried test gaps](./t12-reason-pin-table-and-carried-tests.md) | tests | CLI lead | S | T3, T6 | done |
| T13 | [Update CLAUDE.md, root ADR-0004, internal/auth doc and the carried open-question rows](./t13-docs-claude-md-adr-0004-and-carried-rows.md) | docs | CLI lead | S | T6, T10, T12 | done |
| T14 | [Redact JSON warnings and harden the redactor (blank keys, single pass)](./t14-redact-json-warnings-and-harden-redactor.md) | ports | CLI lead | S | — | done |
| T15 | [Make the key hand-off reachable from command groups and align CLAUDE.md](./t15-key-handoff-reachable-from-groups.md) | ports | CLI lead | S | — | done |
| T16 | [Read every piped prompt answer as one line and cap piped line length](./t16-piped-prompts-read-lines-and-cap.md) | ports | CLI lead | S | — | done |
| T17 | [Close test gaps: leak scan after resolve, inner-space keys, benchmark winners](./t17-close-test-gaps-leak-scan-inner-spaces-benchmark.md) | tests | CLI lead | S | — | done |
| T18 | [Fix docs drift: env-profiles AC-16 superseded note and dead Identity.Key](./t18-docs-drift-ac16-and-identity.md) | docs | CLI lead | XS | — | done |
| T19 | [Fail a rejected piped name, address, select or confirm answer without quoting it](./t19-piped-rejection-fails-without-value.md) | ports | CLI lead | S | — | done |
| T20 | [Redact the error once and write it to the raw stderr](./t20-error-path-redacted-once.md) | ports | CLI lead | XS | — | done |
| T21 | [Make the temp-file check real, close env-profiles AC-16 rows, word the YAML error contract](./t21-tmp-check-docs-yaml-error-wording.md) | tests | CLI lead | XS | — | done |
| T22 | [Sweep stale temp save files and keep the profile folder 0700](./t22-sweep-stale-temp-and-folder-mode.md) | infra | CLI lead | S | — | done |
| T23 | [Redact escaped key forms and skip non-string stored keys](./t23-redact-escaped-forms-and-non-string-keys.md) | ports | CLI lead | S | — | done |
| T24 | [Keep stderr clean on a rejected piped key](./t24-piped-key-retry-quiet.md) | ports | CLI lead | XS | — | done |
| T25 | [Align data-model and SAD with the file-error wording and the piped rejection branch](./t25-docs-file-error-wording-and-flow2.md) | docs | CLI lead | XS | — | done |
| T26 | [Sweep stale temp files on every command, tighten the folder on reads, match names without glob](./t26-sweep-every-command-and-literal-match.md) | infra | CLI lead | S | — | done |
| T27 | [Align data-model, SAD and cli.md with the key character set, null key state and redaction rules](./t27-docs-key-charset-null-state-redaction.md) | docs | CLI lead | XS | — | done |

**Total:** 27 tasks (T14 to T18: follow-ups from review-2026-12-11; T19 to T21: from review-2026-12-11-2; T22 to T25: from review-2026-12-11-3; T26, T27: from review-2026-12-11-4), ~15.25 person-days (XS = 0.25 day, S = 0.5 day, M = 1 day).

## Commits

Commits without `SDD-Task` / `SDD-AC` trailers (T1 to T13, T18 to T25; review-2026-12-11-3 S6, review-2026-12-11-4 F5) are mapped here. T14 to T17 carry trailers; T14 also covers `50318ab`. New commits must carry trailers.

| Task | Commit |
|---|---|
| T1 | `f2c9ab4` |
| T2 | `2b4e479` |
| T3 | `10e70d0` |
| T4 | `efc2573` |
| T5 | `6236056` |
| T6 | `99386be` |
| T7 | `fa157e5` |
| T8 | `e7223c5` |
| T9 | `c2e4521` |
| T10 | `93c2aa5` |
| T11 | `c0e964c` |
| T12 | `937cc18` |
| T13 | `200795b` |
| T14 | `90c38a3`, `50318ab` |
| T15 | `c5eeeb1` |
| T16 | `b960fce` |
| T17 | `2091bdb` |
| T18 | `539f25a` |
| T19 | `68b8f60` |
| T20 | `e35bf94` |
| T21 | `f2be4ea` |
| T22 | `b533cf5` |
| T23 | `5fd811b` |
| T24 | `6771f11` |
| T25 | `da15912` |
