---
status: Draft
owner: "XME CLI lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-12-10"
feature_size: "S"
---

# Spec — env-profiles

> **Glossary:** [CONTEXT](../../../CONTEXT.md)
> **Reference module / docs / channels used:** None, only the interview + CONTEXT + roadmap step 2 + ADR-0004 + architecture map.

## 1. Context

Engineers, AI agents and CI pipelines need to run xme against several XME environments (dev, stage, prod). Today the CLI has a profile flag that does nothing: there is no way to name an environment, point the CLI at its gateway, or tell which environment a command targeted. Every later command (login, tenant list, suspend, create) needs a resolved environment first.

There is no external trigger. Roadmap step 2 sits on the critical path: per-profile login (step 3) and every tenant command (steps 4-6) build on it, so its format and selection rules must hold without change through those steps.

Committed approach: a profile is a named entry pointing at one environment's gateway base URL. Saved profiles live in the `.xme-cli` folder in the user's home directory; people and agents manage them through CLI commands and keep a stored current profile. An ad-hoc profile is built in memory for one command when the address comes from a flag or environment variable; it is never saved and requires an API key. Selection order: profile flag, address flag, address environment variable, profile environment variable, current profile. Every table-mode command shows which profile, address and source it used; in machine-readable mode the resolved environment is available on request. The profile file carries a format version from day one, and valid hand edits are supported. Stored credentials are bound to the profile and address they were obtained for. Grounding: none of the comparable cloud and dev-tool CLIs reviewed reports the target environment per command, and at least one needed a config format migration after the fact. The sharpest failure mode found was a credential obtained for one environment being sent to another.

- Decision: http and https addresses are both valid; http is warned about, not blocked (user decision in Socratic review).
- Decision: the profile flag beats the address flag; the address environment variable ranks below both flags and above the profile environment variable (user choice over making conflicts an error).
- Decision: saved profiles live in `~/.xme-cli/` on every OS, replacing the OS config directory in ADR-0004 (clarify).
- Decision: ad-hoc profiles authenticate with an API key passed by environment variable or flag; saved profiles authenticate through login (step 3) (clarify).
- Decision: concurrent writes guarantee file integrity only; a rare lost entry under parallel writes is accepted (clarify).

## 2. Goals

- Any role can point any command at the intended XME environment in a predictable, documented way.
- Automation (AI agents, CI pipelines) targets an environment with flags or environment variables alone, no local setup.
- Later steps (login, tenant commands) build on profiles without changing the profile format or selection rules.

## 3. Non-goals

- Production guard (protected profiles with extra confirmation): deferred; v1 relies on making the target environment visible, the format leaves room to add it.
- Per-service address overrides inside a profile: XME deployments expose one gateway; optional overrides can be added later without breaking the format.
- Storing credentials in the profile: login credentials are step 3 and live apart from profiles (ADR-0004); API keys are never stored.
- Using API keys with saved profiles: saved profiles authenticate through login only.
- Profile rename or address edit commands: users remove and re-add or edit the file by hand; revisit on demand.

## 4. User stories

### US-01: Add an environment profile
**As an** Engineer **I want** to add a named profile with its environment's gateway address **so that** I can target that environment by name.

### US-02: See profiles and the current one
**As an** Engineer **I want** to list and inspect profiles and see which one is current **so that** I know where my commands will go.

### US-03: Switch the current profile
**As an** Engineer **I want** to switch the current profile **so that** commands without an explicit profile target the environment I am working on.

### US-04: Remove a profile
**As an** Engineer **I want** to remove a profile I no longer need, safely **so that** stale environments and their stored credentials do not linger.

### US-05: Target an environment with no local setup
**As a** CI pipeline **I want** to give an environment address and API key through flags or environment variables alone **so that** a job runs on a clean runner with no setup step and leaves nothing behind.

### US-06: Choose the environment per command, deterministically
**As an** AI agent **I want** a documented precedence between flags, environment variables and the current profile, and to check the resolved environment before acting **so that** I never act on an environment I did not intend.

### US-07: See where a command ran
**As an** Engineer **I want** each table-mode command to tell me which profile, address and source it used **so that** I notice a wrong environment immediately.

### US-08: Build later commands on one resolution
**As an** Engineer building a later command group **I want** one shared way to obtain the resolved environment **so that** new commands need no environment logic of their own and the profile format stays unchanged.

## 5. Acceptance criteria

### AC-01 (US-01) — happy path
**Given** an Engineer with no profile named "dev"
**When** the Engineer adds profile "dev" with a valid gateway address
**Then** the system saves the profile, confirms it, and makes it the current profile if no current profile existed

### AC-01b (US-01) — error
**Given** an Engineer adding a profile without a name or without an address
**When** the command runs without interactive mode
**Then** the system fails as a usage error listing what is missing; in interactive mode it asks for the missing values, validates them the same way, and then adds the profile

