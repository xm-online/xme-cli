# xme-cli

`xme` is a command-line interface for XME platform APIs. It is built for three kinds of users:

- **Engineers**: day-to-day work against dev, stage and prod environments.
- **AI agents**: flags-only input and a stable JSON output contract.
- **CI pipelines**: no implicit prompts, typed exit codes, keys from environment variables.

Status: early foundation, current release `v0.0.6`. Environment profiles, API key login, `xme info`, `xme features`, `xme config refresh`, semver versioning, the install script and `xme update` are shipped; tenant commands (list, suspend/resume, create) are next. See [docs/roadmap.md](docs/roadmap.md).

## Install

macOS and Linux (amd64, arm64):

```sh
curl -fsSL https://github.com/xm-online/xme-cli/releases/latest/download/install.sh | sh
```

The script downloads the release archive, checks it against the release's `checksums.txt` and
installs `xme` into `/usr/local/bin` (with `sudo` when that directory is not writable), or into
`~/.local/bin` when neither works.

Update an installed `xme` (or re-run the script):

```sh
xme update --check            # current vs latest, changes nothing (-o json: current, latest, update_available)
xme update                    # latest release, checksum-verified, atomic replace
xme update --version 1.2.0    # a specific version; older versions are allowed (warning)
sudo xme update               # when the binary is not writable, e.g. installed into /usr/local/bin with sudo
```

`xme update` never prompts or calls `sudo` itself, and refuses development builds (built from
source) and Windows. Releases before `v0.0.6` have no `xme update`: after
`xme update --version 0.0.5` (or older), update again with the install script. Docker images are updated by rebuilding them with a new `XME_VERSION`.

| Variable | Effect |
|---|---|
| `XME_VERSION` | version to install, e.g. `1.2.0` or `v1.2.0` (default: latest release) |
| `XME_INSTALL_DIR` | install directory |

Docker images: pin the version so rebuilds are reproducible, and download the script first so a
failed download fails the build (a plain `curl | sh` in `RUN` has no pipefail).

```dockerfile
RUN curl -fsSLo /tmp/install.sh https://github.com/xm-online/xme-cli/releases/latest/download/install.sh \
 && XME_VERSION=1.2.0 sh /tmp/install.sh && rm /tmp/install.sh
```

Inside containers use `XME_BASE_URL` and `XME_API_KEY` instead of saved profiles.

`go install github.com/xm-online/...` does not work (the Go module path is `github.com/xme-digital/xme-cli`).
From source (Go 1.27+):

```sh
make build            # binary at bin/xme
make install          # go install into $GOBIN
xme version
```

## Quick start

```sh
# Save an environment and its API key (generated in the XME Admin UI).
# The key is accepted only through the interactive prompt or a pipe, never from a flag.
xme profile add --interactive

# Or save an address only and provide the key per run
xme profile add dev https://dev.xme.example.com
XME_API_KEY=... xme --profile dev profile resolve

# Switch the current profile and inspect the target
xme profile use dev
xme profile resolve
xme profile list -o json

# Check the environment: active profiles of UAA and Config, called with the environment's key
xme info
xme --profile dev info -o json

# List the environment's features
xme features
xme features -o json

# Reload the tenant config after config changes
xme config refresh
xme config refresh --profile dev
```

`xme info` output; a failed call keeps its row and shows the HTTP code (`-` if no response):

```
SERVICE  ACTIVE-PROFILES                  VERSION  HTTP-CODE
UAA      "prod","swagger","no-liquibase"  TODO     200
CONFIG   "prod","swagger"                 TODO     200
```

The table is always printed; the command then exits 3 if any service answered 401/403 (`auth.key_rejected`), 1 for other failures. With `-o json` each service row carries `http_code` and `error` (`null` on success).

Piped (non-interactive) key setup, one answer per line: name, address, key:

```sh
printf 'dev\nhttps://dev.xme.example.com\n%s\n' "$KEY" | xme profile add --interactive
```

`xme features` output, sorted by key; CREATE_DATE comes from the feature's `createDate` parameter (UTC) and is empty when absent:

```
KEY                    NAME                                VERSION  CREATE_DATE           DESCRIPTION
function_mng           Function Management                 v1       2026-06-23T13:27:43Z  UI for crud operations with function declarations
public_ui_admin_pages  Administration pages for public ui  v1                             User management, client management + key management, maintenance page
```

