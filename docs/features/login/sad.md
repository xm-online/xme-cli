---
status: Draft
owner: "XME CLI lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-12-11"
feature_size: "S"
target_surfaces: [cli]  # filled in §4 — subset of: backend-service | web-frontend | mobile-app | desktop-app | cli | worker | library-sdk. Read (never re-derived) by api/sequences/tasks/plan-tests/review → _shared/surfaces.md
---

# Software Architecture Document — login

> **Spec:** [spec.md](./spec.md) · **Glossary:** [CONTEXT](../../../CONTEXT.md) · **Builds on:** [env-profiles SAD](../env-profiles/sad.md)

## 1. Introduction and goals

**Intent.** Let a saved profile carry its own API key. An Engineer saves the key once, at the hidden prompt that ends interactive profile add; the key is stored in the profile entry in `~/.xme-cli/config.yaml`, bound to the profile name and normalized address it was saved for. Every environment-targeting command gets its key from one place, the environment resolver, in the order key flag > stored key > `XME_API_KEY`. AI agents and CI pipelines keep authenticating without prompts, through a prepared profile or a per-run key. No password login, tokens or OS secret store (spec §3).

**Top-3 quality goals (1-liners; full scenarios in §10):**

1. **No key leakage:** no output, error or diagnostic shows a key beyond the last-4 tail in list, show and resolve data.
2. **Right key, right environment:** a stored key is presented only for the profile name and address it was saved for; it beats an exported environment variable.
3. **Compatibility and protection:** env-profiles v1 files load unchanged, a file with keys still loads in the shipped release, and the file stays owner-only with 0 leftover temporary files.

**Stakeholders.**

| Role | Interest | Sign-off owner? |
|---|---|---|
| Engineer | Saves a key once per profile, never exports keys again | No |
| AI agent | Key source and state visible in machine-readable resolve output; per-run key | No |
| CI pipeline | Per-run key by flag or environment variable, reliable auth exit code | No |
| Engineer building later command groups (tenants, step 4) | One resolver that hands over the key with the environment | No |
| Security Lead | Secrets in a plain file, binding, redaction (spec §6.1: review required) | Yes |
| Tech Lead | SAD approval | Yes |

<!-- Decision overrides (¶4) — populated by the critic resolution loop, empty otherwise. -->

## 2. Constraints

**Technical.**
- Go 1.27, Cobra, charmbracelet/huh v1.0.1 for `--interactive` prompts, go.yaml.in/yaml/v3 for the profile file → root [ADR-0001](../../adr/0001-use-go-and-cobra.md), [ADR-0002](../../adr/0002-internal-package-layout.md)
- No datastore and no OS keychain library; the only persistence is the profile file (spec §1 decision 2, §3)
- Profile file format version 1 with unknown-key preservation, atomic save, folder `0700`, file `0600` (env-profiles [data-model](../env-profiles/data-model.md), `internal/config/file.go`)
- Environment resolution through the single injected resolver → env-profiles [ADR-0001](../env-profiles/adr/0001-resolve-environment-lazily-through-an-injected-resolver.md), precedence → env-profiles [ADR-0003](../env-profiles/adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md)

**Organisational.**
- Size S, roadmap step 3, on the critical path to step 4 (list tenants); no hard deadline
- One team (CLI lead + contributors)

**Conventions.**
- [CLAUDE.md](../../../CLAUDE.md): one options struct + `run<Cmd>(deps, opts)`, `--interactive` fills the same struct, typed `clierr` errors, `--output table|json`, data on stdout, diagnostics on stderr, testscript end-to-end tests
- Spec §1 decision 3 is an explicit exception: the key is filled only by the interactive prompt, never by a flag
- CLAUDE.md "Local state" ("the key is never stored") and root [ADR-0004](../../adr/0004-profiles-file-and-os-keychain.md) (keychain, "secrets never stored in plain config files") are reversed by this feature and must be updated in the same change

**Regulatory / external.**
- No personal data; the profile file becomes confidential (long-lived API keys, spec §6.1)
- Security review required (spec §6.1)

## 3. Context and scope

xme runs on engineer laptops, in agent sandboxes and on CI runners. This feature makes no network calls: it stores keys and chooses which key later commands present to which environment. The trust boundary is the local user account: the profile file and environment variables are trusted for ownership but validated (key rules, binding, format version); the environment gateway is outside the boundary and its responses may echo a key back.

