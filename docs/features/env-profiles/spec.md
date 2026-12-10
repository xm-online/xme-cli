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

Committed approach: a profile is a named entry pointing at one environment's gateway base URL. People manage profiles through CLI commands and keep a stored current profile. A per-command flag, a base-URL environment variable and a profile environment variable override it, in that order. Every table-mode command shows which profile and address it used; in machine-readable mode the resolved environment is available on request. The profile file carries a format version from day one. Stored credentials are bound to the profile and address they were obtained for. Grounding: none of the comparable cloud and dev-tool CLIs reviewed reports the target environment per command, and at least one needed a config format migration after the fact. The sharpest failure mode found was a credential obtained for one environment being sent to another.

- Decision: http and https addresses are both valid; http is warned about, not blocked (user decision in Socratic review).
- Decision: base-URL environment variable ranks below the explicit profile flag and above the profile environment variable (user choice over making the conflict an error).

## 2. Goals

- Any role can point any command at the intended XME environment in a predictable, documented way.
- Automation (AI agents, CI pipelines) targets an environment with environment variables alone, no local setup.
- Later steps (login, tenant commands) build on profiles without changing the profile format or selection rules.

## 3. Non-goals

- Production guard (protected profiles with extra confirmation): deferred; v1 relies on making the target environment visible, the format leaves room to add it.
- Per-service address overrides inside a profile: XME deployments expose one gateway; optional overrides can be added later without breaking the format.
- Storing credentials in the profile: credentials are step 3 and live apart from profiles (ADR-0004).
- Profile rename or address edit commands: users remove and re-add or edit the file; revisit on demand.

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
**As a** CI pipeline **I want** to name an environment address through environment variables alone **so that** a job runs on a clean runner with no setup step.

### US-06: Choose the environment per command, deterministically
**As an** AI agent **I want** a documented precedence between flag, environment variables and the current profile, and to check the resolved environment before acting **so that** I never act on an environment I did not intend.

### US-07: See where a command ran
**As an** Engineer **I want** each command to tell me which profile and address it used **so that** I notice a wrong environment immediately.

### US-08: Build later commands on one resolution
**As an** Engineer building a later command group **I want** one shared way to obtain the resolved environment **so that** new commands need no environment logic of their own and the profile format stays unchanged.

## 5. Acceptance criteria

### AC-01 (US-01) — happy path
**Given** an Engineer with no profile named "dev"
**When** the Engineer adds profile "dev" with a valid gateway address
**Then** the system records the profile, confirms it, and makes it the current profile if no current profile existed

### AC-02 (US-01) — error
**Given** an Engineer adding a profile
**When** the address is not an absolute http or https web address, or contains embedded credentials, or the name contains characters other than letters, digits, dash and underscore
**Then** the system rejects it, records nothing, and tells the Engineer which value is wrong and what form it must take

### AC-02b (US-01) — happy path
**Given** an Engineer adding a profile
**When** the address is a valid http (not https) address
**Then** the system records the profile and warns the Engineer that credentials sent to this environment travel unencrypted

### AC-03 (US-01) — domain invariant
**Given** a profile named "dev" already exists
**When** the Engineer adds another profile named "dev"
**Then** the system blocks it, leaves the existing profile unchanged, and explains that profile names are unique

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
**When** any role runs a command that needs profiles
**Then** the system stops, names the file and the problem, and does not modify the file

### AC-06 (US-03) — happy path
**Given** profiles "dev" and "stage" exist and "dev" is current
**When** the Engineer switches to "stage"
**Then** the system confirms, and later commands that name no profile target "stage"

### AC-07 (US-03) — error
**Given** no profile named "qa" exists
**When** the Engineer switches to "qa"
**Then** the system refuses, keeps the current profile unchanged, and lists the existing profile names

### AC-08 (US-04) — happy path
**Given** profile "old" exists
**When** the Engineer removes it, confirming interactively or passing the explicit confirmation flag
**Then** the system removes the profile and confirms; with the dry-run flag it only reports what would be removed and changes nothing; without confirmation in flags-only mode it refuses and explains the confirmation flag

### AC-09 (US-04) — domain invariant
**Given** "dev" is the current profile
**When** the Engineer removes "dev"
**Then** the system removes it, clears the current profile, and tells the Engineer that commands now need a profile named explicitly until another one is chosen

### AC-10 (US-04) — cross-context
**Given** a profile "old" exists
**When** the Engineer removes it or its address changes
**Then** every part of the CLI that keeps data tied to that profile (such as stored credentials from login) is told, so that data is discarded and re-adding a profile with the same name starts clean; login (step 3) must honour this

