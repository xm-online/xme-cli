# Changelog — login

## login — API key per saved profile, one key order for every command

**What:** a saved profile can now hold its own API key (from the XME Admin UI). The key is saved once, as the last step of `xme profile add --interactive` (typed at a hidden prompt or piped on input), and every later command against that profile uses it. Per run, CI and agents give a key with `--api-key` (any profile, saved or ad-hoc) or `XME_API_KEY` (only for profiles without a stored key). `profile list`, `show` and `resolve` show the key state (`stored`, `invalid`, `none`), the last 4 characters of a key longer than 8 characters, and (resolve) which source the key came from. Removing a profile removes its key; `remove --dry-run` says a stored key would be removed.

**Why:** saved profiles had no way to authenticate, so engineers exported a key before each command, and nothing stopped a key exported for one environment from reaching another ([spec](../spec.md) §1, §2). List tenants (step 4) is the first command that calls an environment and needs a key on every call. Key decisions:

- Authentication is API key only: password login, tokens, refresh and client credentials are dropped (spec §1, roadmap D3/D4 obsolete).
- [ADR-0001](../adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md): the env-profiles credential store contract is retired; the key lives in the profile entry in `~/.xme-cli/config.yaml`. No OS keychain, no separate credentials file.
- [ADR-0002](../adr/0002-keep-the-stored-key-in-the-entry-without-a-binding-record.md): no binding record; the key moves with its entry on rename, copy or address edit (accepted residual risk, spec §6.1).
- [ADR-0003](../adr/0003-choose-the-api-key-in-the-environment-resolver.md): the key is chosen in the environment resolver, order `--api-key` > stored key > `XME_API_KEY`; command groups get it only through `cli.ResolveTarget` + `envkey.Require`.

**How to use:** see [cli.md](../contracts/cli.md) §2.1, §3 and §7.

```sh
xme profile add dev https://dev.example.com --interactive   # name/address checks, then hidden "API key" prompt
printf '%s\n' "$KEY" | xme profile add stage https://stage.example.com --interactive   # scripted provisioning
xme profile list                                  # key state (stored / invalid / none) and the last-4 tail
XME_API_KEY=other xme profile resolve --profile dev -o json   # key.source "stored": the stored key wins
xme profile resolve --profile dev --api-key "$CI_KEY"          # key.source "flag", nothing saved
xme profile remove dev --dry-run                  # reports the stored key would be removed
```

**Operational notes:**
- Migration: none (no database). The profile file stays at `version: 1`; `api_key` and `create_date` are optional fields. env-profiles files load unchanged, and files with keys load in the shipped env-profiles release.
- Breaking CLI contract (cli.md 2.0.0, accepted in spec §1): `env.api_key_unused` and `profile.credentials_not_discarded` are removed; `--api-key` with a saved profile is now valid; the last 4 key characters are printed in list/show/resolve data output. New reasons `auth.key_missing`, `auth.key_invalid` (exit 3, used from step 4); new warnings `profile.key_not_saved`, `profile.key_unused`.
- Security: `~/.xme-cli/config.yaml` now holds long-lived secrets. Folder `0700`, file `0600` on every save (a hand-loosened file is tightened on the next save, not on reads); every command tightens an existing folder and sweeps temp save files older than 10 s. Every known key is redacted from errors, warnings and diagnostics. Security review is required (spec §6.1): plain-file secret storage and no key-to-address binding.
- Feature flag / config: none.
- Rollback: revert the merge. A file with `api_key` / `create_date` stays readable by the env-profiles build (the fields are ignored); users then go back to exporting `XME_API_KEY`, which env-profiles rejects with a saved profile (`env.api_key_unused`).
- Open for step 4 (spec §8): the gateway header/scheme for the key, partial key echoes in environment responses, a recognizable key prefix for secret scanners.

**Acceptance criteria delivered:** AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08, AC-09, AC-10, AC-13, AC-14, AC-15 (13 of 13; AC-11 and AC-12 removed in the spec revision). AC-07 and AC-14 auth failures and AC-13 are verified at unit level (`envkey`) until step 4 adds the first command that calls an environment.
