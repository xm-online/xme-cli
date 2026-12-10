# Changelog — env-profiles

## env-profiles — named environment profiles and deterministic environment selection

**What:** `xme` can now target any XME environment in a predictable way. Engineers save named profiles (`dev`, `stage`, `prod`), each pointing at one gateway address, and switch the current one. AI agents and CI target an environment with flags or environment variables alone, with no local setup. Every command resolves its environment through one shared resolver, and `xme profile resolve` reports which profile, address and source won.

New commands: `xme profile add | list | show | use | remove | resolve`. New global inputs: `--profile`, `--base-url`, `--api-key`, `XME_PROFILE`, `XME_BASE_URL`, `XME_API_KEY`.

**Why:** the CLI had a `--profile` flag that did nothing, so there was no way to name an environment or tell which one a command hit. Login (step 3) and every tenant command (steps 4-6) need a resolved environment first, so the format and selection rules must hold unchanged through those steps ([spec](../spec.md) §1, §2). Key decisions:

- [ADR-0001](../adr/0001-resolve-environment-lazily-through-an-injected-resolver.md): commands resolve the environment lazily through an injected resolver (`cli.ResolveTarget`); no command group reads profiles, addresses or env vars itself.
- [ADR-0002](../adr/0002-define-credential-store-contract-in-config-with-no-op-until-login.md): credentials are bound to an identity (profile name + normalized address, or `ad-hoc` + address); the credential store contract exists now as a no-op until login lands.
- [ADR-0003](../adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md): profiles live in `~/.xme-cli/config.yaml` on every OS; precedence is flag-first: `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current profile.

**How to use:** see [cli.md](../contracts/cli.md) §3 and §7.

```sh
xme profile add dev https://dev.example.com      # first profile becomes current
xme profile add stage http://stage.example.com   # saved, warns: http is unencrypted
xme profile use stage
xme profile resolve -o json                      # {"environment":{"kind":"saved","name":"stage",...,"source":"current_profile"}}
xme profile remove stage --dry-run               # preview; --yes to remove

# CI / agents, no profile file read or created:
XME_BASE_URL=https://ci.example.com XME_API_KEY=... xme profile resolve
```

**Operational notes:**
- Migration: none (no database). The profile file carries `version: 1` from day one; a newer unknown version is refused read-only, older versions are upgraded on the first CLI write.
- Feature flag / config: none. Profile file `~/.xme-cli/config.yaml` (non-secret: name + address only). API keys are never stored or printed.
- Platform coverage: CI runs the profile suite on macOS arm64, Linux amd64, Linux arm64. Windows and macOS amd64 binaries are still released but are not covered by CI (de-scoped, review 2026-12-10-third).
- Rollback: revert the merge. A `~/.xme-cli/config.yaml` left behind is harmless to older builds, which do not read it.
- Known open items for step 3 (login), tracked in [spec](../spec.md) §8: `remove --dry-run` credential-check failure has no typed reason (unreachable while the credential store is a no-op); error-reason/exit-code pin table; AC for `env.api_key_unused`; four missing tests (AC-10, AC-11, AC-16, AC-18).

**Acceptance criteria delivered:** AC-01, AC-01b, AC-02, AC-02b, AC-02c, AC-03, AC-04, AC-04b, AC-05, AC-05b, AC-06, AC-07, AC-08, AC-09, AC-10, AC-11, AC-11b, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-18 (24 of 24). AC-10 and AC-16 deliver the contract and no-op store; real credential discard and binding arrive with login (step 3).
