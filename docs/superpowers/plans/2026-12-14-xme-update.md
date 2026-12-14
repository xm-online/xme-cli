# xme update Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `xme update [--version X | --check]` replaces the running binary with a checksum-verified GitHub release, or reports whether one is newer.

**Architecture:** A cobra-free package `internal/selfupdate` does release lookup, download, verification, extraction and atomic replace. A command group `internal/cli/update` (`NewCmd(Deps)`, options struct, `runUpdate`) maps its results and sentinel errors to output and `clierr` types, and is wired in `internal/cli/root.go` like the other groups.

**Tech Stack:** Go stdlib (`net/http`, `archive/tar`, `compress/gzip`, `crypto/sha256`, `os`), `golang.org/x/mod/semver` (already in `go.mod` as indirect; becomes direct), cobra, testscript.

**Spec:** `docs/superpowers/specs/2026-12-14-xme-update-design.md`

## Global Constraints

- Release base default `https://github.com/xm-online/xme-cli/releases`; latest from the redirect of `<base>/latest` (Location ends `/tag/v<ver>`), never `api.github.com`.
- Assets: `<base>/download/v<ver>/xme_<ver>_<os>_<arch>.tar.gz` and `<base>/download/v<ver>/checksums.txt` (`<sha256>  <name>` lines); `<ver>` without `v`.
- Supported platforms: `darwin`/`linux` × `amd64`/`arm64`.
- Dev build = current version that is not valid semver (e.g. `test`) or whose prerelease starts with `dev` (`0.0.0-dev+abc`, `1.0.1-dev.3+abc`).
- Error mapping: unsupported platform → `clierr.Conflict` + reason `update.unsupported_platform`; dev build (not `--check`) → Conflict + `update.dev_build`; unknown version (404) → `clierr.NotFound` + `update.version_not_found`; checksum missing/mismatch → Conflict + `update.checksum_mismatch`; no write permission → Conflict + `update.no_permission` with message `cannot replace <path>: permission denied; run: sudo xme update`; bad `--version` or `--version` with `--check` → `clierr.Usage`; other network/HTTP errors → untyped (exit 1).
- Never prompt, never call `sudo`, no network on any command other than `xme update`.
- No `--yes`; not destructive.
- No new module dependencies beyond promoting `golang.org/x/mod` to direct.

## Review Focus

- `xme` reached through a symlink (e.g. `~/bin/xme -> /opt/xme/xme`) replaces the real file, keeps the link → `TestReplace_Symlink` (Task 2).
- Replace failure leaves no temp file behind and the old binary intact → `TestReplace_NoPermission` asserts dir contents unchanged (Task 2).
- `--version v1.2.3` and `1.2.3` are equivalent; `--version banana` is a usage error before any network call → `TestRun_VersionNormalized`, `TestRun_BadVersion` (Task 3).
- A redirect from `/latest` that does not contain `/tag/v` (repo with no releases lands on `/releases`) gives a clear error, not a panic or empty version → `TestLatest_NoRelease` (Task 1).
- An archive without an `xme` entry, or one larger than the cap, fails cleanly → `TestDownload_NoBinaryInArchive` (Task 1).

---

### Task 1: `internal/selfupdate`: versions, latest lookup, verified download

**Files:**
- Create: `internal/selfupdate/selfupdate.go`, `internal/selfupdate/version.go`
- Test: `internal/selfupdate/selfupdate_test.go`, `internal/selfupdate/version_test.go`
- Modify: `go.mod` (`golang.org/x/mod` direct, via `go mod tidy`)

**Interfaces:**
- Produces:
  - `const DefaultBaseURL = "https://github.com/xm-online/xme-cli/releases"`
  - `var ErrNotFound, ErrChecksum, ErrNoRelease = errors.New(...)` (sentinels, wrapped with `%w`)
  - `func Normalize(v string) (string, error)` → `"1.2.3"` for `"v1.2.3"`/`"1.2.3"`; error for invalid semver.
  - `func IsDev(v string) bool`
  - `func Compare(a, b string) int` (both without `v`, semver order)
  - `type Client struct { HTTP *http.Client; BaseURL string }` (nil HTTP → client with 60 s timeout; empty BaseURL → `DefaultBaseURL`)
  - `func (c Client) Latest(ctx context.Context) (string, error)` — GET `<base>/latest` without following redirects (`CheckRedirect` → `http.ErrUseLastResponse`), version from `Location` after the last `/tag/v`; no such Location → `ErrNoRelease`.
  - `func (c Client) Download(ctx context.Context, version, goos, goarch string) ([]byte, error)` — returns the verified `xme` binary bytes. 404 on archive or checksums → `ErrNotFound`; missing line or mismatch → `ErrChecksum`; reads capped at 200 MiB; archive without `xme` entry → error naming the archive.

- [ ] **Step 1: Write failing tests**

