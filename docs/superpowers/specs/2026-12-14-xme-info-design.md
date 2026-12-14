# `xme info` design

Size: small change. Status: draft, awaiting approval.

## Intent

First command that calls an XME API. `xme info` shows, per platform service, the active Spring
profiles of the target environment, using that environment's API key. It proves the API-calling
plumbing (generated client, `X-Api-Key` auth, output, exit codes) and gives engineers, agents and CI
a quick "is this environment reachable and does my key work" check. `profile-info` is
permission-checked in XME, so 401/403 means the key is rejected.

## Goals / non-goals

- Goal: `xme info`, `xme info --profile <name>`, `xme info --base-url <url> --api-key <key>`; targeting
  only through `cli.ResolveTarget` + `envkey.Require` (no new flags).
- Goal: call `GET {base}/uaa/api/profile-info` and `GET {base}/config/api/profile-info` with
  `X-Api-Key`.
- Goal: always print the table, then exit non-zero if any call failed.
- Non-goal: real VERSION values (`/api/version` ignored; column shows `TODO`).
- Non-goal: other UAA/Config endpoints, retries, configurable service list.
- Anti-goal: exit 0 when the key is rejected.

## Approaches

- **A. Trimmed spec + generated client per service (picked).** Follows the `api/<service>/` rule,
  small, gives later UAA/Config commands an obvious home.
- B. One combined spec for both services: one package fewer, breaks per-service layout.
- C. Hand-written `net/http`: simplest, violates "clients are generated".

## Design

**Specs.** Downloaded upstream specs kept as reference only: `api/uaa/swagger.json` (Swagger 2.0),
`api/config/openapi.json` (OpenAPI 3.1, too new for oapi-codegen). Internal `host`/`servers`
addresses are stripped before commit. Hand-trimmed OpenAPI 3.0 specs used for generation:
`api/uaa/openapi.yaml`, `api/config/openapi.yaml`, each with only `GET /api/profile-info` returning
`ProfileInfoVM {activeProfiles: [string]}` and responses 200/401/403/404. No `specconv` step.

**Clients.** `internal/api/gen/uaa/`, `internal/api/gen/config/` (oapi-codegen config + generated
client, `go:generate` lines in `internal/api/generate.go`). Wrappers `internal/api/uaa.go`,
`internal/api/config.go`: server URL is `{base}/uaa` and `{base}/config`, a request editor adds
`X-Api-Key`, each returns `(activeProfiles []string, httpCode int, err error)`.

**Command.** New group `internal/cli/info/` with `NewCmd(Deps)`, added in `root.go`. `Deps`:
streams, `Target func(*cobra.Command) (config.Environment, error)`, and an API client factory.
One options struct (`Format`), one `runInfo(deps, opts)`. No interactive input (nothing to ask).

**Output, table** (stdout):

```
SERVICE  ACTIVE-PROFILES                  VERSION  HTTP-CODE
UAA      "prod","swagger","no-liquibase"  TODO     200
CONFIG   "prod","swagger"                 TODO     200
```

Failed call: ACTIVE-PROFILES and VERSION empty, HTTP-CODE shows the status.

**Output, JSON** (stdout):

```json
{"services":[{"service":"uaa","active_profiles":["prod"],"version":null,"http_code":200,"error":null}],"warnings":[]}
```

**Errors and exit codes.** Table/JSON is written first, then an error is returned (rendered to
stderr by `cli.Execute`):

- any service 401/403 → `clierr.Auth`, reason `auth.key_rejected` (call 4), exit 3;
- any other non-2xx or transport failure → untyped, exit 1;
- message names each failed service and its code or transport error.
- No key at all → `envkey.Require` fails before any call (existing behaviour, exit 3).

**WireMock.** Stubs for both endpoints: `admin-key` → 200 with sample profiles, other keys /
no key → 401, same pattern as the existing `uaa-account-*` stubs.

**Tests.** Table-driven unit tests for the wrappers and `runInfo` against an `httptest` server
(both 200, one 401, one 500, transport error); a testscript `info.txtar` for table, JSON and exit
codes.

## Calls made by me (check these)

1. Both calls run concurrently; rows are always in order UAA, CONFIG.
2. Transport failure (no HTTP response, e.g. DNS/timeout) shows `-` in HTTP-CODE and exits 1.
3. Mixed failure (one 401, one 500): exit 3, auth wins.
4. Auth failure reason: new `auth.key_rejected` (the existing `auth.key_invalid` means a corrupt
   stored key, a different thing).
5. Profiles are quoted and comma-joined in the table exactly as in the request; JSON keeps an array.
6. `version` is `null` in JSON, `TODO` in the table.
7. Request timeout 10 s per call.
8. UAA's extra `ribbonEnv` field is not in the trimmed spec.

## Left to the builder

oapi-codegen config details, wrapper naming, test fixture contents.
