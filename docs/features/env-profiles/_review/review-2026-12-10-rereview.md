---
feature: env-profiles
date: "2026-12-10"
scope: "b8814ee..HEAD (fix commits T16-T22 for review-2026-12-10.md)"
reviewers: ["sdd:reviewer stage-1+2 (clean context)"]
verdict: CHANGES REQUESTED
---

# Re-review — env-profiles fixes

## Scope

7 commits (588882c..b5b965f), tasks T16-T22. `make test`, `make lint`, `go test -race ./internal/...`, `GOOS=windows go vet ./...` and `make test-latency` pass on darwin. The reviewer reproduced the behaviour with a built binary in a temporary HOME.

## Prior findings

| # | Resolved | Evidence |
|---|---|---|
| 1 | yes | file.go:91-95; TestLoadRefusesInvalidAddress, TestLoadNormalizesHandEditedAddress |
| 2 | yes | store.go:156,189; use.go:92; remove.go:122; profile_upgrade_use_remove.txtar |
| 3 | yes | file.go:50,109; TestUnknownHomeIsRefusedNotWorkingDir; built binary with no HOME |
| 4 | partial | plain `user:pass@` is hidden; passwords containing `#?/` still leak (R1) |
| 6 | partial | retry is in, but the store test is weak (R2) and has not run on Windows (R3) |
| 7 | yes | latency build tag, built binary, 50 runs; caching gap (R6) |
| 10 | yes | architecture-map.md:72,83 |
| 14 | yes | TestResolveOverheadP95 |
| 15 | yes | spec.md:223 (cli.md:31 still stale, R5) |

## New findings

| # | Stage | Finding | Cite | AC / contract | Verdict |
|---|---|---|---|---|---|
| R1 | 2 (security) | `RedactAddress` cuts the authority at the first `/?#`, so a password containing those characters is printed in full: in the error message, and in the JSON warning on stdout | internal/config/profile.go:87-101; internal/cli/profile/use.go:49,51 | spec §6.1; AC-02, AC-11b | Deferred (spec §8, due before ship) |
| R2 | 2 | The concurrency test's remove step never writes ("stage" is never added), and write failures are accepted on every OS | internal/config/store_test.go:236-250 | NFR concurrent safety | Fix now |
| R3 | 2 | The Windows rename retry has never run on a Windows runner (branch not pushed) | internal/config/rename_windows.go | NFR platform coverage | Deferred (spec §8, due before ship) |
| R4 | 1 | A hand-edited address normalized on load is rewritten without the `profile.file_upgraded` notice | internal/config/file.go:95,102 | AC-05b | Deferred (spec §8, due before ship) |
| R5 | 1 | cli.md §5 and data-model.md do not list an invalid base_url or the unknown-home refusal; cli.md:31 still says the rename question is open | contracts/cli.md:31,309; data-model.md:94 | AC-05 | Fix now |
| R6 | 2 | `make test-latency` has no `-count=1`, so a cached result can stand in for a real measurement | Makefile:24 | NFR latency | Fix now |
| R7 | 1 (traceability) | `SDD-Task`/`SDD-AC` trailers in the 7 fix commits are not parsed (blank line before Co-Authored-By) | commits 588882c..b5b965f | n/a | Fix now (reword the unpushed commits) |

## Gate result

**CHANGES REQUESTED.** Fix-now items: R2, R5, R6, R7. Deferred items R1, R3 and R4 are in spec §8 and due before ship, so `sdd:ship` cannot pass while they are open.

## Follow-up

- R1 → T23, R5 → T24, R6 → T25, R4 → T26 (decision: reword AC-05b to cover older format versions only).
- R7: the 7 fix commits were reworded so the trailers form one parseable block (code trees unchanged).
- R2, R3: not scheduled in this pass; R3 stays in spec §8 (due before ship).
