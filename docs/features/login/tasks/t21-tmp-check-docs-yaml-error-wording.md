---
id: T21
title: "Make the temp-file check real, close env-profiles AC-16 rows, word the YAML error contract"
layer: "tests"
deps: []
acs: ["AC-09", "AC-10"]
files_hint: ["internal/cli/cli_test.go", "internal/cli/testdata/script/profile_add_key.txtar", "internal/cli/testdata/script/profile_remove.txtar", "docs/features/env-profiles/spec.md", "docs/features/login/contracts/cli.md", "docs/features/login/spec.md"]
owner: "CLI lead"
estimate: "XS"
status: "done"
source: "review-2026-12-11-2 R3, R4"
---

# T21 — Temp-file check, AC-16 rows, YAML error wording

## Findings (source: [../_review/review-2026-12-11-2.md](../_review/review-2026-12-11-2.md))

- **R3a (low):** `! exists $HOME/.xme-cli/config.yaml.tmp` (`profile_add_key.txtar:48`, `profile_remove.txtar:78`) can never fail: `Save` creates `.config-*.tmp`.
- **R3b (low):** `docs/features/env-profiles/spec.md:283-284` AC-16 test-plan rows not marked obsolete.
- **R4 (low, contract change decided):** syntax errors report file and line; contract and test plan say "file, line, profile name and rule". Reword to "profile name when known".

## Acceptance criteria

> **AC-10** ... removing a profile deletes its key together with the entry ...
>
> **AC-09 (part)** file errors report ... never the parser's text
>
> — `spec.md §5, abridged`

## Checklist (tests first)

- [ ] testscript command `dirfiles <dir> <name>...` asserting the exact entries of a folder; replace both vacuous checks.
- [ ] env-profiles rows 283-284 marked obsolete per login ADR-0002.
- [ ] login `contracts/cli.md` §5 and spec test-plan row AC-09: "profile name when known".

## Definition of Done

- [ ] `go test ./...`, `go vet ./...`, `golangci-lint run` clean.
