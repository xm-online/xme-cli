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

**Intent.** Let a saved profile carry its own API key. An Engineer saves the key once, at the hidden prompt that ends interactive profile add (or pipes it in from a script); the key is stored in the profile entry in `~/.xme-cli/config.yaml` next to the name, address and creation date, and moves with the entry. Every environment-targeting command gets its key from one place, the environment resolver, in the order key flag > stored key > `XME_API_KEY`. AI agents and CI pipelines keep authenticating without prompts, through a prepared profile or a per-run key. No password login, tokens or OS secret store (spec §3).

**Top-3 quality goals (1-liners; full scenarios in §10):**

1. **No key leakage:** no output, error or diagnostic shows a key beyond the last-4 tail in list, show and resolve data.
2. **Right key for the profile:** a stored key beats an exported environment variable, an invalid stored key is never presented, and the key flag always wins.
3. **Compatibility and protection:** env-profiles v1 files load unchanged, a file with keys still loads in the shipped release, and the file stays owner-only with 0 leftover temporary files.

**Stakeholders.**

| Role | Interest | Sign-off owner? |
|---|---|---|
| Engineer | Saves a key once per profile, never exports keys again | No |
| AI agent | Key source and state visible in machine-readable resolve output; per-run key | No |
| CI pipeline | Per-run key by flag or environment variable, reliable auth exit code | No |
| Engineer building later command groups (tenants, step 4) | One resolver that hands over the key with the environment | No |
| Security Lead | Secrets in a plain file, no binding (residual misdirection risk), redaction (spec §6.1: review required) | Yes |
| Tech Lead | SAD approval | Yes |

<!-- Decision overrides (¶4) — populated by the critic resolution loop, empty otherwise. -->

## 2. Constraints

**Technical.**
- Go 1.27, Cobra, charmbracelet/huh v1.0.1 for `--interactive` prompts, go.yaml.in/yaml/v3 for the profile file → root [ADR-0001](../../adr/0001-use-go-and-cobra.md), [ADR-0002](../../adr/0002-internal-package-layout.md)
- No datastore and no credential storage library; the only persistence is the profile file (spec §1 decision 2, §3)
- Profile file format version 1 with unknown-key preservation, atomic save, folder `0700`, file `0600` (env-profiles [data-model](../env-profiles/data-model.md), `internal/config/file.go`)
- Environment resolution through the single injected resolver → env-profiles [ADR-0001](../env-profiles/adr/0001-resolve-environment-lazily-through-an-injected-resolver.md), precedence → env-profiles [ADR-0003](../env-profiles/adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md)

**Organisational.**
- Size S, roadmap step 3, on the critical path to step 4 (list tenants); no hard deadline
- One team (CLI lead + contributors)

**Conventions.**
- [CLAUDE.md](../../../CLAUDE.md): one options struct + `run<Cmd>(deps, opts)`, `--interactive` fills the same struct, typed `clierr` errors, `--output table|json`, data on stdout, diagnostics on stderr, testscript end-to-end tests
- Spec §1 decision 3 is an explicit exception: the key is filled only by the interactive prompt (typed or piped), never by a flag
- CLAUDE.md "Local state" ("the key is never stored") and root [ADR-0004](../../adr/0004-profiles-file-with-env-overrides.md) (token storage, "secrets never stored in plain config files") are reversed by this feature and must be updated in the same change; the CLAUDE.md "Errors and exit codes" reason list too (remove `env.api_key_unused`, add `auth.key_missing`, `auth.key_invalid`)

**Regulatory / external.**
- No personal data; the profile file becomes confidential (long-lived API keys, spec §6.1)
- Security review required (spec §6.1)

## 3. Context and scope

xme runs on engineer laptops, in agent sandboxes and on CI runners. This feature makes no network calls: it stores keys and chooses which key later commands present to which environment. The trust boundary is the local user account: the profile file and environment variables are trusted for ownership but validated (key rules, format version); the environment gateway is outside the boundary and its responses may echo a key back.

<!-- brownfield: scanned af90ec8 (explorer). env-profiles shipped: internal/config (file, profile rules, ProfileStore, Resolver, Identity, CredentialStore no-op), internal/cli/profile (add/list/show/use/remove/resolve), internal/prompt (Text/Select/Confirm, no hidden input), internal/output (JSON, warnings, error renderer), internal/auth empty, internal/api generated tenant client with request editors and no caller. architecture-map.md is stale (greenfield-bootstrap, reflects c87e8a9) — run /sdd:survey to refresh. -->

