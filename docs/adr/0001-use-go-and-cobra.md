---
status: Accepted
owner: "Architect"
reviewers: []
updated_at: "2026-12-10"
feature_size: ""
ticket: ""
---

# 0001 — Build the CLI in Go with Cobra

- **Status:** Accepted
- **Date:** 2026-12-10
- **Deciders:** CLI lead, during the survey foundation session

## Context

xme-cli is a new automation CLI for XME.digital used by engineers, AI agents and CI pipelines, and meant to grow into many command groups ([idea-brief §7](../idea-brief.md)). The language and command framework are the project's bones; changing them later is a rewrite.

## Decision drivers

- Single static binary per OS/arch: easy distribution to engineer laptops, agent sandboxes and CI runners
- Mature subcommand framework with help, completion and flag handling for a growing command tree
- Stated by the owner in the raw idea ([idea-brief §1](../idea-brief.md))

## Considered options

1. **Go + Cobra** — static binaries, de facto standard Go CLI framework (kubectl, gh, hugo).
2. **Go + urfave/cli** — lighter, less convention for deep command trees.
3. **Python + Typer** — fast to write, needs a runtime on every machine.

## Decision outcome

**Chosen:** Go + Cobra. Owner-stated, and it best fits the distribution and command-tree drivers.

## Consequences

**Positive**
- One binary per platform, no runtime dependency
- Shell completion and generated docs come with Cobra

**Negative**
- Cobra encourages package-level globals; avoided by convention ([ADR-0002](0002-internal-package-layout.md))

**Neutral**
- Go 1.27 toolchain required for contributors

## Links

- [idea-brief.md](../idea-brief.md) · [architecture-map.md](../architecture-map.md)
