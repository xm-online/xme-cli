---
id: T4
title: "Load and atomically save the versioned profile file"
layer: "infra"
deps: ["T1"]
blocks: ["T5", "T6"]
acs: ["AC-05", "AC-05b"]
files_hint: ["internal/config/file.go", "internal/config/file_test.go", "internal/config/testdata/config/", "go.mod", "go.sum"]
owner: "<TBD lead>"
estimate: "M"
context_budget: "M"
status: "todo"
---

# T4 — Load and atomically save the versioned profile file

## Place in the sequence

- **Blocked by:** T1 — Add profile name and address rules with typed config errors · **Blocks:** T5 — Implement the profile store: add, list, get, set current, remove, T6 — Implement the environment resolver with flag-first precedence · **Wave:** 2 (after its deps).
- **Lane:** shares `go.mod`, `go.sum` with T7 — serialized.

## Why (user story)

> **As an** Engineer
> **I want** to list and inspect profiles and see which one is current
> **so that** I know where my commands will go.
>
> — `spec.md §4, US-02, verbatim` · full text: [spec.md](../spec.md)

Delivers the only persistence: format-v1 load with refusal rules, unknown-key preservation and atomic write, which every saved-profile read and write goes through.

## Inlined context

> | Case on read | Behaviour |
> |---|---|
> | File or folder absent | No saved profiles; nothing created until the first write |
> | `version` = current (1) | Use as is |
> | `version` < current (future) | Use as is, read-only; first CLI write saves in the current format and prints a one-line upgrade notice (spec AC-05b) |
> | `version` > current, malformed YAML, missing `version`, case-colliding names, unreadable file | Stop with an error naming the file and the problem (exit 1); never modify the file (spec AC-05) |
>
> — `data-model.md §Format versioning, verbatim` · full text: [data-model.md](../data-model.md)

> | *(unknown keys)* | any | preserved on rewrite | So a newer optional v1 field survives a write by an older v1.x CLI |
>
> — `data-model.md §Entities, profile_file + profile unknown keys, verbatim` · full text: [data-model.md](../data-model.md)

> | File writes | Write temp file in `~/.xme-cli/`, fsync, rename over target; folder `0700`, file `0600`; no lock (lost entries under parallel writes accepted, spec §1) | here |
>
> — `sad.md §8, crosscutting row File writes, verbatim` · full text: [sad.md](../sad.md)

> | Concurrent safety | 0 corrupted or partly written profile files across 5 parallel add/switch/remove operations (in-process) (lost entries accepted) | concurrency test in CI |
> | Format compatibility | 100% of per-format fixture files load with 0 errors in every v1.x CLI release | fixture tests in CI |
>
> — `spec.md §6, NFR rows Concurrent safety + Format compatibility, verbatim` · full text: [spec.md](../spec.md)

> - `testdata/config/v1-valid.yaml` — two profiles, current set (format-compatibility fixture, NFR "100% of per-format fixture files load").
> - `testdata/config/v1-unknown-keys.yaml` — unknown top-level and per-profile keys (preserve-on-rewrite test).
> - `testdata/config/v2-future.yaml`, `malformed.yaml`, `case-collision.yaml`, `dangling-current.yaml` — refusal / not-found cases.
>
> — `data-model.md §Test fixtures, abridged` · full text: [data-model.md](../data-model.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `profile_file.version` | integer | required, `1` for this format | added (read/write) |
| `profile_file.current` | string | optional; empty or the name of an existing profile (case-insensitive match) | added (read/write) |
| `profile_file.profiles` | list of `profile` | optional; absent = empty; insertion order | added (read/write) |
| `profile.name`, `profile.base_url` | string | see T1 | added (read/write) |

File `~/.xme-cli/config.yaml`; folder `0700`, file `0600`. Example:

```yaml
version: 1
current: dev
profiles:
  - name: dev
    base_url: https://dev.xme.example.test
```

— `data-model.md §Entities, profile_file + profile; §Format versioning, abridged` · full text: [data-model.md](../data-model.md)

## API contract

Internal — no CLI surface. Returns `config.Error` with these reasons (mapped by T8):

| `reason` | `code` | Exit | When |
|---|---|---|---|
| `profile.file_unreadable` | `error` | 1 | permission / IO error reading the file |
| `profile.file_malformed` | `error` | 1 | bad YAML, missing `version`, case-colliding names |
| `profile.file_version_unsupported` | `error` | 1 | `version` > 1 |
| `profile.file_write_failed` | `error` | 1 | temp write / fsync / rename failed; target file untouched |

— `contracts/cli.md §5, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-05 — error

> **Given** the profile file is unreadable, malformed, or was written by a newer xme version with an unknown format version
> **When** any role runs a command that reads saved profiles
> **Then** the system stops, names the file and the problem, and does not modify the file; a missing folder or file means no saved profiles, not an error
>
> — `spec.md §5, AC-05, verbatim` · full text: [spec.md](../spec.md)

### AC-05b — domain invariant

> **Given** a valid profile file in an older format version, or one edited by hand
> **When** a newer xme reads it
> **Then** the system uses it without changing it; the first change made through the CLI saves it in the current format and tells the user the file was upgraded
>
> — `spec.md §5, AC-05b, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add a YAML v3 dependency (`go.yaml.in/yaml/v3` or `gopkg.in/yaml.v3`) — `go.mod`
- [ ] `File` model keeping `yaml.Node` for unknown keys at file and profile level — `internal/config/file.go`
- [ ] `Load(dir) (*File, error)`: absent → empty; refuse per the table with path in message; validate names via T1 incl. case collisions — `internal/config/file.go`
- [ ] `Save(dir, *File) (upgraded bool, err error)`: mkdir `0700`, temp file in same dir, fsync, rename, `0600`; writes `version: 1` — `internal/config/file.go`
- [ ] Fixtures from data-model §Test fixtures + format-compat test, preserve-unknown-keys test, 50-goroutine concurrency integrity test — `internal/config/file_test.go`, `internal/config/testdata/config/`

## Edge cases

| Case | Behaviour |
|---|---|
| folder exists, file absent | empty set, nothing created |
| `version: 2` | `profile.file_version_unsupported`, path named, file bytes unchanged |
| no `version` key / invalid YAML | `profile.file_malformed`, file unchanged |
| `dev` and `Dev` both in file | `profile.file_malformed` naming both names |
| file not readable (permissions) | `profile.file_unreadable` |
| rename fails | `profile.file_write_failed`, original file intact, temp file cleaned up |
| 5 parallel saves | file always parses; lost entries accepted |

## Definition of Done

- [ ] Fixture tests load every `v1-*` fixture with 0 errors
- [ ] Refusal tests prove the file bytes are unchanged
- [ ] Concurrency test: 0 corrupted files across 5 parallel in-process writers
- [ ] Unknown keys survive a load → save round trip
- [ ] every Hard Rule inlined above still holds
- [ ] `make lint` + `make test` clean