It calls `GET /config/api/features`. On failure nothing is printed to stdout; exit 3 on 401/403 (`auth.key_rejected`), 4 on 404, 1 otherwise. JSON: `{"features":[{"key","name","version","create_date","description"}],"warnings":[]}` (`create_date` is `null` when absent).

`xme config refresh` calls `POST /config/api/profile/refresh` and waits for the answer (up to 60 s): `In Progress...` goes to stderr, then `DONE` to stdout. On failure nothing is printed to stdout; exit 3 on 401/403 (`auth.key_rejected`), 4 on 404, 1 otherwise (including the timeout). JSON: `{"status":"done","warnings":[]}`, without the progress line.

## Commands

| Command | Purpose |
|---|---|
| `xme config refresh` | Reload the environment's tenant config |
| `xme features` | Features of the environment: key, name, version, create date, description |
| `xme info` | Active profiles of the environment's UAA and Config services; non-zero exit if a call fails |
| `xme profile add <name> <base-url>` | Save a named environment (`--interactive` also stores a key) |
| `xme profile list` | List saved profiles |
| `xme profile show <name>` | Show one profile |
| `xme profile use <name>` | Make a profile current |
| `xme profile resolve` | Show the environment commands would target, without calling it |
| `xme profile remove <name>` | Remove a profile and its stored key (`--yes`, `--dry-run`) |
| `xme update` | Update xme to the latest release or `--version`; `--check` only reports |
| `xme version` | Semver version, commit and build date (`-o json` for machines) |
| `xme completion <shell>` | Shell completion script |

### Global flags

| Flag | Env | Meaning |
|---|---|---|
| `--profile` | `XME_PROFILE` | Saved profile to use |
| `--base-url` | `XME_BASE_URL` | Ad-hoc environment address (needs an API key) |
| `--api-key` | `XME_API_KEY` | API key for this run; prefer the env var, the flag is visible in shell history |
| `-o, --output` | | `table` (default) or `json` |
| `--interactive` | | Prompt for missing input instead of failing |
| `--no-color` | | Disable colored output |

## Environments and keys

Profiles live in `~/.xme-cli/config.yaml` (mode `0600`): name, address and, optionally, a stored API key. No keychain, no passwords stored.

Environment precedence: `--profile` > `--base-url` > `XME_BASE_URL` > `XME_PROFILE` > current profile.

Key precedence: `--api-key` > stored key > `XME_API_KEY` (env var used only when the profile has no stored key). Ad-hoc targets (`--base-url` / `XME_BASE_URL`) need `XME_API_KEY` or `--api-key`; that key is never saved.

## Scripting and CI

- **Never prompts implicitly.** Without `--interactive`, missing input fails with exit code 2.
- **Destructive commands** require `--yes` (or confirmation under `--interactive`) and support `--dry-run`.
- **Output:** data to stdout, diagnostics to stderr. `-o json` is a stable contract.
- **Errors** with `-o json` are written to stderr as:

  ```json
  {"error": {"code": "usage", "reason": "env.api_key_missing", "message": "..."}}
  ```

  Warnings go to the `warnings` array of the stdout envelope. Known keys are redacted from every error and warning.

| Exit code | Meaning |
|:---:|---|
| 0 | OK |
| 1 | General error |
| 2 | Usage error (bad or missing input) |
| 3 | Auth error (`auth.key_missing`, `auth.key_invalid`, `auth.key_rejected`) |
| 4 | Not found (`update.version_not_found`) |
| 5 | Conflict / failed precondition (`update.dev_build`, `update.unsupported_platform`, `update.checksum_mismatch`, `update.no_permission`) |

## Versioning and releases

