---
id: T9
title: "Add the key step to profile add --interactive and the profile.key_not_saved warning"
layer: "ports"
deps: ["T4", "T7", "T8"]
blocks: ["T11"]
acs: ["AC-01", "AC-02", "AC-03", "AC-15"]
files_hint: ["internal/cli/profile/add.go", "internal/cli/profile/add_test.go", "internal/config/store.go", "internal/cli/testdata/script/profile_add.txtar", "internal/cli/testdata/script/profile_add_key.txtar"]
owner: "CLI lead"
estimate: "M"
context_budget: "M"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T9 — Add the key step to profile add --interactive and the profile.key_not_saved warning

## Place in the sequence

- **Blocked by:** T4 — Make ProfileStore.Add write the key and create_date from an injected clock, T7 — Add Prompter.Secret: hidden prompt on a terminal, one line from piped input, T8 — Show key state, tail and source in profile list, show and resolve; warn profile.key_unused · **Blocks:** T11 — Add the shared key-leak scan and end-to-end scripts for key resolution · **Wave:** 5.
- **Lane:** shares `internal/config/store.go` with T3; shares `internal/cli/profile/add.go` +1 with T4; shares `internal/cli/profile/add.go` with T8; shares `internal/cli/profile/add_test.go` with T12 — serialized.

## Why (user story)

> **As an** Engineer (interactive, with the API key from XME Admin UI entered right after the name and address) or AI agent (flags-only, without a key) **I want** to add a profile whose entry records when it was added **so that** later commands against that profile authenticate without me handling the key again.
>
> — `spec.md §4, US-01, verbatim` · full text: [spec.md](../spec.md)

It is the only way a key enters the file: the last step of interactive add.

## Inlined context

> CLI->>Store: check name, address, duplicate name, file readable
> alt any check fails → rejection as in env-profiles; error, no key asked, nothing saved
> else checks pass → loop until the key passes the key rules: key (hidden prompt on a terminal, one line from input otherwise) / key (trimmed), or abort or end of input
>   alt aborted or end of input → nothing saved
>   else key accepted → add profile with key; added with a key stored, key never shown, warning if a key flag was also given
>
> — `sad.md §6, Flow 2, abridged` · full text: [sad.md](../sad.md)

> Spec §1 decision 3 is an explicit exception: the key is filled only by the interactive prompt (typed or piped), never by a flag
>
> — `sad.md §2, Conventions bullet 2, verbatim` · full text: [sad.md](../sad.md)