**External systems (in / out):**

| Actor or system | Type | Interaction |
|---|---|---|
| Engineer | Person | Adds profiles with a key at the hidden prompt or piped from a script, removes them, lists keys by tail |
| AI agent | Person (automated) | Targets profiles, passes a per-run key, reads key source and state |
| CI pipeline | Person (automated) | Passes a per-run key by `--api-key` or `XME_API_KEY` |
| XME Admin UI | System (external) | Issues the API keys an Engineer pastes; never called by the CLI |
| Local profile file `~/.xme-cli/config.yaml` | Local store | Now also holds stored keys and creation dates |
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
2. **The key belongs to its entry, no binding** — the entry holds `name`, `base_url`, `api_key`, `create_date`; the key moves with the entry on rename, copy or address edit. Validity is the key rules only: blank → none, breaking the rules → invalid (that profile only). The misdirection risk is documented, not mitigated (spec §3, §6.1). → [ADR-0002](./adr/0002-keep-the-stored-key-in-the-entry-without-a-binding-record.md)
3. **The environment resolver chooses the key** — `config.Resolver` returns the environment with the key, its source and its state, in the order flag > stored > `XME_API_KEY`. `ResolveTarget` stays the single entry point (spec AC-13); `env.api_key_unused` is removed. → [ADR-0003](./adr/0003-choose-the-api-key-in-the-environment-resolver.md)

## 5. Building block view

Layering stays as in env-profiles (root ADR-0002): Cobra commands in `internal/cli/<group>/`, domain and persistence in `internal/config/`, rendering in `internal/output/`, prompts in `internal/prompt/`. `config` still imports nothing from `cli`, `auth` or `api`. `internal/auth` stays empty (its package comment is updated); step 4's `internal/api` wrapper consumes the key from the resolved environment.

**Internal decomposition (changes only):**

```
internal/
├── config/
│   ├── file.go         Profile gains APIKey + CreateDate (optional, v1, unknown keys still kept); load checks key rules per profile;
│   │                   parse errors report file and line (+ profile, rule when known), never parser text
│   ├── key.go          (new) key rules for stored keys (one unbroken line, trim), KeyState stored|invalid|none, Tail() last 4 (none if ≤ 8, any source)
│   ├── resolve.go      Environment gains KeySource flag|stored|env|none, KeyState; order flag > stored > env; api_key_unused removed
│   ├── store.go        Add(profile, key) writes key + create_date from Deps.Now (RFC 3339 UTC); Remove drops the entry (key with it);
│   │                   dry-run reports stored key
│   └── identity.go     CredentialStore + NoopCredentialStore deleted (Identity kept)
├── cli/
│   ├── root.go         Deps.Creds removed, Deps.Now added; redactor built from all keys known in this run (flag, env, every stored key); --api-key help: env var for profiles
│   │                   without a stored key, the flag as the only way to override a stored key (spec §6.1)
│   ├── envtarget.go    ResolveTarget unchanged; the key hand-off lives in internal/cli/envkey: envkey.Require(env) → clierr.Auth (auth.key_missing | auth.key_invalid) for callers of the environment
│   └── profile/        add: all checks, then key prompt under --interactive; profile.key_not_saved warning on --api-key (any mode);
│                       list/show/resolve: key object; remove: dry-run key line from the entry
├── output/
│   └── redact.go       (new) removes known key values from error and warning text before printing
└── prompt/
    └── prompt.go       Prompter gains Secret(title, validate): hidden huh prompt on a terminal, one line read from input otherwise
                        (end of input = abort; a blank answer is asked again); Fake gets scripted secrets
```

**C4 Container (L2):**

```mermaid
C4Container
    title login — Containers

    Person(engineer, "Engineer")
    Person(automation, "AI agent / CI pipeline")

    Container_Boundary(host, "User machine") {
        Container(cli, "xme CLI", "Go, Cobra, single binary", "Commands, key prompt, resolver choosing key and environment, redactor")
        ContainerDb(file, "Saved profiles", "YAML file ~/.xme-cli/config.yaml, 0600", "Profiles, current pointer, stored keys, creation dates")
    }

    System_Ext(gateway, "XME environment gateway", "Receives the chosen key from step 4")

    Rel(engineer, cli, "adds profiles with a key, runs commands", "terminal")
    Rel(automation, cli, "runs commands with key flag or env var", "shell")
    Rel(cli, file, "reads lazily, writes atomically", "filesystem")
    Rel(cli, gateway, "step 4 presents the chosen key", "HTTPS or HTTP")
```

