---
status: Draft
owner: "XME CLI lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-12-11"
feature_size: "S"
---

# Spec — login

> **Glossary:** [CONTEXT](../../../CONTEXT.md)
> **Reference module / docs / channels used:** `docs/features/env-profiles/` (spec, contracts/cli.md, ADR-0002, ADR-0003), `docs/adr/0004-profiles-file-and-os-keychain.md`, `docs/architecture-map.md`. Confluence / Jira: deferred by the CLI lead ("I'll give info later"), see §8.

## 1. Context

Engineers, AI agents and CI pipelines can point xme at any XME environment through profiles (env-profiles), but a saved profile has no way to authenticate: today only ad-hoc targets carry an API key, and only for one command. Engineers who work against dev, stage and prod every day have to export the right API key before each command, and nothing stops a key exported for one environment from being used against another.

There is no external trigger. Roadmap step 3 sits on the critical path: list tenants (step 4) is the first command that calls an environment, and it needs a credential for every call it makes. The original plan (password login with cached, refreshed tokens and client credentials for CI) is replaced: XME issues long-lived API keys in the XME Admin UI, and the CLI authenticates with those keys only.

Committed approach: an Engineer saves the API key of a profile once, as the last step of adding the profile interactively; the key is stored in that profile's entry in the profile file in `~/.xme-cli/`, moves with the entry, and is never shown again beyond its last 4 characters. Each command takes its key from the explicit key flag first, then the key stored for the winning saved profile, then the API key environment variable; ad-hoc profiles keep working as today. Grounding: comparable CLIs keep keys in an OS secret store or a separate credentials file, so a key inside the shared profile file is the weakest common pattern and needs explicit safeguards (researcher, 2026-12-10); the sharpest failure found is an exported key reaching a different environment than the one it was issued for (devil's advocate, 2026-12-10); the key order closes it for exported keys, while a key carried by a copied or hand-edited entry is accepted as a residual risk (§6.1). Success: an Engineer configures dev, stage and prod with keys once and never exports a key again.

- Decision: authentication is API key only; no password login, tokens, refresh or client credentials (user, specify 2026-12-10). Roadmap D3 and D4 become obsolete.
- Decision: the key is stored as part of the profile entry in the existing profile file, not in an OS secret store or a separate file (user, specify 2026-12-10). This reverses "API keys are never stored" (env-profiles §3, §6.1, CLAUDE.md) and partly supersedes ADR-0004's "secrets never stored in plain config files".
- Decision: a key is saved only through interactive profile add, and interactive add requires one; flags-only mode never saves a key. This is an explicit exception to the rule that interactive prompts and flags fill the same inputs (user, specify 2026-12-10).
- Decision: key order is key flag > stored key > API key environment variable (user, specify 2026-12-10). This reverses env-profiles' rule that a key flag with a saved profile is a usage error.
- Decision: no key check against the environment when saving; no rotate, login or logout command (user, specify 2026-12-10).
- Decision: no binding: a stored key belongs to the entry that holds it and moves with it on rename, copy or address edit (user, specify revision 2026-12-11). This reverses the binding decided in the critic resolution of 2026-12-11 and removes former US-06, AC-11 and AC-12; login design ADR-0002 is rewritten in place to record it.
- Decision: a profile entry holds exactly name, address, API key and creation date; the creation date records when the profile was added (any mode), is stored only and appears in no output (user, specify revision 2026-12-11).
- Decision: breaking changes to the shipped env-profiles contract, accepted: the "API key unused" usage error is removed (a key flag with a saved profile is now valid); the key is now partly printed (last 4 characters), reversing "never printed" (env-profiles §6.1, cli.md §6); the profile entry and profile and resolve output gain key fields. This misses env-profiles' KPI of 0 breaking changes by step 5 (critic resolution 2026-12-11).

## 2. Goals

- Engineers run any environment-targeting command against a saved profile without handling the API key again after saving it.
- A stored key beats an exported key for the profile that holds it, and a key is never shown beyond its last 4 characters in profile list, show and resolve output.
- AI agents and CI pipelines authenticate with no interactive step: through a profile prepared in advance or a key given per run.

## 3. Non-goals

