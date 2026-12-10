---
status: Accepted
owner: "Architect"
reviewers: []
updated_at: "2026-12-10"
feature_size: ""
ticket: ""
---

# 0003 — Generate the API client with oapi-codegen from specs converted to OpenAPI 3

- **Status:** Accepted
- **Date:** 2026-12-10
- **Deciders:** CLI lead, during the survey foundation session

## Context

The owner chose a generated API client with hand-written commands ([idea-brief §7](../idea-brief.md)). The upstream tenant API is published as Swagger 2.0 ([xm-commons swagger-tenant-spec.yaml](https://github.com/xm-online/xm-commons/blob/master/xm-commons-tenant-endpoint/src/main/resources/swagger-spec/tenant/swagger-tenant-spec.yaml)); other XME services expose OpenAPI 3 via springdoc. oapi-codegen reads OpenAPI 3 only.

## Decision drivers

- Adding a resource must be cheap (foundation goal)
- One generator for both Swagger 2.0 and OpenAPI 3 upstreams
- Generated code small and idiomatic enough to review

## Considered options

1. **oapi-codegen, with Swagger 2.0 converted to OpenAPI 3 by a small kin-openapi `openapi2conv` tool** — one generator for all specs.
2. **go-swagger directly on Swagger 2.0** — no conversion step, heavier generated code, poor fit for OpenAPI 3 services.
3. **Hand-written client** — no tooling, grows linearly with endpoints.

## Decision outcome

**Chosen:** Option 1. It covers both spec generations with one generator and keeps generated code lean.

## Consequences

**Positive**
- New service = vendor spec + one `go generate` directive
- Generator pinned via `go.mod` `tool` directives, reproducible in CI

**Negative**
- A conversion step that can mis-translate edge cases of Swagger 2.0
- Specs are vendored copies and can lag upstream

**Neutral**
- CI checks that `go generate ./...` produces no diff

## Links

- [architecture-map.md](../architecture-map.md) · [roadmap D1, D2](../roadmap.md)
