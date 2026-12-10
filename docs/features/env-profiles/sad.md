---
status: Draft
owner: "XME CLI lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-12-10"
feature_size: "S"
target_surfaces: [cli]  # filled in §4 — subset of: backend-service | web-frontend | mobile-app | desktop-app | cli | worker | library-sdk. Read (never re-derived) by api/sequences/tasks/plan-tests/review → _shared/surfaces.md
---

# Software Architecture Document — env-profiles

> **Spec:** [spec.md](./spec.md) · **Glossary:** [CONTEXT](../../../CONTEXT.md) · **Architecture map:** [architecture-map.md](../../architecture-map.md)

## 1. Introduction and goals

**Intent.** Give every xme command one predictable way to know which XME environment it targets. Engineers manage saved profiles (name + gateway address) in `~/.xme-cli/` and keep a current one. AI agents and CI pipelines target an environment ad hoc with an address and API key from flags or environment variables, leaving nothing on disk. Later command groups (login, tenants) consume one shared resolution instead of re-implementing it.

**Top-3 quality goals (1-liners; full scenarios in §10):**

1. **Determinism:** the same inputs always resolve to the same environment, by the documented precedence, with no silent fallback.
2. **Format stability:** the saved-profile file and the resolution contract survive steps 3-5 without a breaking change and are never corrupted.
3. **Low overhead:** resolution adds ≤ 20 ms p95 per command; profile commands finish in ≤ 100 ms p95 with no network.

**Stakeholders.**

| Role | Interest | Sign-off owner? |
|---|---|---|
| Engineer | Manages saved profiles, reads the target diagnostic | No |
| AI agent | Deterministic precedence, resolved-environment check in machine-readable form | No |
| CI pipeline | Ad-hoc environment from flags/env vars, no files, reliable exit codes | No |
| Engineer building later command groups | One resolver to consume; credential contract for step 3 | No |
| Security Lead | Credential-to-environment binding, API key handling, plain-http acceptance | Yes (security review, spec §6.1) |
| Tech Lead | SAD approval | Yes |

<!-- Decision overrides (¶4) — populated by the critic resolution loop, empty otherwise. -->

## 2. Constraints

**Technical.**
- Go 1.27, module `github.com/xme-digital/xme-cli` → root [ADR-0001](../../adr/0001-use-go-and-cobra.md)
- Cobra for commands; charmbracelet/huh for `--interactive` prompts only; YAML for the profile file (root [ADR-0004](../../adr/0004-profiles-file-and-os-keychain.md), format part kept)
- No datastore; the only persistence is the local profile file (and, from step 3, the OS keychain)
- Layout per root [ADR-0002](../../adr/0002-internal-package-layout.md): one options struct + one `run<Cmd>(deps, opts)` per command, dependencies through `Deps`, no package globals

**Organisational.**
- Size S, roadmap step 2, on the critical path to steps 3-5; no hard deadline
- One team (CLI lead + contributors)

**Conventions.**
- [CLAUDE.md](../../../CLAUDE.md): typed errors and exit codes (`clierr`), `--output table|json`, data on stdout, diagnostics on stderr, destructive commands with confirmation / `--yes` / `--dry-run`, testscript end-to-end tests, golangci-lint v2
- Saved-profile location and env/flag contract change per [ADR-0003](./adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md); CLAUDE.md "Local state" must be updated in the same change

**Regulatory / external.**
- No personal data. Gateway addresses are internal; API keys are confidential, never stored or printed (spec §6.1)
- Security review required (spec §6.1)

## 3. Context and scope

xme runs on engineer laptops, in agent sandboxes and on CI runners. This feature adds no network calls: it decides which XME gateway later commands will call and with which identity. The trust boundary is the local machine: the profile file and environment variables are trusted input but validated (address rules, format version).

<!-- brownfield: skeleton only (7e26428): root command with global flags incl. a no-op --profile, empty internal/config and internal/auth packages, clierr exit codes, testscript harness. architecture-map.md is stale (greenfield-bootstrap mode, reflects c87e8a9) — run /sdd:survey to refresh. -->

**External systems (in / out):**

