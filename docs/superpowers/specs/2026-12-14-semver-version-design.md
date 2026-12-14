# Semver version design

Size: small change. Status: approved 2026-12-14.

## Intent

`xme version` shows a semantic version (`1.0.0`) instead of a commit hash. Today the repo has no
tags, so `git describe --always` falls back to the short commit.

## Approaches

- **A. Git tags (picked).** Release = `git tag vX.Y.Z`; matches GoReleaser and Go module conventions.
- B. `VERSION` file: always visible, but drifts from release tags that GoReleaser still uses.

## Design

Source: `git describe --tags --long --dirty --match 'v[0-9]*'`; tags that are not valid semver are ignored.

| Repo state | Version |
|---|---|
| on tag `v1.0.0`, clean | `1.0.0` |
| 3 commits after `v1.0.0` | `1.0.1-dev.3+abc1234` |
| 3 commits after `v1.1.0-rc.1` | `1.1.0-rc.1.dev.3+abc1234` |
| no tags | `0.0.0-dev+abc1234` |
| uncommitted changes | `.dirty` in build metadata: `1.0.0+dirty`, `1.0.1-dev.3+abc1234.dirty` |
| plain `go build` | `0.0.0-dev` |

1. `tools/version`: runs git, formats; pure formatter with table-driven tests.
2. Makefile: `VERSION ?= $(shell go run ./tools/version 2>/dev/null || echo 0.0.0-dev)`.
3. GoReleaser snapshot `version_template: "{{ incpatch .Version }}-dev+{{ .ShortCommit }}"`.
4. `cmd/xme` default `version = "0.0.0-dev"`. `xme version` output shape unchanged.
5. README "Releasing" section.

Non-goals: creating the first tag, automatic bumps, CI tag fetch (CI builds show `0.0.0-dev+<hash>`).
