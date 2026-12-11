## Summary

Adds API key login to `xme`: a saved profile stores its own API key, saved once through `xme profile add --interactive` (hidden prompt or piped line), and every command picks its key in one order: `--api-key` > stored key > `XME_API_KEY`. Profile list/show/resolve show the key state and last-4 tail, never the key; every known key is redacted from errors and warnings. Roadmap step 3; prerequisite for list tenants (step 4). Spec: [docs/features/login/spec.md](docs/features/login/spec.md). Changelog: [docs/features/login/_ship/changelog.md](docs/features/login/_ship/changelog.md).

**Breaking CLI contract (cli.md 2.0.0, accepted in spec §1):** `env.api_key_unused` and `profile.credentials_not_discarded` removed; `--api-key` with a saved profile is now valid; the key tail is printed in data output. **Security review required** (spec §6.1): long-lived keys in a plain owner-only file, no key-to-address binding.

## Acceptance criteria

- AC-01: interactive add saves the key after all other checks; hidden prompt always shown; piped key accepted; abort saves nothing ✓
- AC-02: blank or broken key rejected and asked again ("one unbroken line") ✓
- AC-03: flags-only add never saves a key; `--api-key` gives warning `profile.key_not_saved` ✓
- AC-04: stored key beats `XME_API_KEY`, no warning ✓
- AC-05: `--api-key` wins for any profile, used as given, nothing saved ✓
- AC-06: `XME_API_KEY` fills in only for a profile without a stored key ✓
- AC-07: no key → `auth.key_missing` (exit 3) with remedies; non-calling commands still work ✓ (unit level until step 4)
- AC-08: key state, last-4 tail (keys > 8 chars) and key source in list/show/resolve, table and JSON ✓
- AC-09: no message, warning or diagnostic quotes a key or part of one ✓
- AC-10: remove deletes the key with the profile; `--dry-run` reports it ✓
- AC-13: command groups get the key only via `cli.ResolveTarget` + `envkey.Require` ✓ (unit level until step 4)
- AC-14: invalid stored key not presented, env var does not fill in → `auth.key_invalid` (exit 3) ✓ (unit level until step 4)
- AC-15: add writes name, address, key, `create_date` (UTC); date never shown ✓

AC-11 and AC-12 were removed in the spec revision (binding dropped, ADR-0002).

## Design

- Spec: `docs/features/login/spec.md`
- Architecture: `docs/features/login/sad.md`
- Decisions: `docs/features/login/adr/` (ADR-0001 retire the credential store, key in the profile entry; ADR-0002 no binding record; ADR-0003 key chosen in the environment resolver)
- Data model: `docs/features/login/data-model.md` (profile file stays `version: 1`, optional `api_key` + `create_date`; no database migration)
- CLI contract: `docs/features/login/contracts/cli.md` (2.0.0, delta over env-profiles 1.0.0)
- Reviews: `docs/features/login/_review/` (round 5: PASS)

## Tasks (SDD-Task trailers)

