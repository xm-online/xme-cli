# Tracker — env-profiles

> Status of every task in the epic. `implement` updates `done` as it commits each task.
> States: `todo` · `in_progress` · `blocked` · `review` · `done`.

| # | Task | Layer | Owner | Estimate | Blocked by | Status |
|---|---|---|---|---|---|---|
| T1 | Add profile name and address rules with typed config errors | domain | <TBD lead> | S | — | done |
| T2 | Define Identity and the CredentialStore contract with a no-op store | domain | <TBD lead> | S | — | done |
| T3 | Carry an error reason through clierr and render reason and warnings | ports | <TBD lead> | S | — | done |
| T4 | Load and atomically save the versioned profile file | infra | <TBD lead> | M | T1 | done |
| T5 | Implement the profile store: add, list, get, set current, remove | app | <TBD lead> | M | T1, T2, T4 | done |
| T6 | Implement the environment resolver with flag-first precedence | app | <TBD lead> | M | T1, T2, T4 | done |
| T7 | Add the interactive prompt package (text, select, confirm) | ports | <TBD lead> | S | — | done |
| T8 | Wire global flags, Deps and the shared target helper with its diagnostic line | wiring | <TBD lead> | M | T3, T5, T6 | done |
| T9 | Implement `xme profile add <name> <base-url>` | ports | <TBD lead> | M | T7, T8 | done |
| T10 | Implement `xme profile list` and `xme profile show <name>` | ports | <TBD lead> | S | T7, T8 | done |
| T11 | Implement `xme profile use <name>` with override warning | ports | <TBD lead> | S | T7, T8 | done |
| T12 | Implement `xme profile remove <name>` with --yes and --dry-run | ports | <TBD lead> | M | T7, T8 | done |
| T13 | Implement `xme profile resolve` | ports | <TBD lead> | M | T8 | done |
| T14 | Run the profile suite on six OS/arch targets and time profile commands | tests | <TBD lead> | S | T9, T10, T11, T12, T13 | done |
| T15 | Update CLAUDE.md for saved-profile location, env vars and error reasons | docs | <TBD lead> | S | T8 | done |

**Total:** 15 tasks, ~11 person-days.
