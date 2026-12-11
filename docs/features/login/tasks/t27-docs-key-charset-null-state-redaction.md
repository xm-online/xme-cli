---
id: T27
title: "Align data-model, SAD and cli.md with the key character set, null key state and redaction rules"
layer: "docs"
deps: []
acs: ["AC-09", "AC-14"]
files_hint: ["docs/features/login/data-model.md", "docs/features/login/sad.md", "docs/features/login/contracts/cli.md"]
owner: "CLI lead"
estimate: "XS"
status: "todo"
source: "review-2026-12-11-4 F6"
---

# T27 — Docs match the code on key rules

## Finding (source: [../_review/review-2026-12-11-4.md](../_review/review-2026-12-11-4.md))

- `data-model.md:58` and `sad.md:412` still say "character set pending spec §8 (default printable ASCII)"; resolved as `0x21`–`0x7E` (cli.md §6).
- `data-model.md:58` and `contracts/cli.md:173` say "not a string → invalid"; code (`internal/config/file.go:46`) and cli.md §5 `:167` treat `api_key: null` as `none`.
- `sad.md:410` "Secrets in output" says "every stored key" with no mention of the Go-quoted / JSON-escaped forms or the skip for null and short non-text values (cli.md §5).

## Fix direction

- State the `0x21`–`0x7E` rule in data-model and sad §8.
- Add `null` to the `none` row in data-model and cli.md §6.
- Mirror cli.md §5 redaction rules in sad §8.

## Definition of Done

- [ ] No "pending" character-set wording left; `null` is `none` everywhere; sad §8 matches cli.md §5.