`version_test.go` table tests: `Normalize("v1.2.3")=="1.2.3"`, `Normalize("1.2.3")=="1.2.3"`, `Normalize("banana")` errors, `Normalize("1.2")` errors; `IsDev` true for `0.0.0-dev+abc`, `1.0.1-dev.3+abc`, `test`, false for `0.0.5`, `1.0.0-rc.1`; `Compare("0.0.6","0.0.5")==1`, `Compare("0.0.5","0.0.5")==0`, `Compare("0.0.10","0.0.9")==1`.

`selfupdate_test.go` with an `httptest` fake release server (same shape as `test/install/install_test.go`: tar.gz holding `xme` + `README.md`, GoReleaser `checksums.txt`):
- `TestLatest`: `/latest` 302 → `/tag/v0.0.6` → `"0.0.6"`.
- `TestLatest_NoRelease`: `/latest` 302 → `/releases` → `errors.Is(err, ErrNoRelease)`.
- `TestDownload`: returns bytes equal to the fake `xme` script for `linux/arm64`.
- `TestDownload_NotFound`: version `9.9.9` → `ErrNotFound`.
- `TestDownload_ChecksumMismatch` and `TestDownload_ChecksumMissing` → `ErrChecksum`.
- `TestDownload_NoBinaryInArchive`: archive with only `README.md` → error containing the archive name, not `ErrChecksum`.

- [ ] **Step 2: Run, expect FAIL**

Run: `go test ./internal/selfupdate/`
Expected: build failure (package empty / undefined symbols).

- [ ] **Step 3: Implement** the Interfaces above in `version.go` (semver via `golang.org/x/mod/semver`, adding/stripping the `v`) and `selfupdate.go`. Checksum check uses exact field match on the archive name.

- [ ] **Step 4: Run, expect PASS**

Run: `go mod tidy && go test ./internal/selfupdate/ && make lint`
Expected: ok, 0 lint issues, `go.mod` lists `golang.org/x/mod` without `// indirect`.

- [ ] **Step 5: Commit**

```bash
git add go.mod go.sum internal/selfupdate
git commit -m "feat(selfupdate): Add release lookup and verified download"
```

### Task 2: `internal/selfupdate`: atomic replace

**Files:**
- Modify: `internal/selfupdate/selfupdate.go` (or create `internal/selfupdate/replace.go`)
- Test: `internal/selfupdate/replace_test.go`

**Interfaces:**
- Produces:
  - `var ErrPermission = errors.New("permission denied")`
  - `func Replace(exe string, bin []byte) (string, error)` — resolves `exe` with `filepath.EvalSymlinks`, writes `bin` to `os.CreateTemp(dir, ".xme-update-*")`, `Chmod 0755`, `os.Rename` over the resolved path; returns the resolved path. Any `fs.ErrPermission` → error wrapping both `ErrPermission` and carrying the resolved path. Temp file removed on every failure path.

- [ ] **Step 1: Write failing tests**

- `TestReplace`: existing file `old` in temp dir → after `Replace`, contents equal `bin`, mode `0755`, returned path == file.
- `TestReplace_Symlink`: `link -> real`; `Replace(link, bin)` → `real` has `bin`, `link` is still a symlink to `real`, returned path == `real` (compare via `EvalSymlinks` of the temp root, macOS `/private` prefix).
- `TestReplace_NoPermission`: file in a dir chmod `0555` (skip when `os.Geteuid()==0`) → `errors.Is(err, ErrPermission)`, error text contains the path, old contents unchanged, directory listing unchanged (no `.xme-update-*`).

- [ ] **Step 2: Run, expect FAIL**

Run: `go test ./internal/selfupdate/ -run Replace`
Expected: build failure (`Replace` undefined).

- [ ] **Step 3: Implement `Replace`.**

- [ ] **Step 4: Run, expect PASS**

Run: `go test ./internal/selfupdate/ && make lint`
Expected: ok, 0 issues.

- [ ] **Step 5: Commit**

```bash
git add internal/selfupdate
git commit -m "feat(selfupdate): Replace the binary atomically"
```

### Task 3: `xme update` command, wiring, end-to-end script, docs

**Files:**
- Create: `internal/cli/update/update.go`, `internal/cli/update/update_test.go`
- Modify: `internal/cli/root.go` (new `cli.Deps` fields + `root.AddCommand(update.NewCmd(...))`)
- Modify: `internal/cli/cli_test.go` (`TestMain` passes `ReleaseBaseURL: os.Getenv("FAKE_RELEASES_URL")`; `setupFakeXME` adds a release server, sets `FAKE_RELEASES_URL`)
- Create: `internal/cli/testdata/script/update.txtar`
- Modify: `README.md` (command list / Install section: `xme update`, `--check`, `--version`, `sudo` hint)