### AC-11 (US-05) — happy path
**Given** a CI pipeline on a runner with no profile file, with the base-URL environment variable set
**When** it runs a command naming no profile
**Then** the command targets that address and no profile file is created

### AC-12 (US-05) — error
**Given** no profile flag, no base-URL variable, no profile variable and no current profile
**When** any role runs a command that needs an environment
**Then** the system fails as a usage error and explains the ways to choose an environment

### AC-13 (US-06) — happy path
**Given** a current profile, a profile variable, a base-URL variable and a profile flag that each point at different environments
**When** an AI agent runs a command, removing one source at a time
**Then** the command targets, in order of priority: the profile flag, then the base-URL variable, then the profile variable, then the current profile

### AC-14 (US-06) — error
**Given** the profile flag or profile variable names a profile that does not exist
**When** an AI agent runs a command
**Then** the system fails as not found, names the missing profile and its source, and does not fall back to another environment

### AC-15 (US-06) — happy path
**Given** any combination of selection sources
**When** an AI agent asks which environment is resolved, in machine-readable format
**Then** the system reports the profile name (or none), the address and which source chose it, without calling the environment

### AC-16 (US-06) — authorization
**Given** any command that targets an environment
**When** the environment is resolved
**Then** the result always carries the identity that credentials must be bound to: the profile name plus its address, or "from environment variable" plus the address; an address from the base-URL variable never carries a profile identity, so credentials stored for a profile can never be presented to it; login (step 3) must bind credentials to this identity

### AC-17 (US-07) — happy path
**Given** an Engineer runs any environment-targeting command in table format
**When** the command runs
**Then** a diagnostic line names the profile (or "from environment variable") and the address, separate from the data; in machine-readable format the data output is unchanged and no extra diagnostic appears

### AC-18 (US-08) — cross-context
**Given** a later command group (login, tenants) runs
**When** it needs an environment
**Then** it receives the environment resolved by these rules and no command group resolves environments on its own

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Environment resolution overhead p95 | ≤ 20 ms per command | benchmark test in CI |
| Profile command latency p95 (add/list/switch/remove) | ≤ 100 ms, no network | end-to-end test timing in CI |
| Concurrent safety | 0 corrupted or lost profile files across 50 parallel add/switch invocations | concurrency test in CI |
| Format compatibility | 100% of per-format fixture files load with 0 errors in every v1.x release | fixture tests in CI |
| Platform coverage | 100% of the profile test suite passes on 6 OS/arch targets (macOS, Linux, Windows × amd64, arm64) | CI matrix |

## 6.1 Security / privacy

- **Data classification:** internal: environment names and gateway addresses reveal internal infrastructure.
- **Personal data touched:** none.
- **AuthZ/AuthN impact:** no new permission checks; adds the rule that stored credentials are valid only for the profile name and address they were obtained for.
- **Abuse cases:**
  - Credential sent to the wrong environment (address edited, profile re-added, base-URL override): never presented; treated as not logged in.
  - Unencrypted or mistyped address: only absolute http/https addresses without embedded credentials are accepted; http is allowed by product decision and warned about, because tokens (and the step 3 login password) would travel unencrypted.
  - Wrong environment from stale shell state: every table-mode command names its target; agents can check the resolved environment first.
  - Hand-edited or foreign-version file: refused with an explanation, never silently rewritten.
- **Security review:** Required: introduces the credential-to-environment binding that step 3 builds on, and accepts plain-http environments.

## 7. Metrics / KPIs

- **Profile format or selection-rule changes required by steps 3-5** — baseline: 0, target: 0 breaking changes by the time step 5 ships.
- **Time to configure dev, stage and prod using only CLI commands** — baseline: not possible today, target: ≤ 5 minutes for an engineer new to the CLI, measured once with 2 engineers before step 4 ships.
- **Commands run against an unintended environment** — baseline: 0 (no usage yet), target: 0 reported incidents in the first 3 months after step 5 ships.

## 8. Open questions

- [ ] Can service and auth paths always be derived from one gateway address (roadmap D4)? Default now: yes, one address. — owner: CLI lead, due: before the step 3 (login) spec
- [ ] Should a production guard (protected profile) ship with suspend? Default now: no, visibility only. — owner: CLI lead, due: before the step 5 spec
- [ ] Should rename / change-address commands exist? Default now: no, remove and re-add. — owner: CLI lead, due: before sdd:tasks
- [ ] ADR-0004 says env vars always win and lists no base-URL variable; amend it for the flag-first precedence and the new base-URL variable? Default now: amend in design. — owner: CLI lead, due: before sdd:design