- Password login, tokens, token refresh, client credentials: XME issues API keys for CLI use; the OAuth path is dropped.
- Saving a key in flags-only mode or from a command-line flag: keys are saved only through interactive add, so a key never appears on a command line on its way into the file. Interactive add also reads a key piped on its input, so a script can provision a profile without a person at a terminal (user, clarify 2026-12-11).
- Rotate, replace or remove-key commands (login / logout): a key is changed by removing and re-adding the profile, or by replacing the key text by hand; revisit on demand.
- Checking the key against the environment when saving: no lookup exists today; a wrong key shows up on the first command that calls the environment.
- OS secret store or a separate credentials file: rejected for simplicity; the key sits in the profile file protected by owner-only access.
- Binding a key to the profile name and address it was saved for: a key moves with its entry on rename, copy or address edit; risk: a copied block or an edited address sends the key to another environment, documented in §6.1 and flagged to the security review.
- Showing the creation date in any output: stored for people reading the file and for later features.
- A one-time warning that the profile file now holds secrets: not adopted; risk: users keep treating the file as shareable (pasting, committing, syncing it), mitigated only by documentation.

## 4. User stories

### US-01: Add a profile, with its key when interactive
**As an** Engineer (interactive, with the API key from XME Admin UI entered right after the name and address) or AI agent (flags-only, without a key) **I want** to add a profile whose entry records when it was added **so that** later commands against that profile authenticate without me handling the key again.

### US-02: Commands use the stored key
**As an** Engineer or AI agent **I want** commands that target a saved profile to use the key stored for it **so that** I only choose the profile, never the key.

### US-03: Give a key per run
**As a** CI pipeline or AI agent **I want** to give an API key for one command by flag, or by environment variable when the profile has none stored **so that** I can authenticate without a stored key and without editing files.

### US-04: See whether a key is set, never the key
**As an** Engineer or AI agent **I want** to see whether a profile has a stored key, its last 4 characters, and which key source a command used **so that** I can tell why a command is or is not authenticated and which key is set without the key ever being displayed in full.

### US-05: Keys go away with their profile
**As an** Engineer **I want** removing a profile to remove its key **so that** no key is left behind on my machine or a shared runner.

<!-- US-06 (key binding) removed in the specify revision of 2026-12-11: the key moves with its entry. -->

## 5. Acceptance criteria

### AC-01 (US-01) — happy path
**Given** an Engineer adding profile "dev" in interactive mode
**When** they give the name, then the address, then paste the API key at the hidden key prompt
**Then** the system saves the profile with its key, confirms the profile was added with a key stored, and never shows the key on screen; interactive add does not finish without a key (an empty answer is asked again, per AC-02); the hidden key prompt is always shown in interactive mode, even when the name and address were given up front, and a key given by flag is never saved (the same warning as AC-03 is returned); a key piped on input instead of typed is accepted the same way; the name, address, duplicate-name and file checks run before the key prompt, so no key is asked for an add that cannot succeed; aborting at the key prompt saves nothing

### AC-02 (US-01) — error
**Given** an Engineer at the key prompt
**When** the pasted key is blank or contains spaces, line breaks or control characters inside it (surrounding spaces and line breaks are removed first)
**Then** the system rejects the key, asks for it again, and explains that a key is one unbroken line of characters

### AC-03 (US-01) — domain invariant
**Given** an Engineer or AI agent adding a profile in flags-only mode
**When** the command runs
**Then** the system saves the profile without a key and offers no way to pass a key for saving; when a key was offered by the key flag, the command still succeeds and returns a warning, also in machine-readable output, that keys are saved only in interactive mode; a set API key environment variable does not trigger that warning

### AC-04 (US-02) — authorization
**Given** profile "dev" has a stored key and no key flag is given (the presentation rule: a stored key is presented for its own profile and an exported key never replaces it)
**When** an Engineer or AI agent runs a command that targets "dev" (by profile flag, profile variable or as the current profile), even with the API key environment variable set
**Then** the command uses the key stored for "dev" and reports the stored key as its key source; the ignored environment variable produces no warning

### AC-05 (US-03) — happy path
**Given** any winning profile, saved or ad-hoc
**When** a CI pipeline or AI agent gives a key with the key flag
**Then** the command uses that key for this run only, as given (the key rules of AC-02 apply to stored keys only), reports the flag as its key source, and saves nothing

### AC-06 (US-03) — happy path
**Given** saved profile "stage" has no stored key
**When** a CI pipeline runs a command targeting "stage" with the API key environment variable set and no key flag
**Then** the command uses the key from the environment variable as given (the key rules of AC-02 apply to stored keys only) and reports it as the key source

