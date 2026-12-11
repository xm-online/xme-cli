---
id: T25
title: "Align data-model and SAD with the file-error wording and the piped rejection branch"
layer: "docs"
deps: []
acs: ["AC-09"]
files_hint: ["docs/features/login/data-model.md", "docs/features/login/sad.md", "docs/features/login/contracts/api-sync-report.md"]
owner: "CLI lead"
estimate: "XS"
status: "todo"
source: "review-2026-12-11-3 S4"
---

# T25 — Finish R4 in data-model and SAD

## Finding (source: [../_review/review-2026-12-11-3.md](../_review/review-2026-12-11-3.md))

- **S4 (low):** `data-model.md:87` and `sad.md:118,356,370,406` still require "line, profile name and rule" for every file error; `cli.md:165` says "profile name and rule when known (a syntax error has neither)". sad Flow 2 has no branch for `prompt.answer_rejected`; `api-sync-report.md` does not list it.

## Checklist

- [ ] Reword the five places to match `contracts/cli.md` §5.
- [ ] Add "piped answer rejected → usage `prompt.answer_rejected`, exit 2" to sad Flow 2 and the coverage table.
- [ ] Add the reason to `contracts/api-sync-report.md`.

## Definition of Done

- [ ] No remaining "line, profile name and rule" without "when known" in `docs/features/login/`.
