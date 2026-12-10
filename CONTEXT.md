---
status: Living
updated_at: "2026-12-10"
---

# Domain Context — xme-cli

## Glossary

- AI agent — an automated assistant that runs xme on a person's behalf using flags only and machine-readable output. NOT an engineer (it never answers prompts).
- CI pipeline — an unattended automated job that runs xme with flags and environment variables only and relies on exit codes. NOT an AI agent (no person behind each run).
- Current profile — the profile a command uses when no profile is given by flag or environment variable. NOT the profile a given command actually ran against, which overrides can change.
- Engineer — a person on the XME team (ops, support, developer) who runs xme by hand and may use interactive prompts. NOT an end customer of the platform.
- Environment — one XME platform deployment (e.g. dev, stage, prod) reached through its own gateway address. NOT a tenant (a customer space inside an environment).
- Profile — a named local entry that points the CLI at one environment through that environment's gateway base URL. NOT the environment itself (two profiles can point at the same environment).