<!-- brownfield: scanned af90ec8 (explorer). env-profiles shipped: internal/config (file, profile rules, ProfileStore, Resolver, Identity, CredentialStore no-op), internal/cli/profile (add/list/show/use/remove/resolve), internal/prompt (Text/Select/Confirm, no hidden input), internal/output (JSON, warnings, error renderer), internal/auth empty, internal/api generated tenant client with request editors and no caller. architecture-map.md is stale (greenfield-bootstrap, reflects c87e8a9) — run /sdd:survey to refresh. -->

**External systems (in / out):**

| Actor or system | Type | Interaction |
|---|---|---|
| Engineer | Person | Adds profiles with a key at the hidden prompt, removes them, lists keys by tail |
| AI agent | Person (automated) | Targets profiles, passes a per-run key, reads key source and state |
| CI pipeline | Person (automated) | Passes a per-run key by `--api-key` or `XME_API_KEY` |
| XME Admin UI | System (external) | Issues the API keys an Engineer pastes; never called by the CLI |
| Local profile file `~/.xme-cli/config.yaml` | Local store | Now also holds stored keys and their binding |
| Process environment | Local input | `XME_API_KEY` fills in for profiles without a stored key |
| XME environment gateway | System (internal) | Not called by this feature; step 4 presents the chosen key to it |

**C4 Context (L1):**

```mermaid
C4Context
    title login — System Context

    Person(engineer, "Engineer", "Saves a key once per profile, runs commands by hand")
    Person(agent, "AI agent", "Runs commands flags-only, reads key source and state")
    Person(ci, "CI pipeline", "Runs commands with a per-run key")
    System(xme, "xme CLI", "Stores keys on saved profiles and picks the key for every command")
    System_Ext(adminui, "XME Admin UI", "Issues long-lived API keys")
    System_Ext(gateway, "XME environment gateway", "dev / stage / prod, called from step 4")

    Rel(engineer, adminui, "copies an API key", "browser")
    Rel(engineer, xme, "adds profiles with a key, runs commands", "terminal")
    Rel(agent, xme, "runs commands, queries resolved key source", "shell, JSON")
    Rel(ci, xme, "runs commands with key flag or env var", "shell")
    Rel(xme, gateway, "presents the chosen key (step 4)", "HTTPS or HTTP")
```

Summary: three roles drive the CLI. The Engineer copies keys from the XME Admin UI, which the CLI never calls. The only system the CLI will talk to is the environment gateway, from step 4 on, using the key this feature picks.

## 4. Solution strategy

**Target surface:** `cli` only. The feature changes commands, a local file and resolution; no service, UI or worker. Single surface, so no surface ADR.

**Top strategic choices:**

1. **Key lives in the profile entry; the credential-store seam is retired** — the entry holds the key, so removing the entry removes the key in the same atomic write and no separate store exists to fail. env-profiles ADR-0002's `CredentialStore`, its no-op and the "credentials not discarded" branch are deleted; dry-run reads the entry. → [ADR-0001](./adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md)
2. **Binding as plain name and address fields** — interactive add writes the key and a readable record of the profile name and normalized address it was saved for; on load the record is compared with the entry (name ignoring case, address normalized). A mismatch or a missing record makes the key unbound. Guards against accidental copies, renames and edits, not tampering (spec §6.1). → [ADR-0002](./adr/0002-record-the-key-binding-as-plain-name-and-address-fields.md)
3. **The environment resolver chooses the key** — `config.Resolver` returns the environment with the key, its source and its state, in the order flag > stored > `XME_API_KEY`. `ResolveTarget` stays the single entry point (spec AC-13); `env.api_key_unused` is removed. → [ADR-0003](./adr/0003-choose-the-api-key-in-the-environment-resolver.md)

## 5. Building block view

Layering stays as in env-profiles (root ADR-0002): Cobra commands in `internal/cli/<group>/`, domain and persistence in `internal/config/`, rendering in `internal/output/`, prompts in `internal/prompt/`. `config` still imports nothing from `cli`, `auth` or `api`. `internal/auth` stays empty (its package comment is updated); step 4's `internal/api` wrapper consumes the key from the resolved environment.

**Internal decomposition (changes only):**

