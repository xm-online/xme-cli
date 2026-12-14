# Endpoint index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Generated `api/ENDPOINTS.md` listing every endpoint the CLI calls.
**Architecture:** `api.Services` prefix map → `tools/endpoints` reads trimmed specs (`x-xme-commands`) → markdown table, wired into `go generate`.
**Tech Stack:** Go, go.yaml.in/yaml/v3.
**Spec:** `docs/superpowers/specs/2026-12-14-endpoint-index-design.md`

## Global Constraints
- Generator output is deterministic (sorted); `make generate-check` must pass.
- Header exactly `| Service | Method | Path | Operation | Commands |`; commands joined by `, `.

## Review Focus
1. Spec with several methods on one path → one row per method, methods upper-cased, stable order. Test in Task 1.
2. Empty `x-xme-commands: []` → treated as missing, error. Test in Task 1.

---

### Task 1: Service map, generator, index

**Files:** Create `internal/api/services.go`, `tools/endpoints/main.go`, `tools/endpoints/main_test.go`, `api/ENDPOINTS.md` (generated). Modify `internal/api/profileinfo.go`, `api/uaa/openapi.yaml`, `api/config/openapi.yaml`, `internal/api/generate.go`, `CLAUDE.md`.

**Interfaces:**
- `api.Services map[string]string` (service → path prefix).
- `tools/endpoints`: `func render(services map[string]string, readSpec func(service string) ([]byte, error)) (string, error)`; `main` flags `-api <dir> -out <file>`.

- [ ] Write failing tests `TestRender` (two services, rows sorted, multi-method path, commands joined) and `TestRenderMissingCommands` (missing and empty list → error naming service, method, path).
- [ ] Run `go test ./tools/endpoints/` → FAIL (undefined).
- [ ] Implement `render`; `main` reads `<api>/<service>/openapi.yaml`, imports `api.Services`.
- [ ] Run → PASS.
- [ ] Add `services.go`, use it in `profileinfo.go`; add `x-xme-commands: [info]` to both specs; add `go:generate` line; update CLAUDE.md; `make generate && make test && make lint && git add -A && make generate-check` → all pass.
- [ ] Commit `feat(api): Generate endpoint index from trimmed specs`.