| Actor or system | Type | Interaction |
|---|---|---|
| Engineer | Person | Adds, lists, shows, switches, removes saved profiles; runs commands against them |
| AI agent | Person (automated) | Chooses environment per command; queries the resolved environment |
| CI pipeline | Person (automated) | Runs commands with address + API key from env vars |
| Local profile file `~/.xme-cli/config.yaml` | Local store | Read when a saved profile is needed; written by profile commands |
| Process environment | Local input | `XME_PROFILE`, `XME_BASE_URL`, `XME_API_KEY` |
| XME environment gateway | System (internal) | Not called by this feature; target of later commands |

**C4 Context (L1):**

```mermaid
C4Context
    title env-profiles — System Context

    Person(engineer, "Engineer", "Manages saved profiles, runs commands by hand")
    Person(agent, "AI agent", "Runs commands flags-only, checks the resolved environment")
    Person(ci, "CI pipeline", "Runs commands with address and API key from env vars")
    System(xme, "xme CLI", "Resolves the target environment for every command")
    System_Ext(gateway, "XME environment gateway", "dev / stage / prod gateways called by later commands")

    Rel(engineer, xme, "manages profiles, runs commands", "terminal")
    Rel(agent, xme, "runs commands, queries resolved environment", "shell, JSON")
    Rel(ci, xme, "runs commands", "shell, env vars")
    Rel(xme, gateway, "targets resolved address (later steps)", "HTTPS or HTTP")
```

Summary: three roles drive the CLI; the only external system is the environment gateway, which this feature targets but does not call.

## 4. Solution strategy

**Target surface:** `cli` only. The feature is a console application concern (commands, flags, env vars, exit codes); no service, UI or worker is introduced. Single surface, so no surface ADR.

**Top strategic choices:**

1. **One lazy resolver, injected through `Deps`** — root builds a resolver from global flags and env vars; environment-targeting commands call it once. The profile file is opened only if resolution falls through to a saved profile, which keeps CI ad-hoc runs independent of stray files (spec AC-05, AC-11) and gives later command groups one entry point (AC-18). → [ADR-0001](./adr/0001-resolve-environment-lazily-through-an-injected-resolver.md)
2. **Saved profiles in `~/.xme-cli/config.yaml`, flag-first precedence** — one versioned YAML file in a home dot-folder on every OS; precedence `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current profile; ad-hoc profiles carry an API key in memory only. Supersedes the location and "env vars always win" parts of root ADR-0004. → [ADR-0003](./adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md)
3. **Credential contract owned by config, implemented by auth** — `config` defines the environment `Identity` and a `CredentialStore` interface (`Has`, `Discard`); profile remove calls it in the same operation; step 2 wires a no-op, step 3 the keychain store. Determinism and the binding rule are testable now. → [ADR-0002](./adr/0002-define-credential-store-contract-in-config-with-no-op-until-login.md)

## 5. Building block view

Layering follows root ADR-0002: Cobra commands in `internal/cli/<group>/` (ports), domain + persistence in `internal/config/` (app + infra), rendering in `internal/output/`. `config` imports nothing from `cli`, `auth` or `api`; `auth` (step 3) will import `config` for `Identity`.

**Internal decomposition:**

```
internal/
├── config/
│   ├── profile.go      Profile, name rules (ASCII, 1-64, case-insensitive match), address normalization
│   ├── file.go         versioned YAML load/save, atomic replace, upgrade-on-write, lazy open
│   ├── store.go        ProfileStore: Add, List, Get, SetCurrent, Remove (calls CredentialStore.Discard)
│   ├── resolve.go      Sources (flags + env), Resolver.Resolve() -> Environment, precedence
│   └── identity.go     Identity {Kind: saved|ad-hoc, Name, Address}, CredentialStore {Has, Discard}, NoopCredentialStore
├── cli/
│   ├── root.go         + --base-url, --api-key persistent flags; builds Resolver + ProfileStore into Deps
│   ├── envtarget.go    ResolveTarget(deps) helper: Resolve + table-mode diagnostic line
│   └── profile/        add | list | show | use (switch) | remove | resolve
└── output/
    └── target.go       diagnostic line renderer (profile/ad-hoc · address · source, http warning)