### AC-07 (US-03) — error
**Given** saved profile "stage" has no stored key
**When** an AI agent runs a command that calls the environment with no key flag and no API key environment variable
**Then** the system fails as an authentication problem, names the profile, and lists the ways to provide a key (re-add the profile interactively, the key flag, the environment variable); commands that do not call the environment still work

### AC-08 (US-04) — happy path
**Given** profiles "dev" (key stored) and "prod" (no key)
**When** an Engineer or AI agent lists, shows or resolves profiles, in table or machine-readable format
**Then** each profile shows its key state (stored, invalid or none) and, for a stored key, only its last 4 characters (none for a key of 8 characters or fewer, for every key source); an invalid key (AC-14) shows no tail; an ad-hoc target's key state is none; the resolved environment shows the key source (flag, stored, environment variable or none), the key state, and the last 4 characters of the chosen key whatever its source; resolving a profile with an invalid key and no key flag succeeds with key source none (with the key flag, the flag is the source); no other part of the key ever appears

### AC-09 (US-04) — domain invariant
**Given** a profile file with stored keys that is unreadable, malformed or rejected for any reason
**When** any command reports the problem, in any format, or any command fails for any other reason, including an environment response that echoes the key back
**Then** no message, warning or diagnostic quotes a key or part of one (the full value of every key known in the run, presented or stored, is removed before printing, including a key echoed by the environment); problems are described by profile name and rule only

### AC-10 (US-05) — cross-context
**Given** profile "old" has a stored key
**When** the Engineer removes "old" (with confirmation), or previews removal with the dry-run flag
**Then** removal deletes the profile and its key together, leaving no copy of the key in the profile folder; the dry run reports that a stored key would be removed and changes nothing

### AC-11 — removed
<!-- Removed in the specify revision of 2026-12-11 (was: key not presented after rename, copy or address edit; binding dropped). -->

### AC-12 — removed
<!-- Removed in the specify revision of 2026-12-11 (was: key without binding record is unbound; binding dropped). -->

### AC-13 (US-02) — cross-context
**Given** a later command group (tenants, step 4) calls an environment
**When** it needs credentials
**Then** it receives the key chosen by these rules together with the resolved environment, and no command group reads a key from flags, variables or the file on its own

### AC-14 (US-02) — error
**Given** the entry of profile "dev" holds a stored key that breaks the key rules of AC-02 after the same trimming (edited by hand)
**When** a command targets "dev" with no key flag, with or without the API key environment variable set
**Then** the system does not present that key and the environment variable does not fill in; a command that calls the environment fails as an authentication problem, names the profile, says its stored key is invalid, and lists the remedies (re-add the profile with its key, or give a key with the key flag, which still wins over an invalid stored key); a blank stored key counts as no key (AC-06, AC-07 apply); other profiles keep working

### AC-15 (US-01) — domain invariant
**Given** an Engineer or AI agent adds a profile, in interactive or flags-only mode
**When** the profile is saved
**Then** add writes only the name, the address, the key when one was saved, and the date and time the profile was added (UTC); other keys already present in an entry are kept on rewrite, as in env-profiles; the date appears in no output, is never filled in for entries saved before this release, and a missing or unreadable date is ignored, never an error; a key replaced or added by hand in an entry counts as a stored key and is used when it meets the key rules of AC-02 after the same trimming, otherwise AC-14 applies

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Key leakage | 0 occurrences of a test key (or any 6+ character substring of it) in stdout or stderr across the whole profile and resolve test suite, all formats, all error paths; the only allowed key characters are the last-4 tail in list, show and resolve data output (AC-08) | test-suite key-leak scan in CI |
| File protection | profile folder owner-only (`0700`), file and any temporary save file owner-only (`0600`) on 100% of runs; 0 leftover temporary files after an interrupted save is followed by any command | permission + crash-recovery tests in CI on 3 OS/arch targets |
| Key resolution overhead p95 | ≤ 20 ms per command (unchanged from env-profiles), no network | benchmark test in CI |
| Format compatibility | 100% of env-profiles v1 fixture files load unchanged; the file stays at version 1, the key and the creation date are optional fields; a file with stored keys loads with 0 errors in this release and in the shipped env-profiles release | fixture tests in CI |

## 6.1 Security / privacy

