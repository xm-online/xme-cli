# Endpoint index design

Size: small change. Status: approved 2026-12-14.

## Intent

One place to see every XME endpoint the CLI calls and which command uses it, without a second
copy of URLs that can drift.

## Approaches

- **A. Generated index from trimmed specs (picked).** Specs stay the source; `api/ENDPOINTS.md` is generated and checked by `make generate-check`.
- B. Hand-written Go registry of URL constants: readable, but duplicates the specs the generated clients use.
- C. One combined spec for all services: rejected earlier, breaks per-service layout.

## Design

1. `internal/api/services.go`: `var Services = map[string]string{"uaa": "/uaa", "config": "/config"}` (key = folder under `api/`). Wrappers take their prefix from it.
2. Each operation in a trimmed spec has `x-xme-commands: [<command>, ...]` (oapi-codegen ignores `x-` fields).
3. `tools/endpoints` reads `api/<service>/openapi.yaml` for each service in `Services`, writes `api/ENDPOINTS.md` table `Service | Method | Path | Operation | Commands`, sorted by service then path (then method).
4. An operation without `x-xme-commands` fails generation.
5. `go:generate` line in `internal/api/generate.go`; `make generate-check` enforces freshness.
6. CLAUDE.md: new endpoint = add it to the trimmed spec with `x-xme-commands`, run `make generate`.

Non-goal: tenant spec (full upstream, unused) until a tenant command adds `tenant` to `Services`.

Tests: table-driven generator tests over sample specs: rows, sort order, missing `x-xme-commands` error.