### AC-02 (US-01) — error
**Given** an Engineer adding a profile
**When** the address is not an absolute http or https web address, or contains embedded credentials, a query or a fragment, or the name is not 1 to 64 characters of ASCII letters, digits, dash and underscore
**Then** the system rejects it, saves nothing, and tells the Engineer which value is wrong and what form it must take

### AC-02b (US-01) — happy path
**Given** an Engineer adding a profile
**When** the address is a valid http (not https) address
**Then** the system saves the profile and warns the Engineer that credentials sent to this environment travel unencrypted

### AC-02c (US-01) — domain invariant
**Given** two addresses that differ only in letter case of scheme or host, a default port, or a trailing slash
**When** they are saved, compared or used to bind credentials
**Then** the system treats them as the same address; an address with a different path is a different address

### AC-03 (US-01) — domain invariant
**Given** a profile named "dev" already exists
**When** the Engineer adds a profile named "dev" or "Dev"
**Then** the system blocks it, leaves the existing profile unchanged, and explains that profile names are unique regardless of letter case

### AC-04 (US-02) — happy path
**Given** profiles "dev" and "prod" exist and "dev" is current
**When** the Engineer lists profiles
**Then** the system shows each profile name and address and marks "dev" as current, in the table or machine-readable format the Engineer chose

### AC-04b (US-02) — happy path / error
**Given** profile "dev" exists and no profile "qa" exists
**When** the Engineer shows profile "dev", then profile "qa"
**Then** the system shows the name, address and whether "dev" is current; for "qa" it fails as not found and names the missing profile

### AC-05 (US-02) — error
**Given** the profile file is unreadable, malformed, or was written by a newer xme version with an unknown format version
**When** any role runs a command that reads saved profiles
**Then** the system stops, names the file and the problem, and does not modify the file; a missing folder or file means no saved profiles, not an error

### AC-05b (US-02) — domain invariant
**Given** a valid profile file in an older format version, or one edited by hand
**When** a newer xme reads it
**Then** the system uses it without changing it; the first change made through the CLI saves it in the current format and tells the user the file was upgraded

### AC-06 (US-03) — happy path
**Given** profiles "dev" and "stage" exist and "dev" is current
**When** the Engineer switches to "stage"
**Then** the system confirms, and later commands that name no profile and set no override target "stage"; if a higher-priority source is active, the system warns and names that source

### AC-07 (US-03) — error
**Given** no profile named "qa" exists
**When** the Engineer switches to "qa"
**Then** the system refuses, keeps the current profile unchanged, and lists the existing profile names

### AC-08 (US-04) — happy path
**Given** profile "old" exists
**When** the Engineer removes it, confirming interactively or passing the explicit confirmation flag
**Then** the system removes the profile and confirms; with the dry-run flag it only reports the profile and any stored credentials that would be removed and changes nothing; without confirmation in flags-only mode it refuses and explains the confirmation flag

### AC-09 (US-04) — domain invariant
**Given** "dev" is the current profile
**When** the Engineer removes "dev"
**Then** the system removes it, clears the current profile, and tells the Engineer that commands now need a profile named explicitly until another one is chosen

### AC-10 (US-04) — cross-context
**Given** credentials from login are stored for profile "old"
**When** the Engineer removes "old"
**Then** the system discards those credentials in the same operation, so re-adding a profile with the same name and address starts logged out; if discarding fails, the profile is still removed, the Engineer is warned what was left behind, and the command reports failure; login (step 3) must provide this discard

### AC-11 (US-05) — happy path
**Given** a CI pipeline on a runner with or without a profile file, with the address and an API key given by flag or environment variable
**When** it runs a command naming no profile
**Then** the command targets that address as an ad-hoc profile, does not read or create the profile file, and never saves or prints the API key

### AC-11b (US-05) — error
**Given** an address given by flag or environment variable
**When** no API key is given, or the address fails the rules of AC-02
**Then** the system fails as a usage error, names the problem and the source, and lists the ways to pass an API key

### AC-12 (US-05) — error
**Given** no profile flag, no address flag, no address variable, no profile variable and no current profile
**When** any role runs a command that needs an environment
**Then** the system fails as a usage error and explains the ways to choose an environment

### AC-13 (US-06) — happy path
**Given** a current profile, a profile variable, an address variable, an address flag and a profile flag that each point at different environments
**When** an AI agent runs a command, removing one source at a time
**Then** the command targets, in order of priority: the profile flag, then the address flag, then the address variable, then the profile variable, then the current profile; sources that lose are not checked

### AC-14 (US-06) — error
**Given** the winning source names a saved profile that does not exist (profile flag, profile variable, or a current profile removed by hand)
**When** an AI agent runs a command
**Then** the system fails as not found, names the missing profile and its source, and does not fall back to another environment