Versions are [semver](https://semver.org) and come from git tags `vMAJOR.MINOR.PATCH` (optionally `-PRERELEASE`); `xme version` shows them without the `v`:

| Build from | `xme version` |
|---|---|
| tag `v1.0.0` | `1.0.0` |
| 3 commits after `v1.0.0` | `1.0.1-dev.3+abc1234` |
| no tag yet | `0.0.0-dev+abc1234` |
| uncommitted changes | `+dirty` / `.dirty` in build metadata |

Release:

```sh
git tag v1.0.0
git push origin v1.0.0
```

Pushing a `vX.Y.Z` tag runs the CI `release` job: GoReleaser publishes the GitHub release with the
archives, `checksums.txt` and `install.sh`. `make install-smoke` checks `install.sh` against local
snapshot archives (needs `goreleaser`, `jq`, `curl`).

`make build VERSION=1.2.3` overrides the computed version. A plain `go build` without the Makefile reports `0.0.0-dev`.

Tags are never moved once pushed; fix a bad release with a new patch version.

## Development

| Task | Command |
|---|---|
| Build | `make build` |
| Unit + CLI script tests | `make test` |
| Integration tests (real env, opt-in) | `make test-integration` |
| Vet + lint | `make lint` |
| Regenerate API clients | `make generate` |
| Check generated code is fresh | `make generate-check` |
| Release snapshot | `make snapshot` |

Layout:

```
cmd/xme/            entry point, exit code mapping
internal/cli/       root command, global flags, one sub-package per command group
internal/config/    profiles file + env overrides
internal/api/       wrappers over generated clients (internal/api/gen/<service>/)
internal/output/    table/JSON printers, error rendering
internal/prompt/    --interactive forms
api/<service>/      vendored upstream specs (reference) and trimmed openapi.yaml used for generation
api/ENDPOINTS.md    generated list of every XME endpoint the CLI calls
tools/specconv/     Swagger 2.0 → OpenAPI 3 converter
tools/endpoints/    generator of api/ENDPOINTS.md
tools/version/      semver build version from git tags (used by make build)
wiremock/           WireMock stubs of XME APIs for manual CLI testing
```

API clients are generated with oapi-codegen and committed; never edit them by hand. A new endpoint goes into the service's trimmed `api/<service>/openapi.yaml` with `x-xme-commands: [<command>]`, then `make generate` updates the clients and [api/ENDPOINTS.md](api/ENDPOINTS.md). Tests run against `httptest` fakes and testscript files in `internal/cli/testdata/script/`; no real network in `go test ./...`.

### CI

GitHub Actions (`.github/workflows/ci.yml`) runs on pushes to `main`, on `v*` tags, on pull requests and on manual runs (Actions tab, "Run workflow"). Runner minutes are paid, so the pipeline saves where it can:

| Situation | What runs |
|---|---|
| PR commit, push to `main` | `wip-check`, generate check, build, lint, Linux tests (amd64, arm64), install smoke |
| Draft PR or PR labeled `WIP` | only `wip-check`, which fails; everything else is skipped. "Ready for review" or removing the label starts the tests |
| `v*` tag | everything above, plus macOS tests and `release` (macOS does not block the release) |
| Manual run | everything above, plus macOS tests; use it to check macOS before tagging |
| Only `docs/**` or `*.md` changed | nothing (tag pushes always run) |
| New commit while a run is going | the older run of the same PR or branch is cancelled |

`wip-check` blocks merging WIP PRs only if it is a required check in the `main` branch protection. A docs-only PR then gets no checks at all, so it needs an admin merge or a change outside `docs/` and `*.md`.

### Manual testing with WireMock

`wiremock/` runs a local mock of the XME APIs (`/config/api/tenants`, `/config/api/features`, `/config/api/profile/refresh`, `/uaa/api/account`, `/{uaa,config}/api/profile-info`) in Docker on `http://localhost:9090`. Test API keys: `admin-key`, `user-a-key`, `user-b-key`.

```sh
docker compose -f wiremock/docker-compose.yml up -d
XME_API_KEY=admin-key xme --base-url http://localhost:9090 info      # 200 rows, exit 0
XME_API_KEY=user-a-key xme --base-url http://localhost:9090 info     # 403 rows, exit 3
XME_API_KEY=admin-key xme --base-url http://localhost:9090 features  # sample features, exit 0
docker compose -f wiremock/docker-compose.yml down
```

Endpoints, keys and how to add stubs: [wiremock/README.md](wiremock/README.md). Not used by `go test ./...`.

Contributor rules: [CLAUDE.md](CLAUDE.md). Architecture: [docs/architecture-map.md](docs/architecture-map.md), decisions in [docs/adr/](docs/adr/).