```

**C4 Container (L2):**

```mermaid
C4Container
    title env-profiles — Containers

    Person(engineer, "Engineer")
    Person(automation, "AI agent / CI pipeline")

    Container_Boundary(host, "User machine") {
        Container(cli, "xme CLI", "Go, Cobra, single binary", "Command layer plus the profile and resolution core (internal/config)")
        ContainerDb(file, "Saved profiles", "YAML file ~/.xme-cli/config.yaml", "Versioned profiles and current pointer, non-secret")
    }

    System_Ext(gateway, "XME environment gateway", "Target of later commands")

    Rel(engineer, cli, "runs profile and other commands", "terminal")
    Rel(automation, cli, "runs commands with flags and env vars", "shell")
    Rel(cli, file, "reads lazily, writes atomically", "filesystem")
    Rel(cli, gateway, "later steps call the resolved address", "HTTPS or HTTP")
```

Summary: one `xme CLI` container (the single `cli` surface) holds the command layer and the core package; the YAML file is the only store. The package split (command layer, `internal/config` resolver / profile store / credential contract) is component-level and shown in the decomposition above; §6 flows use those component names inside the `xme CLI` container.

## 6. Runtime view

**Critical flow 1: resolve the target for an environment-targeting command**

```mermaid
sequenceDiagram
    actor Caller as Engineer / AI agent / CI pipeline
    participant CLI as xme CLI: command layer
    participant Resolver as xme CLI: resolver
    participant File as Saved profiles
    Caller->>CLI: runs a command (flags, env vars)
    CLI->>Resolver: resolve target
    alt profile flag set
        Resolver->>File: load profile by name
        File-->>Resolver: profile or missing
    else address flag or address variable set
        Resolver->>Resolver: validate address, require API key, build ad-hoc environment
    else profile variable or current profile
        Resolver->>File: load profile by name or current pointer
        File-->>Resolver: profile or missing
    end
    alt resolved
        Resolver-->>CLI: environment (identity, address, source)
        CLI-->>Caller: table mode: diagnostic line on stderr, then command output
    else file unreadable, malformed or newer format
        Resolver-->>CLI: file error naming file and problem
        CLI-->>Caller: error on stderr, exit 1, file untouched
    else nothing selected / invalid / missing
        Resolver-->>CLI: usage or not-found error naming the source
        CLI-->>Caller: error on stderr, exit 2 or 4
    end
```

**Critical flow 2: remove a saved profile**

```mermaid
sequenceDiagram
    actor Engineer
    participant CLI as xme CLI: command layer
    participant Store as xme CLI: profile store
    participant Creds as xme CLI: credential store (no-op until step 3)
    participant File as Saved profiles
    Engineer->>CLI: remove profile (confirmation, --yes or --dry-run)
    CLI->>Store: remove name
    Store->>File: load, check profile exists
    alt dry run
        Store->>Creds: has credentials for identity?
        Creds-->>Store: yes or no
        Store-->>CLI: profile and credentials that would be removed
    else confirmed
        Store->>File: write without profile, clear current if it was current
        Store->>Creds: discard credentials for identity
        alt discard failed
            Creds-->>Store: error
            Store-->>CLI: removed, credentials left behind
            CLI-->>Engineer: warning, exit 1
        else ok
            Store-->>CLI: removed
            CLI-->>Engineer: confirmation
        end
    end
```

### Flow 3: add a saved profile (US-01)

```mermaid
sequenceDiagram
    actor Engineer
    participant Client as <client>
    participant Service as <service>
    participant Store as <data-store>
    Note over Engineer,Store: Precondition: profile file may be absent, current-format or older-format
    Engineer->>Client: add profile with name and address
    alt name or address missing, not interactive
        Client-->>Engineer: usage error listing what is missing
    else name or address missing, interactive
        Client->>Engineer: prompt for missing values
        Engineer-->>Client: values
    end
    Client->>Service: add profile
    Service->>Service: validate name rules and address rules, normalize address
    alt invalid name or address
        Service-->>Client: rejection naming the wrong value and the required form
        Client-->>Engineer: usage error, nothing saved
    else valid
        Service->>Store: load profiles (absent file means none)
        Store-->>Service: profiles and format version
        alt name already exists, any letter case
            Service-->>Client: conflict, names are unique regardless of case
            Client-->>Engineer: conflict error, existing profile unchanged
        else new name
            Note over Service,Store: persists profile (and current pointer if none), atomic replace, current format
            Service->>Store: write profiles
            Service-->>Client: added, became current or not, format upgraded or not
            Client-->>Engineer: confirmation, upgrade notice if upgraded, unencrypted warning if http
        end
    end
    Note over Engineer,Store: Postcondition: profile saved once, file valid, in current format