```
internal/
├── config/
│   ├── file.go         Profile gains APIKey + APIKeySavedFor{Name, Address} (optional, v1); load checks key rules per profile;
│   │                   parse errors report line, profile and rule, never the parser's text
│   ├── key.go          (new) key rules (one unbroken line, trim), KeyState stored|unbound|none + reason, Tail() last 4 (none if ≤ 8)
│   ├── resolve.go      Environment gains KeySource flag|stored|env|none, KeyState; order flag > stored > env; api_key_unused removed
│   ├── store.go        Add(profile, key) writes key + binding; Remove drops the entry (key with it); dry-run reports stored key
│   └── identity.go     CredentialStore + NoopCredentialStore deleted (Identity kept)
├── cli/
│   ├── root.go         Deps.Creds removed; redactor built from the keys known in this run; --api-key help: env var for profiles
│   │                   without a stored key, the flag as the only way to override a stored key (spec §6.1)
│   ├── envtarget.go    ResolveTarget unchanged; RequireKey(env) → clierr.Auth (auth.key_missing | auth.key_unbound) for callers of the environment
│   └── profile/        add: hidden key prompt under --interactive, profile.key_not_saved warning on --api-key;
│                       list/show/resolve: key object; remove: dry-run key line from the entry
├── output/
│   └── redact.go       (new) removes known key values from error and warning text before printing
└── prompt/
    └── prompt.go       Prompter gains Secret(title, validate) (huh password echo mode); Fake gets scripted secrets
```

**C4 Container (L2):**

```mermaid
C4Container
    title login — Containers

    Person(engineer, "Engineer")
    Person(automation, "AI agent / CI pipeline")

    Container_Boundary(host, "User machine") {
        Container(cli, "xme CLI", "Go, Cobra, single binary", "Commands, key prompt, resolver choosing key and environment, redactor")
        ContainerDb(file, "Saved profiles", "YAML file ~/.xme-cli/config.yaml, 0600", "Profiles, current pointer, stored keys with binding")
    }

    System_Ext(gateway, "XME environment gateway", "Receives the chosen key from step 4")

    Rel(engineer, cli, "adds profiles with a key, runs commands", "terminal")
    Rel(automation, cli, "runs commands with key flag or env var", "shell")
    Rel(cli, file, "reads lazily, writes atomically", "filesystem")
    Rel(cli, gateway, "step 4 presents the chosen key", "HTTPS or HTTP")
```

Summary: still one `xme CLI` container (the `cli` surface) and one file. The file now holds keys and their binding; inside the CLI the resolver picks the key, the add command prompts for it, and a redactor cleans everything printed on error paths.

## 6. Runtime view

**Critical flow 1: choose the key for an environment-targeting command**

```mermaid
sequenceDiagram
    actor Caller as Engineer / AI agent / CI pipeline
    participant CLI as xme CLI: command layer
    participant Resolver as xme CLI: resolver
    participant File as Saved profiles
    Caller->>CLI: runs a command (flags, env vars)
    CLI->>Resolver: resolve target
    Resolver->>File: load winning saved profile (skipped for ad-hoc)
    File-->>Resolver: entry with key and binding, or no key (a blank key counts as no key)
    alt ad-hoc target with no key flag and no env var
        Resolver-->>CLI: usage error, missing API key for ad-hoc target
        CLI-->>Caller: usage error naming the ways to pass a key
    else key flag given
        Resolver-->>CLI: environment, key from flag, source flag
    else stored key and binding matches name and address
        Resolver-->>CLI: environment, stored key, source stored
    else stored key unbound (renamed, copied, address edited, no record, invalid)
        Resolver-->>CLI: environment, no key, source none, state unbound with reason
    else no stored key and env var set
        Resolver-->>CLI: environment, key from env var, source env
    else no key anywhere
        Resolver-->>CLI: environment, no key, source none, state none
    end
    alt command calls the environment and no stored or per-run key
        CLI-->>Caller: auth error naming the profile and the three ways to provide a key
    else command calls the environment and stored key unbound
        CLI-->>Caller: auth error naming the profile, the name or address reason, and re-add with key
    else key usable or command does not call the environment
        CLI-->>Caller: command output (resolve shows source, state, tail of chosen key)
    end
```

