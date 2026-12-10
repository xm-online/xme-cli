---
feature: env-profiles
date: "2026-12-10"
scope: "ded3145..HEAD (whole feature, 43 commits, 105 files; includes T27-T30)"
reviewers: ["sdd:reviewer stage-1+2 (clean context)"]
verdict: PASS
---

# Fourth review: env-profiles

## Scope

Whole feature diff `ded3145..HEAD` (105 files, +8868/-18), with focus on the T27-T30 fixes (`542332d..HEAD`, 15 files). On darwin arm64 these pass: `make test`, `make lint` (0 issues), `go test -race -count=1 ./internal/...`, `make test-latency` (p95 ≤ 7.8 ms against a 100 ms budget), and `GOOS=windows go vet ./...` (no longer required). The reviewer ran a built binary against a temporary HOME. Exit codes, `reason` values and JSON shapes match cli.md §3-§5. The API key never appeared in any output.

Trace: 24 of 24 ACs (there are no `added-by-fix` ACs) and 8 of 8 user stories trace through spec, sad §6, data-model, cli.md, tasks.json, code and tests. None drops out.

## Prior findings

| # | Resolved | Evidence |
|---|---|---|
| T3-5 (T27) | yes | store.go:176 returns an empty result, so remove.go:106 never prints "Would remove". remove_test.go:250-268 fails on the code before the fix. |
| T3-6 (T28) | yes | Single constant `output.WarnInsecureAddress = "profile.insecure_address"` (output.go:95). `env.insecure_address` no longer appears anywhere. Tested in target_test.go:11-32. |
| T3-7 (T29) | yes | resolve.go:67 has `json:"-" yaml:"-"`. resolve_test.go:254-279 checks that JSON and YAML output have no key. |
| T3-2 (T30) | yes | spec §6, the test plan, sad QG-3, _epic.md and ci.yml all say 3 targets. Spec §8 items are closed. T14 is marked superseded. |

## New findings

| # | Stage | Finding | Cite | AC / contract | Verdict |
|---|---|---|---|---|---|
| T4-1 | 1 | When the credentials check fails during a dry run, remove exits 1 with an untyped error and no `reason`. cli.md §3.5 and sad flow 2 do not list this outcome. The test does not check the exit code or kind. | internal/config/store.go:174-177; internal/cli/profile/remove.go:105-107; remove_test.go:250-268 | AC-08; cli.md §3.5 | Defer: spec §8, owner CLI lead, due before the step 3 (login) spec. It cannot happen until step 3, because the credential store is a no-op. |

## Notes (no action)

- GoReleaser and architecture-map.md:27 still release Windows and darwin-amd64 binaries, which no longer have CI coverage (.goreleaser.yaml:16). This matches the T30 de-scope: the binaries ship, but they are not part of the platform-coverage NFR.

## Gate result

**PASS.** No stage-1 finding is open. T4-1 is deferred with an owner and a due date, and its path cannot be reached in this step. The earlier spec §8 items for step 3 stay open.