```

Summary: the Engineer adds a profile. Missing input fails as a usage error, or prompts under interactive mode. The name and address are validated and the address normalized. A duplicate name in any letter case is a conflict. Otherwise the profile is saved atomically, becoming current if there was none. An older file is upgraded with a notice, and an http address triggers the unencrypted warning.

### Flow 4: list and show saved profiles (US-02)

```mermaid
sequenceDiagram
    actor Engineer
    participant Client as <client>
    participant Service as <service>
    participant Store as <data-store>
    Engineer->>Client: list profiles, or show one profile by name
    Client->>Service: read profiles
    Service->>Store: load profiles
    alt file unreadable, malformed or newer format
        Store-->>Service: file problem
        Service-->>Client: error naming file and problem
        Client-->>Engineer: error, file untouched
    else loaded or absent
        Store-->>Service: profiles and current pointer (none if absent)
        alt show, name not found
            Service-->>Client: not found
            Client-->>Engineer: not found naming the profile
        else list or show found
            Service-->>Client: names, addresses, current marker
            Client-->>Engineer: table or machine-readable output
        end
    end
```

Summary: list and show read the file only. A broken or newer-format file is reported and left untouched. An absent file means no profiles. Showing an unknown name is not found. Otherwise names, addresses and the current marker are printed in the chosen format.

### Flow 5: switch the current profile (US-03)

```mermaid
sequenceDiagram
    actor Engineer
    participant Client as <client>
    participant Service as <service>
    participant Store as <data-store>
    Engineer->>Client: switch to profile by name
    Client->>Service: set current profile
    Service->>Store: load profiles
    Store-->>Service: profiles
    alt name not found
        Service-->>Client: not found with existing names
        Client-->>Engineer: refusal, current profile unchanged, list of names
    else found
        Note over Service,Store: persists current pointer, atomic replace
        Service->>Store: write current pointer
        Service-->>Client: switched
        alt a higher-priority source is active (profile flag, address flag or variable, profile variable)
            Client-->>Engineer: confirmation plus warning naming the overriding source
        else no override
            Client-->>Engineer: confirmation
        end
    end
```

Summary: switching to an unknown name is refused and the current profile stays unchanged. A known name is saved as current. If a flag or environment variable would still override it, the Engineer is warned and the source is named.

### Flow 6: ad-hoc run with an API key (US-05)

```mermaid
sequenceDiagram
    actor CI as CI pipeline
    participant Client as <client>
    participant Service as <service>
    participant Target as <external-system>
    Note over CI,Target: Precondition: address and API key given by flag or environment variable, no profile flag
    CI->>Client: run a command
    Client->>Service: resolve target
    Service->>Service: take address from address flag, else address variable; validate and normalize
    alt address invalid or API key missing
        Service-->>Client: usage error naming the problem, the source and the ways to pass a key
        Client-->>CI: error, exit code for usage
    else valid
        Service-->>Client: ad-hoc environment (identity ad-hoc plus address, key in memory)
        Note over Service: profile file never opened, nothing written, key never printed
        Client->>Target: later steps call the address with the key
        Client-->>CI: command output, no extra diagnostic in machine-readable mode
    end
```

Summary: with an address and API key from flags or environment variables, resolution builds an ad-hoc environment in memory. It never opens or writes the profile file and never prints the key. An invalid address or a missing key fails as a usage error naming the source.

### Flow 7: query the resolved environment (US-06)

```mermaid
sequenceDiagram
    actor Agent as AI agent
    participant Client as <client>
    participant Service as <service>
    participant Store as <data-store>
    Agent->>Client: profile resolve, machine-readable output
    Client->>Service: resolve target (same rules as every command)
    opt resolution falls through to a saved profile
        Service->>Store: load profile
        Store-->>Service: profile or missing
    end
    alt resolved
        Service-->>Client: identity (saved name or ad-hoc), normalized address, winning source
        Client-->>Agent: name or ad-hoc, address, source; no API key; no call to the environment
    else resolution fails
        Service-->>Client: same error as any other command
        Client-->>Agent: same error and exit code a real command would return
    end