Summary: still one `xme CLI` container (the `cli` surface) and one file. The file now holds keys and creation dates; inside the CLI the resolver picks the key, the add command prompts for it, and a redactor cleans everything printed on error paths.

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
    File-->>Resolver: entry with key state (Flow 6)
    alt ad-hoc target with no key flag and no env var
        Resolver-->>CLI: usage error, missing API key for ad-hoc target
        CLI-->>Caller: usage error naming the ways to pass a key
    else key flag given
        Resolver-->>CLI: environment, key from flag as given, source flag
    else stored key valid
        Resolver-->>CLI: environment, stored key, source stored
    else stored key invalid
        Resolver-->>CLI: environment, no key, source none, state invalid
    else no stored key and env var set
        Resolver-->>CLI: environment, key from env var as given, source env
    else no key anywhere
        Resolver-->>CLI: environment, no key, source none, state none
    end
    alt command calls the environment and no key at all
        CLI-->>Caller: auth error naming the profile and the three ways to provide a key
    else command calls the environment and stored key invalid
        CLI-->>Caller: auth error naming the profile, saying the stored key is invalid, remedies re-add or key flag
    else key usable or command does not call the environment
        CLI-->>Caller: command output (resolve shows source, state, tail of chosen key)
    end
```

Summary: an ad-hoc target without a key still fails at resolve time as a usage error, as in env-profiles. For a saved profile the resolver picks the key in the fixed order. A key flag always wins, also over an invalid stored key. A valid stored key beats the environment variable; an invalid one is not presented and the environment variable does not fill in. The environment variable fills in only for a profile with no stored key. Per-run keys are used as given. A command that calls the environment without a usable key fails as an auth error: a missing key lists the three ways to provide one, an invalid key says so and offers re-adding the profile or the key flag. Commands that do not call the environment still work.

**Critical flow 2: save a key when adding a profile interactively**

```mermaid
sequenceDiagram
    actor Engineer
    participant CLI as xme CLI: add command
    participant Prompt as xme CLI: prompter
    participant Store as xme CLI: profile store
    participant File as Saved profiles
    Engineer->>CLI: profile add --interactive (key typed, or piped on input)
    CLI->>Prompt: name and address (unless given)
    alt piped answer rejected
        Prompt-->>CLI: rejected (prompt named, value never quoted)
        CLI-->>Engineer: usage error prompt.answer_rejected, exit 2, nothing saved
    end
    Prompt-->>CLI: name, address
    CLI->>Store: check name, address, duplicate name, file readable
    alt any check fails
        Store-->>CLI: rejection as in env-profiles
        CLI-->>Engineer: error, no key asked, nothing saved
    else checks pass
        loop until the key passes the key rules
            CLI->>Prompt: key (hidden prompt on a terminal, one line from input otherwise)
            Prompt-->>CLI: key (trimmed), or abort or end of input
        end
        alt aborted or end of input
            CLI-->>Engineer: nothing saved
        else key accepted
            CLI->>Store: add profile with key
            Store->>File: write entry name, address, key, creation date (UTC), atomic, 0600
            Store-->>CLI: added
            CLI-->>Engineer: added with a key stored, key never shown, warning if a key flag was also given
        end
    end
```

Summary: interactive add first runs every check that does not need the key, so no key is asked for an add that cannot succeed. A piped name or address answer that fails its check stops the add at once with the usage error `prompt.answer_rejected` (exit 2), naming the prompt but never the value, because a misordered pipe can put a key there. The key is then read at the hidden prompt, or as one line from input when a script pipes it in, and asked again until it is one unbroken line. Aborting or reaching the end of piped input saves nothing; a blank answer, typed or piped, is rejected and asked again (AC-02); a rejected piped key line is not printed, so stderr stays clean. The store writes the entry with the key and the creation date atomically; a key flag given alongside is ignored with the "keys are saved only in interactive mode" warning.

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
        Note over Service,Store: persists profile without key, with creation date, atomic replace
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
        Store-->>Service: entries with key
        Service->>Service: derive key state per profile (Flow 6)
        Service-->>Client: names, addresses, key state, tail if stored and longer than 8
        Client-->>Caller: table or machine-readable output, no other key characters
    else resolve
        Caller->>Client: resolve, with any flags and env vars
        Client->>Service: resolve target (Flow 1)
        Service-->>Client: environment, key source, key state, chosen key
        Client->>Client: compute tail of the chosen key
        Client-->>Caller: identity, address, source, state, tail (none if 8 or fewer), invalid key gives source none and succeeds
    end
```

