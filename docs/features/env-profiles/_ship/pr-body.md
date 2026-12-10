## Summary

Adds environment profiles to `xme`: named saved profiles (`xme profile add|list|show|use|remove|resolve`), ad-hoc targets via `--base-url`/`XME_BASE_URL` + API key for CI and agents, and one shared resolver with flag-first precedence that every later command group uses. Roadmap step 2; prerequisite for login (step 3). Spec: [docs/features/env-profiles/spec.md](docs/features/env-profiles/spec.md). Changelog: [docs/features/env-profiles/_ship/changelog.md](docs/features/env-profiles/_ship/changelog.md).

## Acceptance criteria

- AC-01: first added profile is saved and becomes current ✓
- AC-01b: missing name/address is a usage error; `--interactive` asks for them ✓
- AC-02: invalid name or address rejected, nothing saved ✓
- AC-02b: http address saved with an unencrypted warning ✓
- AC-02c: equivalent addresses normalize to one form ✓
- AC-03: duplicate name in any letter case blocked (conflict) ✓
- AC-04: list in table and JSON, current marked ✓
- AC-04b: show known profile; unknown is not found ✓
- AC-05: unreadable / malformed / newer-version file stops the command, file untouched ✓
- AC-05b: older or hand-edited file used unchanged; first CLI write upgrades it ✓
- AC-06: switch current profile; warns when a higher-priority source overrides it ✓
- AC-07: switch to unknown profile refused, names listed ✓
- AC-08: remove needs `--yes` / interactive confirm; `--dry-run` changes nothing ✓
- AC-09: removing the current profile clears the pointer and says so ✓
- AC-10: remove discards bound credentials (contract + no-op store until step 3) ✓
- AC-11: ad-hoc target via env/flag, no profile file read or created, API key never printed ✓
- AC-11b: ad-hoc address without API key or invalid is a usage error ✓
- AC-12: no selection source is a usage error with guidance ✓
- AC-13: precedence `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current ✓
- AC-14: winning source naming a missing profile is not found, no fallback ✓
- AC-15: `profile resolve -o json` reports name, address, source, no network, no key ✓
- AC-16: resolution carries the credential identity (name + normalized address / ad-hoc) ✓
- AC-17: table-mode diagnostic line with profile, address, source; none in JSON ✓
- AC-18: command groups get the environment only via `cli.ResolveTarget` ✓

## Design

- Spec: `docs/features/env-profiles/spec.md`
- Architecture: `docs/features/env-profiles/sad.md`
- Decisions: `docs/features/env-profiles/adr/` (ADR-0001 lazy injected resolver, ADR-0002 credential store contract with no-op, ADR-0003 `~/.xme-cli` + flag-first precedence)
- Data model: `docs/features/env-profiles/data-model.md` (profile file format v1, no database migration)
- CLI contract: `docs/features/env-profiles/contracts/cli.md`
- Reviews: `docs/features/env-profiles/_review/` (fourth review: PASS)

## Tasks (SDD-Task trailers)

- `4133ccd` docs(env-profiles): De-scope platform-coverage NFR to three targets
- `53bfdd1` fix(env-profiles): Exclude Environment.APIKey from JSON and YAML serialization
- `15b6406` fix(env-profiles): Align Target helper warning code with the contract
- `2e90dfa` fix(env-profiles): Report an unknown credentials state as a failed dry run in profile remove
- `d2bb52a` docs(env-profiles): Narrow AC-05b's upgrade notice to older format versions
- `9a620df` docs(env-profiles): List invalid base_url and unknown-home refusals in cli.md and data-model.md
- `cbdf7b4` test(env-profiles): Disable the test cache for make test-latency
- `2e5ce03` fix(env-profiles): Hide passwords containing / ? # in redacted addresses
- `fcc3d8a` docs(env-profiles): Align architecture map with ADR-0003 and close the rename open question
- `660f7da` test(env-profiles): Move latency timing to an opt-in built-binary run and assert resolution p95
- `9a9bda9` fix(env-profiles): Store-level concurrency test and Windows-safe atomic replace
- `a163cc3` fix(env-profiles): Hide credentials embedded in an address from messages
- `120ae62` fix(env-profiles): Refuse a missing home folder instead of reading the working directory
- `8d2c061` fix(env-profiles): Report a file upgrade from profile use and profile remove
- `a4002ae` fix(env-profiles): Validate and normalize saved addresses when loading the profile file
- `4fa7816` fix(env-profiles): store saved profiles in ~/.xme-cli per ADR-0003
- `d5bae21` feat(env-profiles): Run the profile suite on six OS/arch targets and time profile commands
- `b97b443` feat(env-profiles): Update CLAUDE.md for saved-profile location, env vars and error reasons
- `02f4bdf` feat(env-profiles): Implement `xme profile resolve`
- `ce5b590` feat(env-profiles): Implement `xme profile remove <name>` with --yes and --dry-run
- `5f88f70` feat(env-profiles): Implement `xme profile use <name>` with override warning
- `3b4b42a` feat(env-profiles): Implement `xme profile list` and `xme profile show <name>`
- `d6615bd` feat(env-profiles): Implement `xme profile add <name> <base-url>`
- `558fe4a` feat(env-profiles): Wire global flags, Deps and the shared target helper with its diagnostic line
- `bd44d9a` feat(env-profiles): Implement the environment resolver with flag-first precedence
- `1e0de9d` feat(env-profiles): Implement the profile store: add, list, get, set current, remove
- `ea67024` feat(env-profiles): Load and atomically save the versioned profile file
- `ea2728b` feat(env-profiles): Add the interactive prompt package (text, select, confirm)
- `201f0e4` feat(env-profiles): Carry an error reason through clierr and render reason and warnings
- `6a9facb` feat(env-profiles): Define Identity and the CredentialStore contract with a no-op store
- `7e2b07d` feat(env-profiles): Add profile name and address rules with typed config errors

## Verification

- Unit + e2e (testscript): `make test` pass; `go test -race -count=1 ./...` pass
- Latency: `make test-latency` pass, profile command p95 ≈ 8 ms (budget 100 ms)
- Integration: `make test-integration` pass (no real-env tests apply to this step)
- Lint + vet: `make lint` 0 issues; `make generate-check` clean
- Ran the feature (built `bin/xme`, darwin arm64, isolated `HOME`):
  - AC-01/AC-02c: `add dev https://Dev.Example.com:443/` → saved as `https://dev.example.com`, now current, exit 0
  - AC-03: `add Dev ...` → conflict "unique regardless of letter case", exit 5
  - AC-02/AC-02b: `bad name` and `ftp://` rejected exit 2 with expected form; `http://` saved with unencrypted warning
  - AC-06: `XME_PROFILE=dev xme profile use stage` → switched, warning names `XME_PROFILE`
  - AC-07/AC-14: `use qa` → exit 4 listing `dev, stage`; `resolve --profile qa -o json` → `profile.not_found` "(from --profile)", exit 4, no fallback
  - AC-08/AC-09: `remove stage` without flag → exit 2 explaining `--yes`; `--dry-run` reports, file unchanged; `--yes` removes and clears current with guidance
  - AC-11/AC-11b: empty HOME + `XME_BASE_URL` + `XME_API_KEY` → `ad-hoc` / `XME_BASE_URL`, key absent from stdout/stderr, no `~/.xme-cli` created; without key → `env.api_key_missing`, exit 2
  - AC-12: nothing selected → exit 2 listing every way to choose an environment
  - AC-13: `XME_PROFILE=dev --base-url ...` → `--base-url` wins
- Not exercised for real: AC-17 diagnostic line on a non-profile command and AC-10 credential discard (no such command / credential store yet; covered by unit tests on the target helper and a fake credential store)

## Operational notes

- Migration: none. New local file `~/.xme-cli/config.yaml` (`version: 1`, non-secret).
- Feature flag / config: none.
- CI covers macOS arm64, Linux amd64, Linux arm64; Windows and macOS amd64 binaries still ship without CI coverage.
- Open items for step 3 (login) are in spec §8.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
