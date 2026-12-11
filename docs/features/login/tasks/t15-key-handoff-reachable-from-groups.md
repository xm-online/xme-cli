---
id: T15
title: "Make the key hand-off reachable from command groups and align CLAUDE.md"
layer: "ports"
deps: []
acs: ["AC-07", "AC-13", "AC-14"]
files_hint: ["internal/cli/envkey/envkey.go", "internal/cli/envkey/envkey_test.go", "internal/cli/envtarget.go", "internal/cli/envtarget_test.go", "internal/cli/errmap_test.go", "CLAUDE.md", "docs/features/login/sad.md"]
owner: "CLI lead"
estimate: "S"
status: "done"
source: "review-2026-12-11 F2, F11"
---

# T15 — Make the key hand-off reachable from command groups

## Findings (source: [../_review/review-2026-12-11.md](../_review/review-2026-12-11.md))

- **F2 (stage 1, AC-13):** groups live in `internal/cli/<group>/` and cannot import `internal/cli` (import cycle: `cli` imports every group). So `cli.RequireKey` (and `cli.ResolveTarget`), which CLAUDE.md:32 tells groups to call, is unreachable. `TestResolveTarget` (`internal/cli/envtarget_test.go:39-110`) never asserts `APIKey` / `KeySource`.
- **F11 (low):** CLAUDE.md:37 says warnings go to stderr; with `-o json` they go to the stdout `warnings` array.

## Acceptance criteria

> **AC-13** Given a later command group (tenants, step 4) calls an environment, When it needs credentials, Then it receives the key chosen by these rules together with the resolved environment, and no command group reads a key from flags, variables or the file on its own
>
> **AC-07 / AC-14:** auth errors `auth.key_missing` / `auth.key_invalid` (exit 3) behave exactly as today.
>
> — `spec.md §5, verbatim / abridged`

## Decision (engine, from the review's two options)

- Move `RequireKey` and `ReasonKeyMissing` / `ReasonKeyInvalid` to a new **leaf** package `internal/cli/envkey` (`envkey.Require(env config.Environment) error`, `envkey.ReasonMissing`, `envkey.ReasonInvalid`), importing only `config` and `clierr`. Remove the `cli.RequireKey` copy (one way only); update callers/tests (`errmap_test.go`, `envtarget_test.go`).
- Environment-targeting groups receive `Target func(*cobra.Command) (config.Environment, error)` in their own `Deps`, wired in `root.go` to `cli.ResolveTarget`. No such group exists yet: document the rule; do not add `Target` to `profile.Deps` (profile commands do not call the environment).

## Checklist (tests first)

- [ ] `internal/cli/envkey/envkey_test.go`: the RequireKey table moved here (missing / invalid / present; names the profile; reasons and exit 3).
- [ ] Leaf test: `envkey` imports nothing from `github.com/xme-digital/xme-cli/internal/cli` except `clierr` (go/build or `go list -deps`, no network).
- [ ] `TestResolveTarget` asserts `APIKey` and `KeySource` for flag, stored, env and none.
- [ ] CLAUDE.md "Command shape": groups get `Target` via `Deps` (wired to `cli.ResolveTarget`) and check the key with `envkey.Require(env)`. CLAUDE.md "Errors": warnings go to stderr in table mode and to the `warnings` array in JSON. `sad.md` building-block line (envtarget.go / RequireKey, ~line 127) updated to the new package.

## Definition of Done

- [ ] `go test ./...`, `go vet ./...`, `golangci-lint run` clean; `grep -rn 'cli.RequireKey'` returns nothing outside history docs.