Summary: an ad-hoc target without a key still fails at resolve time as a usage error, as in env-profiles. For a saved profile the resolver picks the key in the fixed order. A key flag always wins. A blank stored key counts as no key. A stored key is used only when its binding matches; an unbound stored key blocks the environment variable and yields no key. The environment variable fills in only for a profile with no stored key. A command that calls the environment without a usable key fails as an auth error: a missing key lists the three ways to provide one, an unbound key says which part of the binding changed and asks to re-add the profile. Commands that do not call the environment still work.

**Critical flow 2: save a key when adding a profile interactively**

```mermaid
sequenceDiagram
    actor Engineer
    participant CLI as xme CLI: add command
    participant Prompt as xme CLI: prompter
    participant Store as xme CLI: profile store
    participant File as Saved profiles
    Engineer->>CLI: profile add --interactive
    CLI->>Prompt: name and address (unless given)
    Prompt-->>CLI: name, address
    loop until the key passes the key rules
        CLI->>Prompt: hidden key prompt
        Prompt-->>CLI: key (trimmed), or abort
    end
    alt aborted
        CLI-->>Engineer: nothing saved
    else key accepted
        CLI->>Store: add profile with key
        Store->>File: write entry with key and binding (name, normalized address), atomic, 0600
        Store-->>CLI: added
        CLI-->>Engineer: added with a key stored, key never shown
    end
```

Summary: interactive add always ends with the hidden key prompt, repeated until the key is one unbroken line. Aborting saves nothing. The store writes the key with its binding atomically, and the confirmation never shows the key.

### Flow 3: add a profile in flags-only mode (US-01, AC-03)

```mermaid
sequenceDiagram
    actor Caller as Engineer / AI agent
    participant Client as <client>
    participant Service as <service>
    participant Store as <data-store>
    Note over Caller,Store: Precondition: no interactive flag, name and address given
    Caller->>Client: add profile with name and address, maybe with key flag
    Client->>Service: add profile without key
    Service->>Store: load profiles
    Store-->>Service: profiles
    alt name taken or input invalid
        Service-->>Client: rejection as in env-profiles
        Client-->>Caller: error, nothing saved
    else valid
        Note over Service,Store: persists profile without key, atomic replace
        Service->>Store: write profiles
        Service-->>Client: added
        alt key flag was given
            Client-->>Caller: added, plus warning that keys are saved only in interactive mode
        else no key flag (env var set or not)
            Client-->>Caller: added, no key warning
        end
    end
    Note over Caller,Store: Postcondition: profile saved without key, key flag value never written
```

Summary: flags-only add saves the profile without a key, as in env-profiles. A key given by flag is never saved; the command still succeeds and returns the "keys are saved only in interactive mode" warning, also in machine-readable output. A set environment variable does not trigger that warning.

### Flow 4: list, show and resolve with key state (US-04, AC-08)

```mermaid
sequenceDiagram
    actor Caller as Engineer / AI agent
    participant Client as <client>
    participant Service as <service>
    participant Store as <data-store>
    alt list or show
        Caller->>Client: list profiles, or show one by name
        Client->>Service: read profiles
        Service->>Store: load profiles
        Store-->>Service: entries with key and binding
        Service->>Service: derive key state per profile (binding check, Flow 6)
        Service-->>Client: names, addresses, key state, tail if stored and longer than 8, unbound reason
        Client-->>Caller: table or machine-readable output, no other key characters
    else resolve
        Caller->>Client: resolve, with any flags and env vars
        Client->>Service: resolve target (Flow 1)
        Service-->>Client: environment, key source, key state, chosen key
        Client->>Client: compute tail of the chosen key
        Client-->>Caller: identity, address, source, state, tail, an unbound key gives source none and succeeds
    end
```

Summary: list and show load the file, derive each profile's key state through the binding check, and print stored, unbound (with its reason) or none, with the last 4 characters only for a stored key longer than 8 characters. Resolve runs the same resolver as every command and shows the key source, the state and the tail of whichever key was chosen; a profile with an unbound key resolves successfully with source none.

### Flow 5: remove a profile with a stored key (US-05, AC-10)