Summary: list and show load the file, derive each profile's key state and print stored, invalid or none, with the last 4 characters only for a stored key longer than 8 characters. The creation date is not shown. Resolve runs the same resolver as every command and shows the key source, the state and the tail of whichever key was chosen (same 8-character threshold for every source; an ad-hoc target's state is none); a profile with an invalid key and no key flag resolves successfully with source none.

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

### Flow 6: key state of a stored key (US-02, AC-14, AC-15)

```mermaid
sequenceDiagram
    participant Service as <service>
    participant Store as <data-store>
    Service->>Store: load profile entry
    Store-->>Service: name, address, key, creation date, other kept keys
    alt key blank or absent
        Service->>Service: state none, env var may fill in
    else key not text, or breaks the key rules after trimming
        Service->>Service: state invalid for this profile only
    else key passes the key rules
        Service->>Service: state stored, trimmed key usable (also when replaced or added by hand)
    end
    Note over Service: creation date missing or unreadable is ignored, never an error
    Note over Service: no key text goes to output, key values go only to the resolver (valid key) and the redactor (all keys)
```

Summary: the key state is derived in memory on every load. A blank or absent key means none. A key that is not text, or breaks the key rules after trimming, is invalid for that profile only, and the file still loads. Otherwise the trimmed key is stored and usable, whether the CLI saved it or it was replaced or added by hand. A missing or unreadable creation date is ignored.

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
        Service-->>Client: error with file and line, profile name and rule when known, no parser text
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

Summary: file problems are reported by file and line, plus the profile name and rule when known (a YAML syntax error has neither), never with the parser's own message, so a file that fails to parse cannot leak a key the run does not know. Otherwise every error and warning passes through the redactor, which removes each full key value known in this run (flag, env var, stored), including a key echoed back by the environment. The key-leak scan in CI checks all of these paths.

### Coverage

| User story | Flows |
|---|---|
| US-01 | Flow 2, Flow 3, Flow 6 (creation date) |
| US-02 | Flow 1, Flow 6 |
| US-03 | Flow 1 |
| US-04 | Flow 4, Cross-cutting: redaction |
| US-05 | Flow 5 |

| AC | Shown in |
|---|---|
| AC-01, AC-02 | Flow 2 (checks first, key prompt loop, piped input, abort branch) |
| AC-03 | Flow 3 |
| AC-04, AC-05, AC-06, AC-07 | Flow 1 (stored, flag, env var, no-key branches) |
| AC-08 | Flow 4 |
| AC-09 | Cross-cutting: redaction |
| AC-10 | Flow 5 |
| AC-11, AC-12 | Removed from the spec (binding dropped) |
| AC-14 | Flow 6, Flow 1 (invalid branch) |
| AC-15 | Flow 2 (write), Flow 6 (load), Flow 3 (flags-only write) |
| AC-13 | Non-runtime: architectural rule (ADR-0003, single resolver through `ResolveTarget`), verified in review; Flow 1 is the shared path |

**Flags for design:** Flows 3 to 6 and the cross-cutting redaction flow use the generic participants (`<client>` = command layer, `<service>` = resolver / profile store, `<data-store>` = saved profiles file, `<external-system>` = XME environment gateway). No new participants, no new ADR-worthy decisions. Data-model hint: the only persisted change is the optional `api_key` and `create_date` fields on the profile entry (Flows 2, 3, 5); no index concept applies (small YAML file, whole-file load).

## 7. Deployment view

<!-- N/A: reuses existing deployment unit, no infra change. The CLI ships as the existing GoReleaser binaries (darwin/linux/windows × amd64/arm64); the profile file it already creates now also holds keys. -->

## 8. Crosscutting concepts

