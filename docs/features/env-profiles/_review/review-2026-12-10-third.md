---
feature: env-profiles
date: "2026-12-10"
scope: "ded3145..HEAD (whole feature, 37 commits, 103 files; includes T23-T26)"
reviewers: ["sdd:reviewer stage-1+2 (clean context)"]
verdict: CHANGES REQUESTED
---

# Third review: env-profiles

## Scope

Whole feature diff `ded3145..HEAD` (103 files, +8652/-18). On darwin these pass: `make test`, `make lint` (0 issues), `GOOS=windows go vet ./...`, `go test -race -count=1 ./internal/...`, `make test-latency`, and a Windows arm64 test compile. The reviewer used a built binary in a temporary HOME to reproduce the behaviour.

Trace: all 24 ACs in §5 (AC-01..AC-18 plus the b/c variants) and all 8 user stories in §4 trace through sad §6, data-model, cli.md, tasks.json, code and tests. No AC dropped out.

## Prior findings

| # | Resolved | Evidence |
|---|---|---|
| R1 | partial | `/?#` cases hidden (profile.go:92-131, profile_test.go:147-156, use_test.go:34). The `@`+`/` case is T3-4 below, dismissed. |
| R2 | no | store_test.go:236-250 is unchanged. Dismissed below (T3-1). |
| R3 | no | Branch not pushed. Resolved by de-scope (T3-2). |
| R4 | yes | spec.md:118, data-model.md:93, file.go:102,154, profile_handedit_no_upgrade_notice.txtar |
| R5 | yes | cli.md:31,308-309,314; data-model.md:91,95 |
| R6 | yes | Makefile:24 `-count=1` |
| R7 | yes | trailers parse for a4002ae..d2bb52a |

## New findings

| # | Stage | Finding | Cite | AC / contract | Verdict |
|---|---|---|---|---|---|
| T3-1 | 2 | The concurrency test's remove step never writes ("stage" is never added), and `file_write_failed` is accepted on every OS | internal/config/store_test.go:236-250 | NFR concurrent safety | Not an issue (owner decision, no reason recorded) |
| T3-2 | 1 | Platform-coverage NFR cannot pass: the Windows rename retry has never run on Windows, and `macos-13` is retired | .github/workflows/ci.yml:51; internal/config/rename_windows.go:13-16 | NFR platform coverage; spec §8 #5, R3 | De-scope: drop Windows and macOS amd64 from the NFR (spec change) → T30 |
| T3-3 | 2 | `--interactive` hangs when stdin is not a terminal or is at EOF (`profile add` and `profile remove` with `</dev/null`) | internal/prompt/huh.go:21-25 | AC-01b, AC-08 | Not an issue (owner decision, no reason recorded) |
| T3-4 | 2 | Redaction leaks part of a password that contains both `@` and `/` | internal/config/profile.go:101-103 | AC-02, AC-11b | Not an issue: addresses never carry a user or password, only host and path (owner). Go's url.Parse also reads the example as host `b` with path `/s3cret@h…` |
| T3-5 | 2 | When `Has()` fails during a dry run, remove prints "Would remove…" with `credentials_stored:false` and then exits 1 | internal/cli/profile/remove.go:105-112; internal/config/store.go:174-177 | AC-08 | Fix now → T27 |
| T3-6 | 2 | The Target helper emits `env.insecure_address`, but the contract code is `profile.insecure_address` | internal/output/target.go:22 | AC-17; cli.md:316 | Fix now → T28 |
| T3-7 | 2 | `Environment.APIKey` has no `json:"-"`/`yaml:"-"` tag, so marshalling an Environment would print the key | internal/config/resolve.go:64-68 | AC-11, AC-15; spec §6.1 | Fix now → T29 |

## Gate result

**CHANGES REQUESTED.** Fix-now tasks: T27, T28, T29, plus the T30 spec de-scope that closes the stage-1 platform finding. Spec §8 items for step 3 (#8, #9, #11-#13) stay open. They are not due before ship.