```mermaid
sequenceDiagram
    actor Engineer
    participant Client as <client>
    participant Service as <service>
    participant Store as <data-store>
    Engineer->>Client: remove profile (confirmation, yes flag or dry-run flag)
    Client->>Service: remove name
    Service->>Store: load profiles
    Store-->>Service: profiles
    alt name not found
        Service-->>Client: not found
        Client-->>Engineer: not found naming the profile
    else dry run
        Service-->>Client: profile and whether a stored key would be removed (read from the entry)
        Client-->>Engineer: preview, nothing changed
    else confirmed
        Note over Service,Store: persists profiles without the entry (key goes with it), atomic replace, temp file removed
        Service->>Store: write profiles
        Service-->>Client: removed, key removed with it
        Client-->>Engineer: confirmation
    end
    Note over Engineer,Store: Postcondition: no copy of the key left in the profile folder
```

Summary: removing a profile rewrites the file without its entry, so the key goes in the same atomic write and no temporary copy is left. The dry run reads the entry, reports that a stored key would be removed and changes nothing. There is no separate credential store and no "not discarded" failure branch (ADR-0001).

### Flow 6: binding check of a stored key (US-06, AC-11, AC-12)

```mermaid
sequenceDiagram
    participant Service as <service>
    participant Store as <data-store>
    Service->>Store: load winning profile entry
    Store-->>Service: name, address, key, saved-for record
    alt key blank or absent
        Service->>Service: state none, env var may fill in
    else no saved-for record (written by hand)
        Service->>Service: state unbound, reason no binding record
    else key breaks the key rules
        Service->>Service: state unbound, reason invalid key
    else saved-for name differs ignoring letter case (rename or copy)
        Service->>Service: state unbound, reason saved for a different name
    else saved-for address differs after normalization (address edit or copy)
        Service->>Service: state unbound, reason saved for a different address
    else record matches (key text may have been replaced by hand)
        Service->>Service: state stored, key usable
    end
    Note over Service: only the state and reason leave this step, never the key text
```

Summary: the binding check runs in memory on every load of an entry. A blank key means no key. A missing saved-for record, a key breaking the key rules, a different name (compared ignoring letter case) or a different normalized address make the key unbound, each with its own reason. A matching record keeps the key usable even when the key text was replaced by hand. Only the state and reason leave the check; other profiles are unaffected.

### Cross-cutting: redaction on error paths (US-04, AC-09)

```mermaid
sequenceDiagram
    actor Caller as Engineer / AI agent / CI pipeline
    participant Client as <client>
    participant Service as <service>
    participant Store as <data-store>
    participant Target as <external-system>
    Caller->>Client: runs any command
    Client->>Service: resolve or read profiles
    Service->>Store: load profiles
    alt file unreadable, malformed or rejected
        Store-->>Service: parse problem
        Service-->>Client: error with line, profile name and rule only, no parser text
        Client-->>Caller: error, no key characters
    else loaded
        Store-->>Service: profiles
        Service-->>Client: environment with chosen key
        opt command calls the environment (step 4)
            Client->>Target: request with the key
            Target-->>Client: failure whose text may echo the key
        end
        Client->>Client: redact every full key known in this run from error and warning text
        Client-->>Caller: output or error, no key characters beyond the allowed tail
    end
```

Summary: file problems are reported by line, profile name and rule, never with the parser's own message, so a file that fails to parse cannot leak a key the run does not know. Otherwise every error and warning passes through the redactor, which removes each full key value known in this run (flag, env var, stored), including a key echoed back by the environment. The key-leak scan in CI checks all of these paths.

### Coverage

| User story | Flows |
|---|---|
| US-01 | Flow 2, Flow 3 |
| US-02 | Flow 1 |
| US-03 | Flow 1 |
| US-04 | Flow 4, Cross-cutting: redaction |
| US-05 | Flow 5 |
| US-06 | Flow 6, Flow 1 (unbound branch) |

| AC | Shown in |
|---|---|
| AC-01, AC-02 | Flow 2 (key prompt loop, abort branch) |
| AC-03 | Flow 3 |
| AC-04, AC-05, AC-06, AC-07 | Flow 1 (stored, flag, env var, no-key branches) |
| AC-08 | Flow 4 |
| AC-09 | Cross-cutting: redaction |
| AC-10 | Flow 5 |
| AC-11, AC-12 | Flow 6 (plus Flow 1 unbound branch) |
| AC-13 | Non-runtime: architectural rule (ADR-0003, single resolver through `ResolveTarget`), verified in review; Flow 1 is the shared path |

