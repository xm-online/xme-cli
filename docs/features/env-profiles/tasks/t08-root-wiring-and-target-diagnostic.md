---
id: T8
title: "Wire global flags, Deps and the shared target helper with its diagnostic line"
layer: "wiring"
deps: ["T3", "T5", "T6"]
blocks: ["T9", "T10", "T11", "T12", "T13", "T15"]
acs: ["AC-17", "AC-18"]
files_hint: ["internal/cli/root.go", "internal/cli/envtarget.go", "internal/cli/envtarget_test.go", "internal/cli/errmap.go", "internal/output/target.go", "internal/cli/profile/profile.go", "cmd/xme/main.go", "internal/cli/cli_test.go"]
owner: "<TBD lead>"
estimate: "M"
context_budget: "M"
status: "todo"
---

# T8 — Wire global flags, Deps and the shared target helper with its diagnostic line

## Place in the sequence

- **Blocked by:** T3 — Carry an error reason through clierr and render reason and warnings, T5 — Implement the profile store: add, list, get, set current, remove, T6 — Implement the environment resolver with flag-first precedence · **Blocks:** T9 — Implement `xme profile add <name> <base-url>`, T10 — Implement `xme profile list` and `xme profile show <name>`, T11 — Implement `xme profile use <name>` with override warning, T12 — Implement `xme profile remove <name>` with --yes and --dry-run, T13 — Implement `xme profile resolve`, T15 — Update CLAUDE.md for saved-profile location, env vars and error reasons · **Wave:** 4 (after its deps).
- **Lane:** shares `internal/cli/profile/profile.go`, `internal/cli/root.go` with T3, T9, T10, T11, T12, T13 — serialized.

## Why (user story)

> **As an** Engineer
> **I want** each table-mode command to tell me which profile, address and source it used
> **so that** I notice a wrong environment immediately.
>
> — `spec.md §4, US-07, verbatim` · full text: [spec.md](../spec.md)

> **As an** Engineer building a later command group
> **I want** one shared way to obtain the resolved environment
> **so that** new commands need no environment logic of their own and the profile format stays unchanged.
>
> — `spec.md §4, US-08, verbatim` · full text: [spec.md](../spec.md)

Gives every command one way to get the resolved environment and print where it ran; registers the empty `profile` group the command tasks extend.

## Inlined context

> **Chosen:** Option 1. Lazy resolver in `Deps` — root builds a `Resolver` from global flags and env vars; environment-targeting commands call `Resolve()` once through a shared helper. Laziness falls out of the design (nothing is read until `Resolve()` is called), it is trivially faked in tests, and command-level flag validation runs before resolution.
>
> — `adr/0001, Decision outcome + Option 1, abridged` · full text: [0001-resolve-environment-lazily-through-an-injected-resolver.md](../adr/0001-resolve-environment-lazily-through-an-injected-resolver.md)

> ├── cli/
> │   ├── root.go         + --base-url, --api-key persistent flags; builds Resolver + ProfileStore into Deps
> │   ├── envtarget.go    ResolveTarget(deps) helper: Resolve + table-mode diagnostic line
> │   └── profile/        add | list | show | use (switch) | remove | resolve
> └── output/
>     └── target.go       diagnostic line renderer (profile/ad-hoc · address · source, http warning)
>
> — `sad.md §5, internal decomposition, abridged` · full text: [sad.md](../sad.md)

> Every environment-targeting command (in step 2: `profile resolve` only renders it as data; later groups such as tenants print it) in **table** mode writes one line to stderr before its data:
>
> ```
> Target: dev (https://dev.xme.example.test) via --profile
> Target: ad-hoc (https://stage.xme.example.test/gw) via XME_BASE_URL
> ```
>
> plus, for an `http` address:
>
> ```
> Warning: http://dev.xme.example.test is not encrypted; credentials sent to it travel in plain text
> ```
>
> In **json** mode no diagnostic is written and the command's data output is unchanged.
>
> — `contracts/cli.md §2.2, verbatim` · full text: [cli.md](../contracts/cli.md)

> | Output | Data on stdout (`table`/`json`); target diagnostic and http warning on stderr in table mode only; nothing extra in JSON mode | spec AC-17, here |
> | Input modes | One options struct per profile command; `--interactive` fills missing name/address via prompts; `remove` needs confirmation / `--yes`, supports `--dry-run` | root ADR-0002, CLAUDE.md |
>
> — `sad.md §8, crosscutting rows Output + Input modes, verbatim` · full text: [sad.md](../sad.md)

> | Secrets | API key held in memory only, never written, never logged or printed; `--api-key` help text recommends `XME_API_KEY` | spec §6.1 |
>
> — `sad.md §8, crosscutting row Secrets, verbatim` · full text: [sad.md](../sad.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes.

## API contract

- Persistent flags: `--base-url <url>` (env `XME_BASE_URL`), `--api-key <key>` (env `XME_API_KEY`; help: "prefer XME_API_KEY; the flag is visible in shell history and process lists"); `--profile` help updated.
- Source display names: `--profile`, `--base-url`, `XME_BASE_URL`, `XME_PROFILE`, `current profile`.
- `config.Error` kind → `clierr` kind: usage→2, not_found→4, conflict→5, general→1; `reason` copied.

— `contracts/cli.md §2, §2.2, §5, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-17 — happy path

> **Given** an Engineer runs any environment-targeting command in table format
> **When** the command runs
> **Then** a diagnostic line names the profile (or "ad-hoc"), the address and the winning source, separate from the data, plus the unencrypted warning for an http address; in machine-readable format the data output is unchanged and no extra diagnostic appears
>
> — `spec.md §5, AC-17, verbatim` · full text: [spec.md](../spec.md)

### AC-18 — cross-context

> **Given** a later command group (login, tenants) runs
> **When** it needs an environment
> **Then** it receives the environment resolved by these rules and no command group resolves environments on its own
>
> — `spec.md §5, AC-18, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] `Deps` gains `Getenv func(string) string`, `HomeDir string` (or func), `Creds config.CredentialStore`, `Prompter`; main and `cli_test.go` pass real values (testscript sets `HOME`) — `internal/cli/root.go`, `cmd/xme/main.go`, `internal/cli/cli_test.go`
- [ ] `GlobalOptions` gains `BaseURL`, `APIKey`; register persistent flags with help text above — `internal/cli/root.go`
- [ ] `errmap.go`: convert `config.Error` to `clierr` with reason; applied in `Execute` — `internal/cli/errmap.go`
- [ ] `ResolveTarget(cmd, deps, g) (config.Environment, error)`: build `Sources`, resolve, table mode → `output.Target` line + http warning on stderr — `internal/cli/envtarget.go`, `internal/output/target.go`
- [ ] Empty `profile` group `NewCmd(deps, g)` added in `root.go` — `internal/cli/profile/profile.go`
- [ ] Unit tests for diagnostic rendering (saved, ad-hoc, http, json silent) and error mapping — `internal/cli/envtarget_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| json mode | no Target line, no warning on stderr |
| ad-hoc | line says `ad-hoc`, never the key |
| resolution fails | no Target line; error rendered by `Execute` with reason |

## Definition of Done

- [ ] Unit tests for diagnostic line and kind→exit mapping pass
- [ ] `xme --help` lists `--base-url` and `--api-key` (testscript)
- [ ] No command package resolves environments outside `ResolveTarget` (grep check in review)
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