| Concept | Convention | Where defined |
|---|---|---|
| Errors and exit codes | No usable key when calling the environment → Auth (3): `auth.key_missing` names the profile and lists the three ways to provide a key (re-add interactively, key flag, env var); `auth.key_invalid` names the profile, says its stored key is invalid, and lists re-adding the profile or the key flag (spec AC-07, AC-14); ad-hoc missing key stays Usage (2) `env.api_key_missing`; `env.api_key_unused` and `profile.credentials_not_discarded` removed | CLAUDE.md, here, ADR-0003 |
| Secrets in output | `Environment.APIKey` never serialized or formatted; one redactor removes every full key value known in this run (flag, env var, every stored key in the loaded file) from error and warning text, including text echoed by the environment, also in its Go-quoted and JSON-escaped forms; a stored `null` is not a key and a non-string stored value is redacted only at 6+ characters (contracts/cli.md §5). Profile-file errors (unreadable, malformed, rejected) never embed the YAML parser's message, which can quote part of a value: they report the file and line, plus the profile name and rule when known (a YAML syntax error has neither), so a file that fails to parse cannot leak a key the run does not know (spec AC-09). The 6+ character substring scan of QG-1 is the test check over all of this | here |
| Key tail | Last 4 characters in list, show and resolve data only; none for keys of 8 characters or fewer, for every key source (spec AC-08) | `config/key.go` |
| Key rules | Stored keys only: blank counts as no key (state none, the env var fills in); otherwise trim surrounding whitespace and reject any inner whitespace / control character (a stored key breaking these rules is invalid); per-run keys are used as given; each stored-key character is printable ASCII `0x21`–`0x7E` (spec §8 decision 2026-12-11) | spec AC-02, AC-05, AC-06, AC-14, §8 |
| Input modes | Key filled only by `Prompter.Secret` under `--interactive` (hidden prompt on a terminal, one line from input otherwise; end of input = abort, a blank answer is asked again), after all other add checks; `--api-key` on add is never saved and yields warning `profile.key_not_saved` (exit 0) in any mode | spec AC-01, AC-03 |
| Output contract | list/show/resolve gain a key object (state, tail; resolve adds source); `create_date` appears in no output; exact field names fixed at the `api` stage (contracts) | spec AC-08, AC-15 |
| File writes | Unchanged: temp file in `~/.xme-cli/`, fsync, rename; folder `0700`, file `0600`; v1 with optional `api_key` and `create_date`, unknown keys kept; every command first tightens an existing folder to `0700` (POSIX) and sweeps temp save files older than 10 s (the grace protects a live concurrent save) | env-profiles SAD §8 |
| Clock | `create_date` from `Deps.Now`, written as RFC 3339 UTC; never back-filled | root ADR-0002 (no globals), here |
| Key to gateway | Step 4 injects the chosen key through the generated client's request editor; header and scheme pending spec §8 | §11 |

## 9. Architecture decisions

| # | Title | Status | Section |
|---|---|---|---|
| 0001 | Retire the credential store and keep the key in the profile entry | Accepted | §4 |
| 0002 | Keep the stored key in the entry without a binding record | Accepted | §4 |
| 0003 | Choose the API key in the environment resolver | Accepted | §4 |

ADR files live under `docs/features/login/adr/NNNN-<title>.md`. Superseded elsewhere: env-profiles ADR-0002 (by 0001); root ADR-0004 token storage part and "secrets never stored in plain config files" (by spec §1 decision 2 and 0001).

## 10. Quality requirements

**QG-1. No key leakage**
- **When:** any profile or resolve command runs, in any format, on any path including file errors, rejected keys and environment responses that echo the key.
- **Then:** 0 occurrences of a test key (or any 6+ character substring of it) in stdout or stderr across the whole profile and resolve test suite, all formats, all error paths; the only allowed key characters are the last-4 tail in list, show and resolve data output (AC-08).
- **How verify:** test-suite key-leak scan in CI: a shared helper scans every testscript and unit-test output for the test key and its 6+ character substrings.

**QG-2. Right key for the profile**
- **When:** a stored key exists and `XME_API_KEY` is set, a stored key is invalid, or a key flag is given.
- **Then:** a valid stored key beats the environment variable; an invalid stored key is never presented and the environment variable does not fill in; the key flag overrides both (spec AC-04, AC-05, AC-14).
- **How verify:** table-driven resolver tests over every combination of flag, stored key (valid, blank, invalid, non-text, hand-replaced) and env var; testscript for the auth error text.