**Flags for design:** flows 3 to 7 use the generic participants (`<client>` = command layer, `<service>` = resolver / profile store, `<data-store>` = saved profiles file, `<external-system>` = XME environment gateway). No new participants, no new ADR-worthy decisions. Data-model hint: the only persisted change is the optional key and saved-for fields on the profile entry (Flows 2, 3, 5); no index concept applies (small YAML file, whole-file load).

## 7. Deployment view

<!-- N/A: reuses existing deployment unit, no infra change. The CLI ships as the existing GoReleaser binaries (darwin/linux/windows × amd64/arm64); the profile file it already creates now also holds keys. -->

## 8. Crosscutting concepts

| Concept | Convention | Where defined |
|---|---|---|
| Errors and exit codes | No usable key when calling the environment → Auth (3): `auth.key_missing` names the profile and lists the three ways to provide a key (re-add interactively, key flag, env var); `auth.key_unbound` names the profile, says the key was saved for a different name or address (or has no binding record, or breaks the key rules) and tells the Engineer to re-add the profile with its key (spec AC-07, AC-11, AC-12); ad-hoc missing key stays Usage (2) `env.api_key_missing`; `env.api_key_unused` and `profile.credentials_not_discarded` removed | CLAUDE.md, here, ADR-0003 |
| Secrets in output | `Environment.APIKey` never serialized or formatted; one redactor removes every full key value known in this run (flag, env var, stored) from error and warning text, including text echoed by the environment. Profile-file errors (unreadable, malformed, rejected) never embed the YAML parser's message, which can quote part of a value: they report the line, the profile name and the rule only, so a file that fails to parse cannot leak a key the run does not know (spec AC-09). The 6+ character substring scan of QG-1 is the test check over all of this | here |
| Key tail | Last 4 characters in list, show and resolve data only; none for keys of 8 characters or fewer (spec AC-08) | `config/key.go` |
| Key rules | A blank stored key counts as no key (state none, the env var fills in) before any rule applies; otherwise trim surrounding whitespace and reject any inner whitespace / control character (a stored key breaking these rules is unbound); allowed character set pending spec §8 (default printable ASCII) | spec AC-02, §8 |
| Input modes | Key filled only by `Prompter.Secret` under `--interactive`; `--api-key` on add is never saved and yields warning `profile.key_not_saved` (exit 0) | spec AC-01, AC-03 |
| Output contract | list/show/resolve gain a key object (state, tail, reason; resolve adds source); exact field names fixed at the `api` stage (contracts) | spec AC-08 |
| File writes | Unchanged: temp file in `~/.xme-cli/`, fsync, rename; folder `0700`, file `0600`; v1 with optional key fields | env-profiles SAD §8 |
| Key to gateway | Step 4 injects the chosen key through the generated client's request editor; header and scheme pending spec §8 | §11 |

## 9. Architecture decisions

| # | Title | Status | Section |
|---|---|---|---|
| 0001 | Retire the credential store and keep the key in the profile entry | Accepted | §4 |
| 0002 | Record the key binding as plain name and address fields | Accepted | §4 |
| 0003 | Choose the API key in the environment resolver | Accepted | §4 |

ADR files live under `docs/features/login/adr/NNNN-<title>.md`. Superseded elsewhere: env-profiles ADR-0002 (by 0001); root ADR-0004 keychain part and "secrets never stored in plain config files" (by spec §1 decision 2 and 0001).

## 10. Quality requirements

**QG-1. No key leakage**
- **When:** any profile or resolve command runs, in any format, on any path including file errors, rejected keys and environment responses that echo the key.
- **Then:** 0 occurrences of a test key (or any 6+ character substring of it) in stdout or stderr across the whole profile and resolve test suite, all formats, all error paths; the only allowed key characters are the last-4 tail in list, show and resolve data output (AC-08).
- **How verify:** test-suite key-leak scan in CI: a shared helper scans every testscript and unit-test output for the test key and its 6+ character substrings.

**QG-2. Right key, right environment**
- **When:** a stored key exists and `XME_API_KEY` is set, or the entry was renamed, copied or its address edited.
- **Then:** the stored key beats the environment variable; an unbound key is never presented and the environment variable does not fill in; the key flag overrides both (spec AC-04, AC-05, AC-11, AC-12).
- **How verify:** table-driven resolver tests over every combination of flag, stored key (bound, unbound by name, by address, by missing record, invalid) and env var; testscript for the auth error text.

