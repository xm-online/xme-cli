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
| T8 | [Show key state, tail and source in profile list, show and resolve; warn profile.key_unused](./t08-key-state-in-list-show-resolve.md) | ports | CLI lead | M | T3, T5 | todo |
| T9 | [Add the key step to profile add --interactive and the profile.key_not_saved warning](./t09-interactive-add-key-step.md) | ports | CLI lead | M | T4, T7, T8 | todo |
| T10 | [Redact every known key from errors, warnings and diagnostics](./t10-redact-known-keys.md) | ports | CLI lead | M | T2 | done |
| T11 | [Add the shared key-leak scan and end-to-end scripts for key resolution](./t11-key-leak-scan-and-login-e2e.md) | tests | CLI lead | M | T6, T9, T10 | todo |
| T12 | [Pin every error reason to its exit code and close the env-profiles carried test gaps](./t12-reason-pin-table-and-carried-tests.md) | tests | CLI lead | S | T3, T6 | todo |
| T13 | [Update CLAUDE.md, root ADR-0004, internal/auth doc and the carried open-question rows](./t13-docs-claude-md-adr-0004-and-carried-rows.md) | docs | CLI lead | S | T6, T10, T12 | todo |

**Total:** 13 tasks, ~10 person-days (S = 0.5 day, M = 1 day).
