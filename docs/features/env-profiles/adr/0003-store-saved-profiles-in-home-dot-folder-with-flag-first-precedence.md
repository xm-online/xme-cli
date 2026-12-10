---
status: Accepted
owner: "XME CLI lead"
reviewers: ["Security Lead"]
updated_at: "2026-12-10"
feature_size: "S"
ticket: ""
---

# 0003 — Store saved profiles in a home dot-folder with flag-first precedence

- **Status:** Accepted
- **Date:** 2026-12-10
- **Deciders:** CLI lead, during specify / clarify (recorded in design)

## Context

Root ADR-0004 placed profiles in the OS user config directory and stated "env vars always win". During clarify the CLI lead decided saved profiles live in `~/.xme-cli/` on every OS, that an address can come from a flag or env var as an ad-hoc profile with an API key, and that explicit flags beat env vars. The file location and the env/flag contract are a compatibility contract with every user machine and every CI script.

## Decision drivers

- One predictable location across macOS, Linux and Windows (CLI lead decision, spec §1)
- Explicit per-command flags must win over ambient shell state (spec AC-13)
- CI and agents need no files (spec US-05, AC-11)

## Considered options

1. **`~/.xme-cli/config.yaml`, precedence `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current profile; API key via `XME_API_KEY` or `--api-key`, ad-hoc only** — chosen by the CLI lead.
2. **OS config directory per root ADR-0004, env vars over flags** — the original foundation decision.
3. **Fail when two sources conflict** — e.g. `--profile` with `--base-url` → usage error; considered and rejected in specify/clarify.

## Decision outcome

**Chosen:** Option 1. Matches the CLI lead's decisions, keeps explicit flags authoritative, and gives automation a file-free path.

## Consequences

**Positive**
- Same path on every OS, easy to document and to clean on shared runners
- Explicit flags are never overridden by forgotten env vars

**Negative**
- Not XDG-compliant on Linux and not the native location on macOS/Windows
- Precedence has five levels; mitigated by the diagnostic line naming the source and `profile resolve`

**Neutral**
- Supersedes in part root ADR-0004 (location and "env vars always win"); YAML format, `version` field and keychain for tokens remain. How `XME_TOKEN`, `XME_CLIENT_ID` and `XME_CLIENT_SECRET` fit the precedence and the identity binding is a step 3 decision (due before the step 3 spec). Root ADR-0004 is marked superseded in part; CLAUDE.md "Local state" and architecture-map are updated in the implementation change and by `/sdd:survey`.

## Links

- Spec: [[../spec.md]] §1 decisions, AC-11, AC-11b, AC-13, §8
- SAD: [[../sad.md]] §2, §4
- Related ADR: root [[../../../adr/0004-profiles-file-and-os-keychain]]