**QG-3. Compatibility and protection**
- **When:** an env-profiles v1 file or a file with stored keys is loaded, saved, or a save is interrupted.
- **Then:** 100% of env-profiles v1 fixture files load unchanged; the file stays at version 1, the key and its binding are optional fields; a file with stored keys loads with 0 errors in this release and in the shipped env-profiles release. Profile folder owner-only (`0700`), file and any temporary save file owner-only (`0600`) on 100% of runs; 0 leftover temporary files after an interrupted save is followed by any command.
- **How verify:** fixture tests in CI (incl. a file with keys loaded by the env-profiles loader at its shipped tag); permission + crash-recovery tests in CI on 3 OS/arch targets.

**QG-4. Overhead**
- **When:** any command resolves its key.
- **Then:** key resolution overhead p95 ≤ 20 ms per command (unchanged from env-profiles), no network.
- **How verify:** benchmark test in CI.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| Keys in a plain file are read by people, backups, dotfile managers or AI coding agents | High | Owner-only permissions; documented residual risk (spec §3, §6.1); security review | Security Lead |
| Windows has no POSIX modes; the file relies on the user-profile folder's default per-user access | Medium | Documented; permission tests skip Windows as in env-profiles | CLI lead |
| Redactor misses a key in a new output path added later (step 4 and beyond) | Medium | Shared key-leak scan helper required in every command group's tests | CLI lead |
| Breaking changes to the shipped env-profiles contract (`env.api_key_unused` removed, key fields added, `credentials_not_discarded` removed) | Low | Accepted in spec §1; changelog entry | CLI lead |
| Shipped env-profiles CLI rewrites a file with keys and keeps them (unknown keys preserved), but ignores them | Low | Intended: keys survive downgrade; the older CLI never presents them | CLI lead |
| Open architectural decision: request header and scheme for the API key, and key scope (environment, tenant or user) | Open question | Resolve before the step 4 (list tenants) spec; spec §8 row 1, default one header, one environment per key | CLI lead |
| Open architectural decision: allowed key characters and tail counting | Open question | Resolve before `sdd:api login`; spec §8 (due was before design, carried: affects key rules only, not the architecture), default printable ASCII, tail in characters | CLI lead |
| Open architectural decision: items carried from env-profiles (error-reason pin table, `env.api_key_unused` AC now reversed, missing tests for env-profiles AC-10/11/16/18) | Open question | Resolve in this feature's tasks, before `sdd:tasks login`; spec §8 row 5. Its T4-1 part (typed reason for a failed dry-run credentials check) no longer applies: ADR-0001 retires the credential store | CLI lead |
| Open architectural decision: recognizable key prefix for secret scanners | Open question | Resolve before `sdd:tasks login`; spec §8 row 2 (due was before design, carried: affects docs and scanning only, not the architecture) | CLI lead |

**Accepted debt (acceptable in v1, plan to fix later):**
- No rotate or remove-key command; a key changes by re-adding the profile or editing the key text (spec §3).
- Binding is not tamper-proof; a hand-forged binding record is trusted (spec §6.1).
- `internal/auth` stays an empty package until a non-key auth method is needed.

## 12. Glossary

| Term | Meaning |
|---|---|
| API key | Long-lived secret from the XME Admin UI that authenticates CLI calls (CONTEXT) |
| Stored API key | Key saved on a saved profile through interactive add, bound to its name and normalized address (CONTEXT) |
| Unbound key | A non-blank stored key whose binding record is missing or does not match the entry's name (ignoring case) or normalized address, or that breaks the key rules; never presented, and the env var does not fill in (spec AC-08, AC-11, AC-12; not yet in CONTEXT, run `/sdd:glossary login`) |
| Key source | Where the chosen key came from: flag, stored, environment variable or none (not yet in CONTEXT, run `/sdd:glossary login`) |
| Key state | stored, unbound or none (a blank stored key is none), as shown by list, show and resolve (not yet in CONTEXT, run `/sdd:glossary login`) |
| Key tail | The last 4 characters of a key, shown only for keys longer than 8 characters (not yet in CONTEXT, run `/sdd:glossary login`) |
| Profile, Ad-hoc profile, Environment, Engineer, AI agent, CI pipeline | As in CONTEXT |
