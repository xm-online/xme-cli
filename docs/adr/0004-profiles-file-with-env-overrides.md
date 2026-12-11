---
status: Accepted
owner: "Architect"
reviewers: []
updated_at: "2026-12-10"
feature_size: ""
ticket: ""
---

# 0004 — Keep profiles in a YAML file, with env overrides

- **Status:** Accepted, superseded in part by [login ADR-0001](../features/login/adr/0001-retire-credential-store-and-keep-the-key-in-the-profile-entry.md) (keys are stored in the `0600` profile file; "secrets never stored in plain config files" no longer holds; see also login ADR-0002 and ADR-0003) and by [env-profiles ADR-0003](../features/env-profiles/adr/0003-store-saved-profiles-in-home-dot-folder-with-flag-first-precedence.md) (profile location `~/.xme-cli/`; explicit flags beat env vars; new `XME_BASE_URL`, `XME_API_KEY`, `--base-url`, `--api-key`)
- **Date:** 2026-12-10
- **Deciders:** CLI lead, during the survey foundation session

## Context

v1 includes named environment profiles and login for people plus env-var auth for agents and CI ([idea-brief §7](../idea-brief.md)). The CLI has no server-side datastore; its only persistence is local settings and credentials, and the format becomes a compatibility contract with every user's machine.

## Decision drivers

- Secrets never stored in plain config files on engineer laptops
- Agents and CI run headless
- Profiles readable and editable by hand

## Considered options

1. **YAML profiles in the user config dir + tokens in a separate `0600` file, env overrides (`XME_PROFILE`, `XME_TOKEN`, `XME_CLIENT_ID`, `XME_CLIENT_SECRET`)** — secure on laptops, works headless.
2. **Everything in one config file** — simplest, tokens in plain text.
3. **Viper-managed config with env binding** — less glue, global state and case-folded keys.

## Decision outcome

**Chosen:** Option 1. Keeps secrets out of the profiles file and works the same for headless runs.

## Consequences

**Positive**
- Env vars always win, so CI and agents need no files at all
- Tokens scoped per profile

**Negative**
- Passwords from the password grant are used once in memory and never stored

**Neutral**
- Config file has a `version` field for future migration

## Links

- [architecture-map.md](../architecture-map.md) · [roadmap D3, D4](../roadmap.md)