- **Data classification:** confidential: the profile file now holds long-lived API keys that authenticate against XME environments until revoked in the XME Admin UI.
- **Personal data touched:** none; the key identifies a platform credential, not a person.
- **AuthZ/AuthN impact:** saved profiles gain a credential; the key order (flag > stored > environment variable) decides which key is presented; a stored key goes wherever its entry points. No new permission checks inside the CLI; the environment decides what the key may do.
- **Abuse cases:**
  - Key exported for one environment reaching another: a stored key always beats the environment variable; the environment variable only fills in for profiles without a key.
  - Key carried by a hand edit, rename or copied profile block: not mitigated; the key moves with its entry and is presented to whatever address the entry holds (§3 non-goal). Residual risk, flagged to the security review; key tails in list output let an Engineer spot the same key on two profiles.
  - Key read from the file by people, backups, dotfile managers or AI coding agents: owner-only file access; not mitigated beyond that (§3 non-goal), documented as a residual risk.
  - Key leaking through output, error messages or partial quotes: only the last 4 characters appear, in list, show and resolve data output, to tell keys apart; errors and warnings show no part of a key (AC-08, AC-09, NFR key leakage).
  - Key left on a shared CI runner: CI is steered to per-run keys; a profile removal deletes its key (AC-10); cleaning runners stays the pipeline owner's job.
  - Key typed on a command line: never accepted for saving; the per-run key flag remains visible in shell history and process lists; its help text recommends the environment variable for profiles without a stored key and the key flag as the only way to override a stored key.
- **Security review:** Required: stores long-lived secrets in a plain file, reverses the env-profiles "never stored" rule, and has no binding between a key and the address it was saved for.

## 7. Metrics / KPIs

- **Exported keys needed for daily work against saved profiles** — baseline: one export per environment switch, target: 0 within 2 weeks of release for engineers who re-added their profiles, checked with 2 engineers.
- **Keys found in CLI output or logs** — baseline: 0, target: 0 reported in the first 3 months after release.
- **Exported keys used for a profile that holds a stored key** — baseline: 0 (no authenticated commands yet), target: 0 reported incidents in the first 3 months after step 4 ships. Misdirection through a copied or hand-edited entry is not prevented (§3) and is tracked through user reports; any report triggers revisiting the binding non-goal.

## 8. Open questions

- [ ] Which request header and scheme does the XME gateway expect for an API key, and is a key scoped to one environment, one tenant or one user? Default now: one header, one environment per key. Source: Confluence / Jira page the CLI lead will provide. — owner: CLI lead, due: before the step 4 (list tenants) spec
- [ ] Does an XME API key have a recognizable prefix that secret scanners can detect? Default now: unknown, no scanner rule. — owner: CLI lead, due: before sdd:tasks login (carried from before sdd:design: does not change the architecture, sad.md §11)
- [x] Resolved in design 2026-12-11: retire ([ADR-0001](./adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md)). Was: Keep, repoint at the profile entry, or retire env-profiles ADR-0002's credential store contract and its "credentials not discarded" error branch (earlier user preference: retire, chosen when storage was not planned)? Default now: repoint. — owner: CLI lead, due: before sdd:design login
- [x] Resolved in api 2026-12-11: printable ASCII 0x21–0x7E for stored keys, tail counted in characters ([contracts/cli.md](./contracts/cli.md) §6). Was: Which characters may an API key contain, and is the last-4 tail counted in characters? Default now: printable ASCII only, tail counted in characters. — owner: CLI lead, due: before sdd:api login (carried from before sdd:design: affects key rules only, sad.md §11)
- [ ] Are partial or truncated echoes of a key in environment responses also removed before printing, and how? Default now: only full key values are removed. — owner: CLI lead, due: before the step 4 (list tenants) spec, when the gateway's error format is known
- [x] Resolved in api 2026-12-11: warning `profile.key_unused`, exit unchanged ([contracts/cli.md](./contracts/cli.md) §3). Was: What does `--api-key` do on profile commands that target no environment (list, show, use, remove): ignored silently or a warning? Default now: ignored silently. — owner: CLI lead, due: before sdd:api login
- [ ] Carried from env-profiles §8 (due "before the step 3 spec"): error-reason pin table; `env.api_key_unused` AC (now reversed by this spec); missing tests for env-profiles AC-10, AC-11, AC-16, AC-18; typed reason for a failed dry-run credentials check (T4-1). Default now: resolve in this feature's tasks; T4-1 no longer applies (credential store retired, ADR-0001). — owner: CLI lead, due: before sdd:tasks login
