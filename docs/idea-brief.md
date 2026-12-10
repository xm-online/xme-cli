---
status: Draft
owner: "XME CLI lead"
updated_at: "2026-12-10"
depth: "medium"
---

# Idea brief — xme-cli

## 1. Raw idea

We are building CLI automation tool for XME.digital. We will use Go and Cobra framework. There are will be following comands: 1) get list of tenants (skill should call REST API with authorization token) 2) create tenant (will require tenant name, tenant description, should allow to select list of services to enable for tenant) 3) suspend tenant (select tenant for suspension and suspend it)

## 2. Problem

Tenant operations on XME.digital (listing, creating with a chosen set of services, suspending) have no single scriptable entry point that engineers, AI agents and CI pipelines can all use. The deeper goal is a foundation: a tool to which further command groups can be added cheaply, with tenants as the first proof.

## 3. Users

- Engineers (ops / support / developers): run tenant operations by hand, need guided interactive input.
- AI agents: run the tool on people's behalf, need flags-only input and machine-readable output.
- CI/CD pipelines: run unattended, need flags-only input, non-interactive auth and reliable exit codes.

## 4. Why now

No external trigger (incident, deadline, contract) came up in the interview. The driver is strategic: lay down a reusable automation foundation before more command groups are needed.

## 5. Out of scope

- Customers / partners self-serve: external users add distribution, onboarding and permission-scoping work the internal goal does not need.
- Resources beyond tenants (users, services, configs) in v1: the foundation is proven on tenants first; other groups come later.
- Declarative manifest-driven apply: a strong fit for pipelines, deferred to a later version.
- A dedicated agent wrapper (skill / tool server) around the CLI: agents use flags-only mode with machine-readable output for now.

## 6. Risks

- Assumes the platform's REST API covers every v1 operation; false if listing available services, resuming a suspended tenant or safe retries of create are missing. Then v1 depends on another team's backend work.
- Separate modes (default flags-only, explicit `--interactive` for people) were chosen over prompts-as-fallback; the two input paths can drift apart unless every command is tested in both.
- v1 scope grew from 3 commands to login + environment profiles + 4 tenant commands + a shared core; the first release is slower in exchange for the foundation.
- Suspend is destructive and agents and scripts run it unattended; a wrong tenant id takes a tenant down.

## 7. Recommendation

Build `xme` as a foundation CLI: a client for the platform API generated from its published API spec, with hand-written commands on top. v1 ships login (interactive login for people, an environment-variable token or client credentials for agents and CI), named environment profiles, and tenant list / create (with service selection) / suspend / resume. Commands default to flags-only, `--interactive` turns on prompts, and suspend requires confirmation, `--yes` and `--dry-run`, with resume as the undo. Verify the API contract before building commands.

## 8. Open questions

- Which platform endpoints exist for list, create with services, suspend and resume, and is a published API spec available? (owner: CLI lead)
- Which interactive login flow does the platform's auth server support for a command-line client? (owner: CLI lead)
- How do `--interactive` and flags-only share one input path so they cannot drift? (owner: CLI lead, settled in the first command's spec)
