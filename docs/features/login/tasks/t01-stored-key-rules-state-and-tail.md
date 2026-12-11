---
id: T1
title: "Add stored-key rules, key state and key tail in config"
layer: "domain"
deps: []
blocks: ["T2"]
acs: ["AC-02", "AC-14"]
files_hint: ["internal/config/key.go", "internal/config/key_test.go"]
owner: "CLI lead"
estimate: "S"
context_budget: "S"
status: "todo"
---

<!-- Self-contained task. Every inlined chunk carries a provenance signature; the source always wins.
To the executing agent: work from what is inlined here. If a slice is insufficient, ambiguous, or
contradicts the code in front of you, open the named file for the full text and follow that.
Do not invent the missing part. -->

# T1 — Add stored-key rules, key state and key tail in config

## Place in the sequence

- **Blocked by:** nothing · **Blocks:** T2 — Load and keep api_key and create_date in the v1 profile file; file errors without parser text · **Wave:** 1.
- **Lane:** own lane.

## Why (user story)

> **As an** Engineer or AI agent **I want** commands that target a saved profile to use the key stored for it **so that** I only choose the profile, never the key.
>
> — `spec.md §4, US-02, verbatim` · full text: [spec.md](../spec.md)

It defines the pure rules that decide whether a stored key is usable (stored / invalid / none) and how much of a key may ever be shown.

## Inlined context

> `key.go` (new) key rules for stored keys (one unbroken line, trim), KeyState stored|invalid|none, Tail() last 4 (none if ≤ 8, any source)
>
> — `sad.md §5, internal/config/key.go, verbatim` · full text: [sad.md](../sad.md)

> **Stored API key:** after trimming surrounding whitespace and line breaks, 1 or more characters, each printable ASCII `0x21`–`0x7E` (no spaces, no control or non-ASCII characters) (spec AC-02, §8 decision 2026-12-11). On load: absent or blank → state `none`; not a string or failing the rule → `invalid` (that profile only); else `stored`.
> **Per-run key** (`--api-key`, `XME_API_KEY`): non-empty, used as given, no rule applied.
> **Tail:** last 4 characters (bytes, since stored keys are ASCII; a per-run key's tail is its last 4 runes), only when the key is longer than 8 characters, any source.
>
> — `contracts/cli.md §6, Value rules bullets 1-3, verbatim` · full text: [cli.md](../contracts/cli.md)

> Key rules | Stored keys only: blank counts as no key (state none, the env var fills in); otherwise trim surrounding whitespace and reject any inner whitespace / control character (a stored key breaking these rules is invalid); per-run keys are used as given
>
> — `sad.md §8, Key rules row, abridged` · full text: [sad.md](../sad.md)

> A blank or failing answer is rejected with "an API key is one unbroken line of printable characters" and asked again (spec AC-02)
>
> — `contracts/cli.md §3.1, step 3, abridged` · full text: [cli.md](../contracts/cli.md)

**Fallback:** insufficient or contradicted by the code → read the named file in full ([spec.md](../spec.md) · [sad.md](../sad.md) · [data-model.md](../data-model.md) · [contracts/cli.md](../contracts/cli.md) · [adr/](../adr/)) and follow it. Do not guess.

## Data delta

No DB changes. (No database in this repo; the profile file format is untouched by this task.)

## API contract

Internal — no API surface. The tail rule feeds `ProfileKey.tail` / `EnvironmentKey.tail` (contracts/cli.md §4), rendered by T9.

## Acceptance criteria

### AC-02 (US-01) — error

> **Given** an Engineer at the key prompt
> **When** the pasted key is blank or contains spaces, line breaks or control characters inside it (surrounding spaces and line breaks are removed first)
> **Then** the system rejects the key, asks for it again, and explains that a key is one unbroken line of characters
>
> — `spec.md §5, AC-02, verbatim` · full text: [spec.md](../spec.md)

### AC-14 (US-02) — error

> **Given** the entry of profile "dev" holds a stored key that breaks the key rules of AC-02 after the same trimming (edited by hand)
> **When** a command targets "dev" with no key flag, with or without the API key environment variable set
> **Then** the system does not present that key and the environment variable does not fill in; a command that calls the environment fails as an authentication problem, names the profile, says its stored key is invalid, and lists the remedies (re-add the profile with its key, or give a key with the key flag, which still wins over an invalid stored key); a blank stored key counts as no key (AC-06, AC-07 apply); other profiles keep working
>
> — `spec.md §5, AC-14, verbatim` · full text: [spec.md](../spec.md)

## Checklist

- [ ] Add `type KeyState string` with `KeyStored`, `KeyInvalid`, `KeyNone` — `internal/config/key.go`
- [ ] Add `ValidateStoredKey(s string) error` returning the AC-02 message for blank or rule-breaking input (used by the prompt in T8) — `internal/config/key.go`
- [ ] Add `StoredKey(raw string) (key string, state KeyState)`: trim surrounding whitespace and line breaks; blank → `none`; any byte outside `0x21`–`0x7E` → `invalid`; else `stored` with the trimmed key — `internal/config/key.go`
- [ ] Add `Tail(key string) string`: last 4 runes when the key has more than 8 runes, else empty — `internal/config/key.go`
- [ ] Table-driven tests incl. inner space, tab, newline, NUL, non-ASCII, exactly 8 and 9 characters — `internal/config/key_test.go`

## Edge cases

| Case | Behaviour |
|---|---|
| Key surrounded by spaces / trailing newline | trimmed, state `stored` |
| Blank or whitespace-only | state `none` (counts as no key, AC-14 last clause) |
| Inner space, line break, control or non-ASCII character | state `invalid`; `ValidateStoredKey` returns the AC-02 message |
| Key of exactly 8 characters | `Tail` returns empty |
| Key of 9+ characters | `Tail` returns the last 4 |

## Definition of Done

- [ ] Unit tests in `internal/config/key_test.go` pass
- [ ] No function in key.go returns or formats more than the 4-character tail
- [ ] lint + vet clean