- `f2c9ab4` feat(login): Add stored-key rules, key state and key tail in config (SDD-Task T1)
- `fa157e5` feat(login): Add Prompter.Secret with hidden terminal input and piped lines (SDD-Task T7)
- `2b4e479` feat(login): Keep api_key and create_date in the v1 profile file (SDD-Task T2)
- `10e70d0` feat(login): Retire CredentialStore and back remove --dry-run with the stored key (SDD-Task T3)
- `6236056` feat(login): Choose the key in the resolver: flag, stored key, then XME_API_KEY (SDD-Task T5)
- `93c2aa5` feat(login): Redact every known key from errors, warnings and diagnostics (SDD-Task T10)
- `efc2573` feat(login): Write the key and create_date in ProfileStore.Add from an injected clock (SDD-Task T4)
- `99386be` feat(login): Add RequireKey with auth.key_missing / auth.key_invalid and new --api-key help (SDD-Task T6)
- `e7223c5` feat(login): Show key state, tail and source in profile list, show and resolve (SDD-Task T8)
- `c2e4521` feat(login): Add the key step to profile add --interactive and profile.key_not_saved (SDD-Task T9)
- `937cc18` test(login): Pin every error reason to its exit code and close carried test gaps (SDD-Task T12)
- `c0e964c` test(login): Add the keyleak scan and end-to-end scripts for key resolution (SDD-Task T11)
- `200795b` docs(login): Update CLAUDE.md, ADR-0004, internal/auth doc and carried rows (SDD-Task T13)
- `7047638` docs(login): Add review-2026-12-11 and follow-up tasks T14 to T18
- `90c38a3` fix(login): Redact JSON warnings and harden the redactor (blank keys, single pass) (SDD-Task T14)
- `c5eeeb1` refactor(login): Make the key hand-off reachable from command groups and align CLAUDE.md (SDD-Task T15)
- `b960fce` fix(login): Read every piped prompt answer as one line and cap piped line length (SDD-Task T16)
- `2091bdb` test(login): Close test gaps: leak scan after resolve, inner-space keys, benchmark winners (SDD-Task T17)
- `539f25a` docs(login): Fix docs drift: env-profiles AC-16 superseded note and dead Identity.Key (SDD-Task T18)
- `7c80ea0` docs(login): Mark follow-up tasks T14 to T18 done
- `50318ab` fix(login): Redact only JSON warning messages on stdout, not the data (SDD-Task T14)
- `5cbff94` docs(login): Add review-2026-12-11-2 and follow-up tasks T19 to T21
- `68b8f60` fix(login): Fail a rejected piped prompt answer without quoting it (SDD-Task T19)
- `e35bf94` fix(login): Redact the error once and write it to the raw stderr (SDD-Task T20)
- `f2be4ea` test(login): Make the temp-file check real, close AC-16 rows, word the YAML error contract (SDD-Task T21)
- `aae27a3` docs(login): Add review-2026-12-11-3 and follow-up tasks T22 to T25
- `b533cf5` fix(login): Sweep temp save files left by a killed save and keep the folder owner-only (SDD-Task T22)
- `5fd811b` fix(login): Redact quoted key forms and skip null or short non-text stored keys (SDD-Task T23)
- `6771f11` fix(login): Keep stderr clean when a piped key line is rejected (SDD-Task T24)
- `da15912` docs(login): Align data-model and SAD with the file-error wording and the piped rejection branch (SDD-Task T25)
- `8a68620` docs(login): Add review-2026-12-11-4 and follow-up tasks T26, T27
- `395e1f8` docs(login): Align data-model, SAD and cli.md with the key character set, null key state and redaction rules (SDD-Task T27)
- `a50d11c` fix(login): Sweep stale temp files on every command, tighten the folder on reads, match names without glob (SDD-Task T26)

## Verification

- Unit + e2e (testscript): `go test -race -count=1 ./...` pass (all packages)
- Integration: `make test-integration` pass (no real-environment tests apply to this step)
- Latency: `make test-latency` pass, profile command p95 ≤ 10.6 ms; `BenchmarkResolve` ≈ 93 ns/op (budget 20 ms)
- Lint + vet: `go vet ./...` clean, `golangci-lint run` 0 issues; `make generate-check` clean
- Key-leak scan (`keyleak`) runs after every command in the login testscript scenarios
- Ran the feature: **deferred** at the owner's request (2026-12-11). Live checks with the built binary were not run in this ship; the review rounds 4 and 5 reproduced selected behaviours with a scratch binary (temp-file sweep, folder tightening, glob-char home, `null` key). AC-07, AC-13 and AC-14 auth failures cannot be run live until step 4 adds a command that calls an environment.

## Operational notes

- Migration: none. `~/.xme-cli/config.yaml` stays `version: 1` and now may hold `api_key` + `create_date` (confidential; folder `0700`, file `0600` on save).
- Feature flag / config: none.
- Rollback: revert the merge; files with keys still load in the env-profiles build (fields ignored).
- Open for step 4 (spec §8): gateway header/scheme, partial key echoes in responses, key prefix for secret scanners.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
