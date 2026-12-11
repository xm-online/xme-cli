---
status: Living
updated_at: "2026-12-11"
---

# Domain Context — xme-cli

## Glossary

- Ad-hoc profile — a profile built in memory for one command from an address given by flag or environment variable, never saved. NOT a saved profile in ~/.xme-cli/.
- AI agent — an automated assistant that runs xme on a person's behalf using flags only and machine-readable output. NOT an engineer (it never answers prompts).
- API key — a long-lived secret generated in the XME Admin UI that authenticates CLI calls to an environment (scope per environment, tenant or user still open, login spec §8); given per run by flag or environment variable, or stored on a saved profile. NOT a login password or a short-lived token (the CLI uses neither).
- CI pipeline — an unattended automated job that runs xme with flags and environment variables only and relies on exit codes. NOT an AI agent (no person behind each run).
- Creation date — the date a saved profile was added, recorded in its entry by every profile add and shown in no output. NOT the date its API key was issued in the XME Admin UI.
- Current profile — the profile a command uses when no profile is given by flag or environment variable. NOT the profile a given command actually ran against, which overrides can change.
- Engineer — a person on the XME team (ops, support, developer) who runs xme by hand and may use interactive prompts. NOT an end customer of the platform.
- Environment — one XME platform deployment (e.g. dev, stage, prod) reached through its own gateway address. NOT a tenant (a customer space inside an environment).
- Invalid stored key — a non-blank stored API key that breaks the key rules (one unbroken line of characters after trimming), never presented and not replaced by the API key environment variable. NOT a missing key (a blank or absent key counts as none).
- Key source — where the key a command uses came from: key flag, stored key, API key environment variable, or none. NOT the profile source (which flag or variable chose the profile).
- Key state — whether a saved profile holds a usable key: stored, invalid or none. NOT the key source of one command run.
- Profile — a named local entry that points the CLI at one environment through that environment's gateway base URL. NOT the environment itself (two profiles can point at the same environment).
- Stored API key — the API key held in a saved profile's entry, normally saved through interactive profile add or placed there by hand; it moves with the entry on rename, copy or address edit. NOT a per-run key from the key flag or the API key environment variable.