**QG-3. Compatibility and protection**
- **When:** an env-profiles v1 file or a file with stored keys is loaded, saved, or a save is interrupted.
- **Then:** 100% of env-profiles v1 fixture files load unchanged; the file stays at version 1, the key and the creation date are optional fields; a file with stored keys loads with 0 errors in this release and in the shipped env-profiles release. Profile folder owner-only (`0700`), every save writes the file and its temporary save file owner-only (`0600`), a file loosened by hand is tightened by the next save, not by reads; 0 leftover temporary files after an interrupted save is followed by any command.
- **How verify:** fixture tests in CI (incl. a file with keys loaded by the env-profiles loader at its shipped tag); permission + crash-recovery tests in CI on 3 OS/arch targets.

**QG-4. Overhead**
- **When:** any command resolves its key.
- **Then:** key resolution overhead p95 ≤ 20 ms per command (unchanged from env-profiles), no network.
- **How verify:** benchmark test in CI.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| A copied profile block or a hand-edited address sends the stored key to another environment (no binding, ADR-0002) | High | Documented residual risk (spec §3, §6.1); key tails in list output reveal the same key on two profiles; flagged to the security review; any user report reopens the binding non-goal (spec §7) | Security Lead |
| A script pipes a key into interactive add; the key may pass through scripts or their logs | Medium | Accepted (spec §3, clarify 2026-12-11); key never on a command line; documentation | CLI lead |
| Keys in a plain file are read by people, backups, dotfile managers or AI coding agents | High | Owner-only permissions; documented residual risk (spec §3, §6.1); security review | Security Lead |
| Windows has no POSIX modes; the file relies on the user-profile folder's default per-user access | Medium | Documented; permission tests skip Windows as in env-profiles | CLI lead |
| Redactor misses a key in a new output path added later (step 4 and beyond) | Medium | Shared key-leak scan helper required in every command group's tests | CLI lead |
| Breaking changes to the shipped env-profiles contract (`env.api_key_unused` removed, key fields added, `credentials_not_discarded` removed) | Low | Accepted in spec §1; changelog entry | CLI lead |
| Shipped env-profiles CLI rewrites a file with keys and keeps them (unknown keys preserved), but ignores them | Low | Intended: keys survive downgrade; the older CLI never presents them | CLI lead |
| Open architectural decision: request header and scheme for the API key, and key scope (environment, tenant or user) | Open question | Resolve before the step 4 (list tenants) spec; spec §8 row 1, default one header, one environment per key | CLI lead |
| Resolved: allowed key characters and tail counting | Low | Resolved in api 2026-12-11: printable ASCII 0x21–0x7E, contracts/cli.md §6 | CLI lead |
| Closed: items carried from env-profiles (error-reason pin table, `env.api_key_unused` AC now reversed, missing tests for env-profiles AC-10/11/16/18) | Closed | Closed by T12 (commit 937cc18, `internal/cli/errmap_test.go`); spec §8 row 7. Its T4-1 part (typed reason for a failed dry-run credentials check) no longer applies: ADR-0001 retires the credential store | CLI lead |
| Open architectural decision: partial or truncated key echoes in environment responses | Open question | Resolve before the step 4 (list tenants) spec; spec §8, default only full key values removed | CLI lead |
| Resolved: `--api-key` on profile commands that target no environment | Low | Resolved in api 2026-12-11: warning `profile.key_unused`, contracts/cli.md §3 | CLI lead |
| Open architectural decision: recognizable key prefix for secret scanners | Open question | Resolve before `sdd:tasks login`; spec §8 row 2 (due was before design, carried: affects docs and scanning only, not the architecture) | CLI lead |

**Accepted debt (acceptable in v1, plan to fix later):**
- No rotate or remove-key command; a key changes by re-adding the profile or editing the key text (spec §3).
- `internal/auth` stays an empty package until a non-key auth method is needed.

## 12. Glossary

| Term | Meaning |
|---|---|
| API key | Long-lived secret from the XME Admin UI that authenticates CLI calls (CONTEXT) |
| Stored API key, Invalid stored key, Key source, Key state, Creation date | As in CONTEXT |
| Key tail | The last 4 characters of a key, shown only for keys longer than 8 characters, for every key source (not yet in CONTEXT, run `/sdd:glossary login`) |
| Profile, Ad-hoc profile, Environment, Engineer, AI agent, CI pipeline | As in CONTEXT |