> **Hard rule:**
> 0 occurrences of a test key (or any 6+ character substring of it) in stdout or stderr across the whole profile and resolve test suite, all formats, all error paths; the only allowed key characters are the last-4 tail in list, show and resolve data output (AC-08)
>
> — `spec.md §6, NFR Key leakage, verbatim` · full text: [spec.md](../spec.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

| Field | Type | Constraints | Change |
|---|---|---|---|
| `api_key` | string | optional; written only by interactive add, trimmed, one unbroken line | added. Absent or blank → key state `none`. Non-string or breaking the key rules after trimming → `invalid` for this profile only; the file still loads (spec AC-14). Hand-replaced or hand-added text that passes the rules → `stored` (spec AC-15) |
| `create_date` | string, RFC 3339 UTC timestamp | optional; written by every add (interactive and flags-only) from `Deps.Now` | added. Never back-filled for older entries; missing or unparsable → ignored, never an error; appears in no output (spec AC-15) |
| *(unknown keys)* | any | preserved on rewrite | unchanged |

— `data-model.md §Entities, profile, abridged` · full text: [data-model.md](../data-model.md)

## API contract

> **Flags-only:** unchanged behaviour; the entry is written with `create_date` and no key. `--api-key` given → still succeeds, warning `profile.key_not_saved` (spec AC-03). `XME_API_KEY` set → no warning.
> **`--interactive`:** 1. name and address prompts as before; 2. all checks that do not need the key run first: name, address, case-insensitive duplicate, file readable — any failure → the env-profiles error, the key is never asked; 3. key step, always shown; 4. abort or end of piped input → nothing saved, exit 1, untyped; 5. write name, address, key and `create_date`, atomically; 6. `--api-key` given as well → ignored, warning `profile.key_not_saved`.
> Table: `Added profile "dev" (https://dev.xme.example.test) with a stored key, now current`. The key and its tail are not printed here. JSON: `Profile` gains `key`.
> Warning text: "API keys are saved only by `profile add --interactive`; --api-key was not saved".
>
> — `contracts/cli.md §3.1 + §5 warning codes, abridged` · full text: [cli.md](../contracts/cli.md)

## Acceptance criteria

### AC-01 (US-01) — happy path

> **Given** an Engineer adding profile "dev" in interactive mode
> **When** they give the name, then the address, then paste the API key at the hidden key prompt
> **Then** the system saves the profile with its key, confirms the profile was added with a key stored, and never shows the key on screen; interactive add does not finish without a key (an empty answer is asked again, per AC-02); the hidden key prompt is always shown in interactive mode, even when the name and address were given up front, and a key given by flag is never saved (the same warning as AC-03 is returned); a key piped on input instead of typed is accepted the same way; the name, address, duplicate-name and file checks run before the key prompt, so no key is asked for an add that cannot succeed; aborting at the key prompt saves nothing
>
> — `spec.md §5, AC-01, verbatim` · full text: [spec.md](../spec.md)

### AC-02 (US-01) — error

> **Given** an Engineer at the key prompt
> **When** the pasted key is blank or contains spaces, line breaks or control characters inside it (surrounding spaces and line breaks are removed first)
> **Then** the system rejects the key, asks for it again, and explains that a key is one unbroken line of characters
>
> — `spec.md §5, AC-02, verbatim` · full text: [spec.md](../spec.md)

### AC-03 (US-01) — domain invariant

> **Given** an Engineer or AI agent adding a profile in flags-only mode
> **When** the command runs
> **Then** the system saves the profile without a key and offers no way to pass a key for saving; when a key was offered by the key flag, the command still succeeds and returns a warning, also in machine-readable output, that keys are saved only in interactive mode; a set API key environment variable does not trigger that warning
>
> — `spec.md §5, AC-03, verbatim` · full text: [spec.md](../spec.md)

### AC-15 (US-01) — domain invariant

> **Given** an Engineer or AI agent adds a profile, in interactive or flags-only mode
> **When** the profile is saved
> **Then** add writes only the name, the address, the key when one was saved, and the date and time the profile was added (UTC); other keys already present in an entry are kept on rewrite, as in env-profiles; the date appears in no output, is never filled in for entries saved before this release, and a missing or unreadable date is ignored, never an error; a key replaced or added by hand in an entry counts as a stored key and is used when it meets the key rules of AC-02 after the same trimming, otherwise AC-14 applies
>
> — `spec.md §5, AC-15, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add a store pre-check (e.g. `ProfileStore.CheckAdd(name, rawURL) error`: name, address, duplicate, file readable; no write) — `internal/config/store.go`
- [ ] `fillInteractive`: after name/address, call the pre-check, then `Prompter.Secret("API key (from XME Admin UI)", config.ValidateStoredKey)`; store the trimmed key in the options struct (interactive-only field, never bound to a flag) — `internal/cli/profile/add.go`
- [ ] `runAdd`: pass the key to `Add`; add `profile.key_not_saved` when `Sources().APIKeyFlag != ""` in any mode; table text "with a stored key" when a key was saved — `internal/cli/profile/add.go`
- [ ] Unit tests with `prompt.Fake` + txtar for typed-equivalent and piped keys, abort, duplicate before prompt, flags-only with `--api-key` and with `XME_API_KEY` — `add_test.go`, `testdata/script/profile_add_key.txtar`, update `profile_add.txtar`

## Edge cases

| Case | Behaviour |
|---|---|
| Duplicate name under `--interactive` | `profile.name_taken`, key prompt never shown |
| Name and address given as arguments with `--interactive` | key prompt still shown |
| Blank or inner-space key | rejected with the AC-02 message, asked again |
| End of piped input / Ctrl+C at key step | exit 1, untyped, nothing saved, no temp file |
| `--api-key` with `--interactive` | prompt still shown; flag value ignored and never saved; warning `profile.key_not_saved` |
| Flags-only with `XME_API_KEY` set | saved without key, no warning |

## Definition of Done

- [ ] `add_test.go` and `profile_add_key.txtar` pass
- [ ] the test key never appears in stdout/stderr of any add scenario
- [ ] every Hard Rule inlined above still holds
- [ ] lint + vet clean
