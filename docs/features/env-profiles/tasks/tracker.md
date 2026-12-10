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
| T14 | Run the profile suite on six OS/arch targets and time profile commands (narrowed to 3 targets by T30) | tests | <TBD lead> | S | T9, T10, T11, T12, T13 | done |
| T15 | Update CLAUDE.md for saved-profile location, env vars and error reasons | docs | <TBD lead> | S | T8 | done |
| T16 | Validate and normalize saved addresses when loading the profile file | infra | <TBD lead> | S | T4 | done |
| T17 | Report a file upgrade from profile use and profile remove | ports | <TBD lead> | S | T16 | done |
| T18 | Refuse a missing home folder instead of reading the working directory | wiring | <TBD lead> | S | T8 | done |
| T19 | Hide credentials embedded in an address from messages | domain | <TBD lead> | S | T17 | done |
| T20 | Store-level concurrency test and Windows-safe atomic replace | infra | <TBD lead> | S | T16 | done |
| T21 | Move latency timing to an opt-in built-binary run and assert resolution p95 | tests | <TBD lead> | S | T14 | done |
| T22 | Align architecture map with ADR-0003 and close the rename open question | docs | <TBD lead> | S | — | done |
| T23 | Hide passwords containing / ? # in redacted addresses | domain | <TBD lead> | S | T19 | done |
| T24 | List invalid base_url and unknown-home refusals in cli.md and data-model.md | docs | <TBD lead> | S | T16, T18 | done |
| T25 | Disable the test cache for make test-latency | tests | <TBD lead> | S | T21 | done |
| T26 | Narrow AC-05b's upgrade notice to older format versions | docs | <TBD lead> | S | T17 | done |
| T27 | Report an unknown credentials state as a failed dry run in profile remove | cli | <TBD lead> | S | T12 | done |
| T28 | Use the contract's profile.insecure_address code in the Target diagnostic | cli | <TBD lead> | S | T8 | done |
| T29 | Keep the API key out of JSON and YAML encoding of Environment | domain | <TBD lead> | S | T6 | done |
| T30 | De-scope the platform-coverage NFR to the targets CI can run now | docs | <TBD lead> | S | T14 | done |

**Total:** 30 tasks (T16-T22 from review 2026-12-10; T23-T26 from re-review 2026-12-10; T27-T30 from third review 2026-12-10).