### AC-15 (US-06) — happy path
**Given** any combination of selection sources
**When** an AI agent asks which environment is resolved, in machine-readable format
**Then** the system reports the profile name (or "ad-hoc"), the address and which source chose it, without calling the environment or showing an API key; if resolution fails it fails exactly as any other command would

### AC-16 (US-06) — authorization
**Given** any command that targets an environment
**When** the environment is resolved
**Then** the result always carries the identity that credentials must be bound to: the saved profile name plus its address, or "ad-hoc" plus the address; an ad-hoc profile never carries a saved profile's identity, and a saved profile whose address was changed by hand no longer matches its stored credentials, so stored credentials are never presented to a different address; login (step 3) must bind credentials to this identity

### AC-17 (US-07) — happy path
**Given** an Engineer runs any environment-targeting command in table format
**When** the command runs
**Then** a diagnostic line names the profile (or "ad-hoc"), the address and the winning source, separate from the data, plus the unencrypted warning for an http address; in machine-readable format the data output is unchanged and no extra diagnostic appears

### AC-18 (US-08) — cross-context
**Given** a later command group (login, tenants) runs
**When** it needs an environment
**Then** it receives the environment resolved by these rules and no command group resolves environments on its own

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Environment resolution overhead p95 | ≤ 20 ms per command | benchmark test in CI |
| Profile command latency p95 (add/list/show/switch/remove) | ≤ 100 ms, no network | end-to-end test timing in CI |
| Concurrent safety | 0 corrupted or partly written profile files across 50 parallel add/switch/remove invocations (lost entries accepted) | concurrency test in CI |
| Format compatibility | 100% of per-format fixture files load with 0 errors in every v1.x CLI release | fixture tests in CI |
| Platform coverage | 100% of the profile test suite passes on 6 OS/arch targets (macOS, Linux, Windows × amd64, arm64) | CI matrix |

## 6.1 Security / privacy

- **Data classification:** internal: environment names and gateway addresses reveal internal infrastructure; API keys are confidential.
- **Personal data touched:** none.
- **AuthZ/AuthN impact:** no new permission checks; adds the rule that stored credentials are valid only for the profile name and address they were obtained for, and introduces API keys for ad-hoc profiles (never stored, never printed).
- **Abuse cases:**
  - Credential sent to the wrong environment (address edited by hand, profile re-added, ad-hoc override): never presented; treated as not logged in.
  - Unencrypted or mistyped address: only absolute http/https addresses without embedded credentials, query or fragment are accepted; http is allowed by product decision and warned about, because tokens, API keys and the step 3 login password would travel unencrypted.
  - API key leak: the key flag is visible in shell history and process lists; the help text points to the environment variable as the safe default, and the key never appears in output or diagnostics.
  - Wrong environment from stale shell state: every table-mode command names its target and source; switch warns when an override is active; agents can check the resolved environment first.
  - Malformed or newer-version file: refused with an explanation, never rewritten; valid hand edits are accepted.
- **Security review:** Required: introduces the credential-to-environment binding that step 3 builds on, API keys, and plain-http environments.

## 7. Metrics / KPIs

- **Profile format or selection-rule changes required by steps 3-5** — baseline: 0, target: 0 breaking changes by the time step 5 ships.
- **Time to configure dev, stage and prod using only CLI commands** — baseline: not possible today, target: ≤ 5 minutes for an engineer new to the CLI, measured once with 2 engineers before step 4 ships.
- **Commands run against an unintended environment** — baseline: 0 (no usage yet), target: 0 reported incidents in the first 3 months after step 5 ships.

## 8. Open questions

- [ ] Can service and auth paths always be derived from one gateway address (roadmap D4)? Default now: yes, one address. — owner: CLI lead, due: before the step 3 (login) spec
- [ ] Should a production guard (protected profile) ship with suspend? Default now: no, visibility only. — owner: CLI lead, due: before the step 5 spec
- [ ] Should rename / change-address commands exist? Default now: no, remove and re-add or edit by hand. — owner: CLI lead, due: before sdd:tasks
- [x] ADR-0004 says env vars always win, stores profiles in the OS config directory, and lists neither the address variable, the API key variable nor the address flag; amend it for flag-first precedence, `~/.xme-cli/`, `XME_BASE_URL` and `XME_API_KEY`? Resolved in design: root ADR-0004 marked superseded in part by env-profiles ADR-0003. — owner: CLI lead, due: before sdd:design
- [x] Do XME environments issue long-lived API keys, and how does the gateway accept them (header, scheme)? Resolved in design: yes, sent in a request header (exact header name due before the step 4 spec). — owner: CLI lead, due: before sdd:design