**Interfaces:**
- Consumes: everything Task 1 and Task 2 produce.
- Produces:
  - `cli.Deps` new fields: `ReleaseBaseURL string` (empty → `selfupdate.DefaultBaseURL`), `Executable func() (string, error)` (nil → `os.Executable`).
  - `update.Deps{ Streams output.Streams; Version string; HTTPClient *http.Client; BaseURL string; Executable func() (string, error); Platform string /* "goos/goarch", empty → runtime */; Format func() output.Format }` and `func NewCmd(Deps) *cobra.Command`.
  - `type options struct { Version string; Check bool; Format output.Format }`, `func runUpdate(ctx context.Context, deps Deps, opts options) error`.
  - Flags: `--version string`, `--check bool`.
  - JSON shapes: check `{"current","latest","update_available"}`; update `{"previous","current","path","updated","warnings":[]}` (`updated:false` when already current).
  - Table lines: check `current 0.0.5, latest 0.0.6 (update available)` or `xme 0.0.5 is up to date`; update `updated xme 0.0.5 → 0.0.6 (<path>)` or `xme 0.0.5 is up to date`; downgrade warning code `update.downgrade`, message `downgrading from 0.0.6 to 0.0.5`.
  - `update_available` = not dev build and `Compare(latest, current) > 0`.

- [ ] **Step 1: Write failing unit tests** (`update_test.go`, fake release server as in Task 1, `Executable` → temp file, `Platform` set explicitly)

- `TestRun_UpdatesToLatest`: current `0.0.5`, latest `0.0.6` → temp exe has new bytes; stdout `updated xme 0.0.5 → 0.0.6 (<path>)`.
- `TestRun_UpToDate`: current `0.0.6` → stdout `xme 0.0.6 is up to date`, exe unchanged, no archive request.
- `TestRun_Downgrade`: `--version 0.0.5` from `0.0.6` → exe replaced; stderr contains `downgrading from 0.0.6 to 0.0.5`; JSON variant has `warnings[0].code == "update.downgrade"`.
- `TestRun_VersionNormalized`: `--version v0.0.6` == `0.0.6`.
- `TestRun_BadVersion`: `--version banana` → `clierr.ExitCode == 2`, server saw no request.
- `TestRun_CheckWithVersion`: both flags → exit 2.
- `TestRun_Check`: table and JSON for available / up to date; exe unchanged.
- `TestRun_CheckDevBuild`: current `0.0.0-dev+abc` → JSON `update_available:false`, exit 0.
- `TestRun_DevBuildRefused`: `xme update` with `0.0.0-dev+abc` → exit 5, `clierr.Reason == "update.dev_build"`.
- `TestRun_UnsupportedPlatform`: `Platform "windows/amd64"` → exit 5, reason `update.unsupported_platform`.
- `TestRun_VersionNotFound`: `--version 9.9.9` → exit 4, reason `update.version_not_found`.
- `TestRun_ChecksumMismatch`: → exit 5, reason `update.checksum_mismatch`, exe unchanged.
- `TestRun_NoPermission`: exe in a `0555` dir (skip as root) → exit 5, reason `update.no_permission`, message contains `run: sudo xme update`.

- [ ] **Step 2: Run, expect FAIL**

Run: `go test ./internal/cli/update/`
Expected: build failure (package missing).

- [ ] **Step 3: Implement** `internal/cli/update/update.go` per Interfaces and Global Constraints (flag validation first, then platform, then `--check` branch, then dev refusal, then target/compare/download/replace). Wire in `root.go` passing `deps.Build.Version`, `deps.HTTPClient`, `deps.ReleaseBaseURL`, `deps.Executable`, `g.Format`.

- [ ] **Step 4: Run unit tests, expect PASS**

Run: `go test ./internal/cli/update/`
Expected: ok.

- [ ] **Step 5: Write `update.txtar`** (Build version in testscript is `test`, a dev build):
- `exec xme update --check -o json` → stdout `"current":"test"`, `"latest":"1.2.3"`, `"update_available":false`.
- `! exec xme update` → exit 5 (`[exit 5]` via `! exec` + stderr `update.dev_build` in `-o json`).
- `! exec xme update --version banana` → stderr contains `--version`.
- `exec xme update --help` → stdout contains `--check` and `--version`.

Run: `go test ./internal/cli/ -run TestScripts/update`
Expected: PASS (after adding the fake release server to `setupFakeXME`).

- [ ] **Step 6: Docs** — README: `xme update`, `xme update --check` (JSON shape), `xme update --version X`, the `sudo xme update` case, dev builds refuse; error reasons added to the reasons list if README has one.

- [ ] **Step 7: Full verification**

Run: `make lint && make test`
Expected: 0 issues, all ok.

- [ ] **Step 8: Commit**

```bash
git add internal/cli/update internal/cli/root.go internal/cli/cli_test.go internal/cli/testdata/script/update.txtar README.md
git commit -m "feat(cli): Add xme update with --check and --version"
```
