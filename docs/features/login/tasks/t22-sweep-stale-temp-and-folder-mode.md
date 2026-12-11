---
id: T22
title: "Sweep stale temp save files and keep the profile folder 0700"
layer: "infra"
deps: []
acs: ["AC-10"]
files_hint: ["internal/config/file.go", "internal/config/file_test.go", "internal/cli/testdata/script/profile_add_key.txtar"]
owner: "CLI lead"
estimate: "S"
status: "done"
source: "review-2026-12-11-3 S1, S7"
---

# T22 — No key left in a crash-left temp file; folder owner-only

## Finding (source: [../_review/review-2026-12-11-3.md](../_review/review-2026-12-11-3.md))

- **S1 (medium):** `Save` (`internal/config/file.go:206-217`) removes `.config-*.tmp` only in a `defer`. A save killed between `CreateTemp` and rename leaves the temp file with every stored key; no later command removes it.
- **S7 (low):** `os.MkdirAll(dir, 0o700)` (`file.go:203`) does not tighten an existing `0755` folder.

## Acceptance criteria

> **AC-10 (part)** no copy of the key is left in the profile folder
>
> **NFR File protection** profile folder `0700`, file and temp file `0600` on 100% of runs; 0 leftover temporary files after an interrupted save is followed by any command
>
> — `spec.md §5, §6, abridged`

## Fix direction

- After `MkdirAll`, `os.Chmod(dir, 0o700)` on POSIX.
- Before `CreateTemp`, remove `.config-*.tmp` entries older than a short grace period, so a concurrent writer's live file is not deleted.

## Checklist (tests first)

- [x] `file_test.go`: a stale `.config-*.tmp` holding a key is gone after `Save`; a fresh one (inside the grace period) is kept.
- [x] `file_test.go` (POSIX): a pre-existing `0755` folder is `0700` after `Save`.
- [x] txtar: seed a stale temp file with a key, run a write command, `dirfiles $HOME/.xme-cli config.yaml`, `keyleak`.

## Definition of Done

- [x] `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