```

Summary: the agent asks what the next command would target. The same resolver runs, reading the file only if a saved profile is needed. It returns the name (or ad-hoc), the normalized address and the winning source, which together form the identity credentials bind to. It never calls the environment or shows a key. On failure it returns exactly the error a real command would.

### Coverage

| User story | Flows |
|---|---|
| US-01 | Flow 3 |
| US-02 | Flow 4 |
| US-03 | Flow 5 |
| US-04 | Flow 2 |
| US-05 | Flow 6, Flow 1 |
| US-06 | Flow 1, Flow 7 |
| US-07 | Flow 1 (diagnostic line) |
| US-08 | Flow 1 (shared resolver) |

| AC | Shown in |
|---|---|
| AC-01, AC-01b, AC-02, AC-02b, AC-02c, AC-03, AC-05b | Flow 3 |
| AC-04, AC-04b, AC-05 | Flow 4 (AC-05 also Flow 1 file-error branch) |
| AC-06, AC-07 | Flow 5 |
| AC-08, AC-09, AC-10 | Flow 2 |
| AC-11, AC-11b | Flow 6 |
| AC-12, AC-13, AC-14, AC-17 | Flow 1 |
| AC-15, AC-16 | Flow 7 (AC-16 identity also in Flow 1 result) |
| AC-18 | Non-runtime: architectural rule (ADR-0001, single resolver), verified in review; Flow 1 is the shared path |

**Flags for design:** flows 3-7 use the generic participants (`<client>` = command layer, `<service>` = resolver / profile store, `<data-store>` = saved profiles file, `<external-system>` = XME environment gateway). No new participants, no new ADR-worthy decisions.

## 7. Deployment view

<!-- N/A: reuses existing deployment unit, no infra change. The CLI ships as the existing GoReleaser binaries; this feature adds a per-user file under ~/.xme-cli/ created on first profile add. -->

## 8. Crosscutting concepts

| Concept | Convention | Where defined |
|---|---|---|
| Errors and exit codes | `clierr`: invalid input / nothing selected / missing API key / remove without confirmation in flags-only mode → Usage (2); named profile missing → NotFound (4); duplicate name incl. case-insensitive collision → Conflict (5); unreadable/malformed/newer-format file → general (1) naming file and problem; credential discard failure after remove → general (1) with warning | CLAUDE.md, here |
| Output | Data on stdout (`table`/`json`); target diagnostic and http warning on stderr in table mode only; nothing extra in JSON mode | spec AC-17, here |
| Input modes | One options struct per profile command; `--interactive` fills missing name/address via prompts; `remove` needs confirmation / `--yes`, supports `--dry-run` | root ADR-0002, CLAUDE.md |
| Secrets | API key held in memory only, never written, never logged or printed; `--api-key` help text recommends `XME_API_KEY` | spec §6.1 |
| Address normalization | Parse; allow http/https, host, optional port and path; reject userinfo, query, fragment; lowercase scheme and host, drop default port and trailing slash | spec AC-02, AC-02c |
| Profile names | `[A-Za-z0-9_-]{1,64}`, stored as typed, matched case-insensitively | spec AC-02, AC-03 |
| File writes | Write temp file in `~/.xme-cli/`, fsync, rename over target; folder `0700`, file `0600`; no lock (lost entries under parallel writes accepted, spec §1) | here |
| Format versioning | `version` field; unknown newer version refused read-only; older version read as-is, upgraded on the next CLI write with a one-line notice | spec AC-05, AC-05b |
| Home directory | `os.UserHomeDir()` passed through `Deps` so tests point it at a temp dir | root ADR-0002 |
| Logging / observability | None beyond stderr diagnostics (CLI has no telemetry) | — |
| Internationalisation | N/A, English only | — |

## 9. Architecture decisions

| # | Title | Status | Section |
|---|---|---|---|
| 0001 | Resolve the environment lazily through an injected resolver | Accepted | §4 |
| 0002 | Define the credential-store contract in config, with a no-op until login | Accepted | §4 |
| 0003 | Store saved profiles in a home dot-folder with flag-first precedence | Accepted | §4 |

ADR files live under `docs/features/env-profiles/adr/NNNN-<title>.md`. ADR-0003 supersedes in part root [ADR-0004](../../adr/0004-profiles-file-and-os-keychain.md).

## 10. Quality requirements

**QG-1. Determinism**
- **When:** an AI agent runs a command with any combination of profile flag, address flag, address variable, profile variable and current profile
- **Then:** the target follows the order profile flag → address flag → address variable → profile variable → current profile; only the winning source is checked; a missing named profile fails as not found with no fallback
- **How verify:** table-driven resolver unit test over all 32 source combinations plus testscript cases for exit codes 2 and 4

**QG-2. Format stability and integrity**
- **When:** 5 parallel add/switch/remove operations (in-process) run against one profile file, and every released format fixture is loaded
- **Then:** 0 corrupted or partly written profile files across 5 parallel add/switch/remove operations (in-process) (lost entries accepted); 100% of per-format fixture files load with 0 errors in every v1.x CLI release
- **How verify:** concurrency test in CI; fixture tests in CI with one fixture per released format version

**QG-3. Low overhead**
- **When:** any command resolves its environment; any profile command runs
- **Then:** environment resolution overhead p95 ≤ 20 ms per command; profile command latency p95 (add/list/show/switch/remove) ≤ 100 ms, no network; 100% of the profile test suite passes on 3 OS/arch targets (macOS arm64, Linux amd64, Linux arm64)
- **How verify:** Go benchmark for `Resolve` in CI; end-to-end test timing in CI; CI matrix

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| API key: XME issues long-lived API keys and the gateway accepts them in a request header (CLI lead, design); exact header name and scheme not yet recorded | Low | Resolver carries the key in memory; header name fixed when the first API-calling command is built, due before the step 4 spec | CLI lead |
| Plain-http profiles send tokens, API keys and the login password unencrypted | Medium | Warning on add and on every table-mode command; security review (spec §6.1), due before sdd:review | Security Lead |
| Lost profile entries when parallel writes race (accepted, no lock) | Low | Atomic replace keeps the file valid; documented; revisit if reported (no due, accepted debt) | CLI lead |
| A stale `XME_BASE_URL` silently overrides `XME_PROFILE` and the current profile | Medium | Diagnostic line names the source; `switch` warns on active overrides; `profile resolve` for agents | CLI lead |
| CLAUDE.md and architecture-map still describe the OS config dir and "env vars always win" (root ADR-0004 already marked superseded in part) | Medium | Update CLAUDE.md in the implementation change; refresh the map with `/sdd:survey`; due before sdd:review | CLI lead |
| Service/auth paths may not derive from one gateway address (roadmap D4) | Medium | Format leaves room for optional overrides (additive); due before the step 3 spec | CLI lead |
| architecture-map.md is stale (greenfield mode) | Low | Run `/sdd:survey`; due before sdd:review | CLI lead |
| Open architectural decision: how `XME_TOKEN`, `XME_CLIENT_ID`, `XME_CLIENT_SECRET` fit precedence and identity binding | Open question | Resolve before the step 3 spec; an env-supplied token is bound to no identity today (spec AC-16) | CLI lead |
| Open architectural decision: production guard for destructive commands | Open question | Resolve before the step 5 spec; v1 relies on visibility | CLI lead |
| Open architectural decision: rename / change-address commands | Open question | Resolve before sdd:tasks; default remove and re-add | CLI lead |

**Accepted debt (acceptable in v1, plan to fix later):**
- No file lock: integrity guaranteed, lost updates under parallel writes are not.
- No telemetry: KPIs measured by tests and incident reports only.

## 12. Glossary

| Term | Meaning |
|---|---|
| `profile resolve` | Command reporting the environment the next command would target (name or ad-hoc, address, source); NOT the current profile |
| Profile | Named local entry pointing at one environment's gateway base URL (CONTEXT) |
| Saved profile | A profile stored in `~/.xme-cli/config.yaml` |
| Ad-hoc profile | A profile built in memory for one command from an address flag or variable, never saved (CONTEXT) |
| Current profile | Profile used when no flag or variable selects one (CONTEXT) |
| API key | Long-lived XME secret authenticating ad-hoc calls; never stored (CONTEXT) |
| Environment | One XME deployment reached through its gateway (CONTEXT) |
| Identity | The (kind, name, normalized address) that stored credentials are bound to |
| Source | Which input chose the environment: profile flag, address flag, address variable, profile variable, current profile |
| Resolver | The single component that turns sources into an environment |
