---
id: T26
title: "Sweep stale temp files on every command, tighten the folder on reads, match names without glob"
layer: "infra"
deps: []
acs: ["AC-10", "AC-09"]
files_hint: ["internal/config/file.go", "internal/config/file_test.go", "internal/cli/root.go", "internal/cli/testdata/script/login_stale_temp.txtar", "docs/features/login/spec.md", "docs/features/login/contracts/cli.md", "docs/features/login/sad.md", "docs/features/login/data-model.md"]
owner: "CLI lead"
estimate: "S"
status: "done"
source: "review-2026-12-11-4 F1, F2, F4"
---

# T26 — Every command cleans up crash-left temp files; folder owner-only on reads

## Finding (source: [../_review/review-2026-12-11-4.md](../_review/review-2026-12-11-4.md))

- **F1 (stage 1):** `sweepStaleTemps` runs only in `Load` / `Save` (`internal/config/file.go:144,219`), so `version` and ad-hoc targets (`--base-url`, `XME_BASE_URL`) never sweep. `tightenDir` runs only in `Save` (`:218`), so read commands keep a `0755` folder. The 10 s grace is recorded only in a code comment.
- **F2 (stage 2):** `filepath.Glob(filepath.Join(dir, tempPattern))` (`file.go:262`) reads `[`, `*`, `?` in `dir` as pattern syntax; the sweep silently does nothing.
- **F4 (stage 2):** `login_stale_temp.txtar` seeds a test key but never runs `keyleak` (QG-1).

## Acceptance criteria

> **AC-10 (part)** no copy of the key is left in the profile folder
>
> **NFR File protection** profile folder `0700`, file and temp file `0600` on 100% of runs; 0 leftover temporary files after an interrupted save is followed by any command
>
> — `spec.md §5, §6, abridged`

## Fix direction

- Export one entry point (for example `config.Housekeep(dir)`) that tightens an existing folder and sweeps stale temp files; call it once from `cli.Execute` when the config dir is known, before the command runs. Keep it best effort (never fails a command).
- `sweepStaleTemps`: `os.ReadDir(dir)` + `filepath.Match(tempPattern, e.Name())` on base names.
- Record in spec §6 measurement, `contracts/cli.md`, sad §8 "File writes" and data-model "Writes": swept by every command once older than 10 s (grace protects a live concurrent save).

## Checklist (tests first)

- [x] `file_test.go`: sweep works when `dir` contains `[1]`.
- [x] `file_test.go` (POSIX): a pre-existing `0755` folder is `0700` after the housekeeping call without a save.
- [x] txtar: stale temp file is gone after `xme version` and after an ad-hoc `--base-url ... profile resolve`; `profile list` leaves the folder `0700`.
- [x] `login_stale_temp.txtar`: `keyleak` after each `exec`.

## Definition of Done

- [x] `go test ./...`, `go test -race ./...`, `go vet ./...`, `golangci-lint run` clean.
- [x] Docs record the 10 s grace and the every-command scope.
