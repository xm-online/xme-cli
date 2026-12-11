# Epic — login

> **Spec:** [spec.md](../spec.md) · **Design:** [sad.md](../sad.md) · **Data model:** [data-model.md](../data-model.md) · **API:** [contracts/cli.md](../contracts/cli.md) · **ADRs:** [adr/](../adr/)

## Goal

Saved profiles carry their own API key: an Engineer saves it once at the end of `profile add --interactive` (typed or piped), and every environment-targeting command gets its key from the resolver in the order key flag > stored key > `XME_API_KEY`, with the key never shown beyond its last 4 characters (spec §2).

## Scope

- **In:** `internal/config` (key rules, file fields, resolver, store), `internal/prompt` (hidden key input), `internal/output` (redactor), `internal/cli` and `internal/cli/profile` (key step, key output, auth errors, warnings), tests, CLAUDE.md and ADR-0004 updates. Surface: `cli` only (no `ui` layer).
- **Out (spec §3):** password login, tokens, client credentials; saving a key from a flag or in flags-only mode; rotate / login / logout commands; checking the key against the environment; OS secret store; key binding; showing the creation date; the step-4 gateway header.

## Task map

```mermaid
flowchart LR
    T1["T1 domain: stored key rules state and tail"]
    T2["T2 infra: profile file key and creation date fields"]
    T3["T3 app: retire credential store"]
    T4["T4 app: store add writes key and creation date"]
    T5["T5 app: resolver chooses the key"]
    T6["T6 ports: require key auth errors and flag help"]
    T7["T7 ports: prompter secret"]
    T8["T8 ports: key state in list show resolve"]
    T9["T9 ports: interactive add key step"]
    T10["T10 ports: redact known keys"]
    T11["T11 tests: key leak scan and login e2e"]
    T12["T12 tests: reason pin table and carried tests"]
    T13["T13 docs: docs claude md adr 0004 and carried rows"]
    T1 --> T2
    T2 --> T3
    T3 --> T4
    T2 --> T5
    T5 --> T6
    T3 --> T8
    T5 --> T8
    T4 --> T9
    T7 --> T9
    T8 --> T9
    T2 --> T10
    T6 --> T11
    T9 --> T11
    T10 --> T11
    T3 --> T12
    T6 --> T12
    T6 --> T13
    T10 --> T13
    T12 --> T13
```

- **Wave 1:** T1, T7
- **Wave 2:** T2
- **Wave 3:** T3, T5, T10
- **Wave 4:** T4, T6, T8
- **Wave 5:** T9, T12
- **Wave 6:** T11, T13

Lanes (overlapping `files_hint`, serialized by `implement`): `internal/config/file.go` (T2, T10), `internal/config/store.go` (T3, T4, T9), `internal/config/store_test.go` (T3, T4), `internal/config/errors.go` (T3, T5), `internal/cli/root.go` (T3, T4, T6, T10), `internal/cli/profile/remove.go` (T3, T8), `internal/cli/profile/add.go` (T4, T8, T9), `internal/cli/envtarget_test.go` (T6, T12), `internal/cli/profile/add_test.go` (T9, T12).

## Tasks

See [tracker.md](./tracker.md) for status. Machine contract: [tasks.json](../tasks.json).

| # | Task | Layer | Blocked by | DoD (short) |
|---|---|---|---|---|
| T1 | Add stored-key rules, key state and key tail in config | domain | — | Table-driven tests in internal/config/key_test.go pass for trimming, printable-ASCII rejection, blank→none, in… |
| T2 | Load and keep api_key and create_date in the v1 profile file; file errors without parser text | infra | T1 | file_test.go proves v1 fixtures load unchanged, per-profile key state on load (incl. non-string api_key) witho… |
| T3 | Retire CredentialStore and back remove --dry-run with the entry's key | app | T2 | CredentialStore, NoopCredentialStore, Deps.Creds and profile.credentials_not_discarded are gone; go build ./..… |
| T4 | Make ProfileStore.Add write the key and create_date from an injected clock | app | T3 | store_test.go proves Add writes name, base_url, the key only when given, and create_date in RFC 3339 UTC from… |
| T5 | Choose the key in config.Resolver: flag > stored > XME_API_KEY, with source and state | app | T2 | Table-driven resolver tests cover every combination of flag, stored key (valid, blank, invalid, non-text, hand… |
| T6 | Add RequireKey with auth.key_missing / auth.key_invalid and the new --api-key help text | ports | T5 | envtarget_test.go proves RequireKey returns Auth (exit 3) with reason auth.key_missing or auth.key_invalid, na… |
| T7 | Add Prompter.Secret: hidden prompt on a terminal, one line from piped input | ports | — | prompt_test.go proves Secret reads one line from non-terminal input, re-reads after a rejected or blank line,… |
| T8 | Show key state, tail and source in profile list, show and resolve; warn profile.key_unused | ports | T3, T5 | list/show/resolve tests and txtar scripts match contracts/cli.md §3.2, §3.3, §3.6 and §4 in table and JSON (st… |
| T9 | Add the key step to profile add --interactive and the profile.key_not_saved warning | ports | T4, T7, T8 | add_test.go and profile_add_key.txtar prove: checks run before the key prompt, blank/invalid keys are asked ag… |
| T10 | Redact every known key from errors, warnings and diagnostics | ports | T2 | redact_test.go and an Execute-level test prove that the full value of the flag key, XME_API_KEY and every stor… |
| T11 | Add the shared key-leak scan and end-to-end scripts for key resolution | tests | T6, T9, T10 | A testscript command (e.g. `keyleak <key>`) fails on any 6+ character substring of the key in the last stdout/… |
| T12 | Pin every error reason to its exit code and close the env-profiles carried test gaps | tests | T3, T6 | errmap_test.go pins every reason in contracts/cli.md §5 (env-profiles + login) to exit code and JSON code; tes… |
| T13 | Update CLAUDE.md, root ADR-0004, internal/auth doc and the carried open-question rows | docs | T6, T10, T12 | CLAUDE.md states stored keys, key order and the new/removed reasons; ADR-0004 marks the superseded parts; inte… |

## Risks / Hard rules

- Key leakage NFR: 0 occurrences of a test key or any 6+ character substring in stdout/stderr, all formats, all error paths; only the last-4 tail in list/show/resolve data (spec §6, QG-1). Enforced by T10 + T11.
- Key resolution overhead p95 ≤ 20 ms, no network (spec §6, QG-4): T5 keeps the latency test green.
- File stays v1, owner-only (`0700` / `0600`), atomic save, unknown keys preserved; a file with keys loads in the shipped env-profiles release (spec §6, QG-3): T2, T4.
- Ad-hoc runs never read the profile file (env-profiles AC-11): the redactor (T10) collects stored keys only from a file the run already loaded.
- Only `cli.ResolveTarget` resolves environments; only `RequireKey` turns "no usable key" into an auth error (CLAUDE.md, ADR-0003, spec AC-13).
- Open, not blocking: key prefix for secret scanners (spec §8 row 2, default none); partial key echoes (spec §8, default full values only); gateway header (step 4).
