# Install Script Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** One-command install and update of `xme` on macOS and Linux from GitHub Releases: `curl -fsSL https://github.com/xm-online/xme-cli/releases/latest/download/install.sh | sh`.

**Architecture:** POSIX `sh` script `install.sh` at the repo root, published as a release asset by GoReleaser. It resolves the version, downloads the GoReleaser archive and `checksums.txt`, verifies SHA-256 and installs the binary. Behaviour is tested from Go (`test/install/`) by running the script against an `httptest` fake release server; CI adds shellcheck, a smoke run against real snapshot archives, and a tag-triggered release job.

**Tech Stack:** POSIX sh, curl/wget, tar, sha256sum/shasum; Go `net/http/httptest`, `archive/tar`, `compress/gzip`, `os/exec`; GoReleaser v2; GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-14-install-script-design.md`

## Global Constraints

- Release base URL default: `https://github.com/xm-online/xme-cli/releases`; archive URL `<base>/download/v<ver>/xme_<ver>_<os>_<arch>.tar.gz`; checksums `<base>/download/v<ver>/checksums.txt`. `<ver>` has no `v`.
- Supported: `uname -s` `Darwin`→`darwin`, `Linux`→`linux`; `uname -m` `x86_64`/`amd64`→`amd64`, `arm64`/`aarch64`→`arm64`. Anything else: error, non-zero exit.
- Latest version is resolved from the redirect of `<base>/latest` (Location ends in `/tag/v<ver>`), never from `api.github.com`.
- Script must be POSIX `sh` (runs under dash on Ubuntu, busybox `sh` on Alpine); `shellcheck -s sh` clean.
- Nothing is installed unless the SHA-256 matches the `checksums.txt` line for the exact archive name.
- Documented env vars: `XME_VERSION` (with or without `v`), `XME_INSTALL_DIR`, `XME_DOWNLOAD_BASE`. Test-only, undocumented: `XME_SYSTEM_DIR` (default `/usr/local/bin`), `XME_SUDO` (default `sudo`), `XME_DOWNLOADER` (`curl`|`wget`, default: curl if present else wget).
- Go module path stays `github.com/xme-digital/xme-cli`; only the GoReleaser release owner becomes `xm-online`.
- Messages go to stderr; the final line on stdout is the output of `<dir>/xme version`.
- No push to `origin` and no tag creation in this plan; the user confirms those separately.

## Review Focus

- Re-running with a different version replaces the existing binary (update path) → `TestInstall_RerunReplaces` (Task 1).
- `XME_VERSION=v1.2.3` and `1.2.3` are equivalent → `TestInstall_VersionWithV` (Task 1).
- A version that does not exist (404) fails clearly and installs nothing → `TestInstall_UnknownVersion` (Task 1).
- `XME_INSTALL_DIR` that does not exist yet is created → covered by `TestInstall_PinnedVersion` using a non-existent nested dir (Task 1).
- `checksums.txt` without a line for the archive aborts like a mismatch → `TestInstall_ChecksumMissingEntry` (Task 1).

---

### Task 1: `install.sh` with pinned version, verification and explicit install dir

**Files:**
- Create: `install.sh` (executable, `#!/bin/sh`, `set -eu`)
- Create: `test/install/install_test.go` (package `install_test`)

**Interfaces:**
- Produces (test helpers, reused by Task 2):
  - `type release struct{ Version string; Files map[string][]byte }` and `newRelease(t *testing.T, version string, xmeScript string) release` building `xme_<ver>_<os>_<arch>.tar.gz` for all four os/arch pairs (tar.gz holding a single executable `xme` = `xmeScript`) plus a correct `checksums.txt` (`<sha256>  <name>` lines, GoReleaser format).
  - `serve(t *testing.T, rels ...release) *httptest.Server` serving `/download/v<ver>/<file>`, 404 otherwise, and `/latest` → 302 to `/tag/v<last rel version>`.
  - `fakeUname(t *testing.T, s, m string) string` returning a dir with an executable `uname` printing `s` for `-s` and `m` for `-m`.
  - `runInstall(t *testing.T, env map[string]string, pathPrefix ...string) (stdout, stderr string, code int)` running `sh ../../install.sh` with a minimal env (`HOME`=temp dir, `PATH`=prefixes + original `PATH`) plus `env`.
- Fake binary script for archives: `#!/bin/sh\necho "xme <ver>"`.

- [ ] **Step 1: Write the failing tests**

Table or separate tests, all with `XME_DOWNLOAD_BASE=<server URL>`:
- `TestInstall_PinnedVersion`: `XME_VERSION=1.2.3`, `XME_INSTALL_DIR=<tmp>/a/b/bin` (does not exist) → code 0, file `<tmp>/a/b/bin/xme` executable, stdout last line `xme 1.2.3`.
- `TestInstall_VersionWithV`: `XME_VERSION=v1.2.3` → same result as above.
- `TestInstall_RerunReplaces`: releases 1.2.3 and 1.3.0 on one server; install 1.2.3 then 1.3.0 into the same dir → second stdout `xme 1.3.0`, `<dir>/xme` prints `xme 1.3.0`.
- `TestInstall_ChecksumMismatch`: `checksums.txt` line for the current platform's archive has a wrong hash → code ≠ 0, stderr contains `checksum`, `<dir>/xme` does not exist.
- `TestInstall_ChecksumMissingEntry`: platform archive line removed from `checksums.txt` → code ≠ 0, stderr contains `checksum`, no `<dir>/xme`.
- `TestInstall_UnknownVersion`: `XME_VERSION=9.9.9` → code ≠ 0, stderr contains `9.9.9`, no `<dir>/xme`.
- `TestInstall_Platforms`: with `fakeUname` for (`Darwin`,`arm64`), (`Darwin`,`x86_64`), (`Linux`,`aarch64`), (`Linux`,`x86_64`), (`Linux`,`amd64`) → code 0 and the archive served for that pair was requested (assert via a request log in `serve`, or a distinct `xmeScript` per pair printing `xme 1.2.3 <os>/<arch>`).
- `TestInstall_UnsupportedPlatform`: (`FreeBSD`,`x86_64`) and (`Linux`,`armv7l`) → code ≠ 0, stderr contains `unsupported`.

Note: `TestInstall_Platforms` and the checksum tests must pick the archive name the script will request; with `fakeUname` the platform is fixed, so use it in every test rather than relying on the host.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./test/install/ -v`
Expected: FAIL (script missing, `sh: ../../install.sh: No such file`).

- [ ] **Step 3: Implement `install.sh`**

Functions (POSIX, no bash-isms): `detect_platform` (sets `os`, `arch`), `resolve_version` (only the `XME_VERSION` branch in this task; strip leading `v`), `fetch <url> <out>` (curl `-fsSL`; wget `-q -O`), `sha256_of <file>` (`sha256sum` else `shasum -a 256`, first field), `verify` (exact-name match on `checksums.txt`; `grep` with a fixed-string match on `  <name>$`), `install_bin <src> <dir>` (`mkdir -p`, copy to `<dir>/.xme.tmp.$$`, `chmod 755`, `mv -f` over `<dir>/xme` for an atomic replace). Temp dir via `mktemp -d`, removed by `trap ... EXIT`. Install dir in this task: `XME_INSTALL_DIR` required-else-`$XME_SYSTEM_DIR` placeholder (Task 2 replaces). Finish with `"$dir/xme" version`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./test/install/ -v` and `shellcheck -s sh install.sh`
Expected: PASS; shellcheck no output.

- [ ] **Step 5: Commit**

```bash
git add install.sh test/install/install_test.go
git commit -m "feat(install): Add install script with checksum verification"
```

### Task 2: Latest version, default install dir, wget fallback

**Files:**
- Modify: `install.sh`
- Modify: `test/install/install_test.go`

**Interfaces:**
- Consumes: `newRelease`, `serve`, `fakeUname`, `runInstall` from Task 1.
- Produces: final `install.sh` behaviour per Global Constraints.

- [ ] **Step 1: Write the failing tests**

- `TestInstall_Latest`: releases 1.2.3 and 1.3.0, `serve` redirects `/latest` → `/tag/v1.3.0`; no `XME_VERSION` → stdout last line `xme 1.3.0`.
- `TestInstall_DefaultDirWritable`: no `XME_INSTALL_DIR`, `XME_SYSTEM_DIR=<tmp writable dir>` → binary in that dir.
- `TestInstall_DefaultDirSudo`: `XME_SYSTEM_DIR=<tmp dir chmod 0555>`, `XME_SUDO=<fake sudo>` where fake sudo appends its args to `<tmp>/sudo.log` then runs them after `chmod u+w` on the target dir → binary in system dir, `sudo.log` non-empty. Skip when running as root (`os.Geteuid()==0`).
- `TestInstall_DefaultDirHomeFallback`: `XME_SYSTEM_DIR=<0555 dir>`, `XME_SUDO=xme-no-such-sudo` → binary in `$HOME/.local/bin`; stderr contains `.local/bin` and `PATH` (dir not on `PATH`). Skip as root.
- `TestInstall_Wget`: `XME_DOWNLOADER=wget`, no `XME_VERSION` → `xme 1.3.0`. `t.Skip` if `wget` not on `PATH`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./test/install/ -run 'Latest|DefaultDir|Wget' -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

- `resolve_version` without `XME_VERSION`: curl `-fsSLI -o /dev/null -w '%{url_effective}' <base>/latest`; wget `--spider -S` and the last `Location:` header; take the text after the last `/tag/v`; empty → error `cannot resolve latest version`.
- Install dir: `XME_INSTALL_DIR` → else `$XME_SYSTEM_DIR` if writable (`[ -w ]`) → else via `$XME_SUDO` when `command -v "$XME_SUDO"` succeeds (`sudo mkdir -p`, `sudo mv`, `sudo chmod`) → else `$HOME/.local/bin` plus a stderr hint `add $HOME/.local/bin to PATH` when it is not in `:$PATH:`.
- `XME_DOWNLOADER` selects the tool; default curl if `command -v curl` else wget, else error `curl or wget required`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./test/install/ -v && shellcheck -s sh install.sh`
Expected: PASS, no shellcheck output.

- [ ] **Step 5: Commit**

```bash
git add install.sh test/install/install_test.go
git commit -m "feat(install): Resolve latest version and choose default install dir"
```

### Task 3: Release pipeline, CI checks and docs

**Files:**
- Modify: `.goreleaser.yaml` (`release.github.owner: xm-online`, drop the "assumed" comment; add `release.extra_files: [{glob: ./install.sh}]`)
- Create: `scripts/install-smoke.sh` (bash)
- Modify: `Makefile` (target `install-smoke: ; ./scripts/install-smoke.sh`, add to `.PHONY`)
- Modify: `.github/workflows/ci.yml`
- Modify: `README.md` (Install section, Versioning and releases section)
- Modify: `docs/architecture-map.md:24,27,28,99`

**Interfaces:**
- Consumes: final `install.sh` (Task 2).

- [ ] **Step 1: Write `scripts/install-smoke.sh`**

`goreleaser release --snapshot --clean --skip=publish`; `ver=$(jq -r .version dist/metadata.json)`; copy `dist/*.tar.gz` and `dist/checksums.txt` into `<tmp>/srv/download/v$ver/`; run `XME_DOWNLOAD_BASE=file://<tmp>/srv XME_VERSION=$ver XME_INSTALL_DIR=<tmp>/bin sh install.sh` with `XME_DOWNLOADER=curl`; assert `<tmp>/bin/xme version` output contains `$ver`. This is the check that `install.sh` archive names match real GoReleaser output.

- [ ] **Step 2: Run it**

Run: `make install-smoke`
Expected: exit 0, prints the snapshot version (e.g. `0.0.4-dev+<sha>`).

- [ ] **Step 3: Update CI**

In `ci.yml`: in job `ci` add step `shellcheck -s sh install.sh` (shellcheck is preinstalled on `ubuntu-latest`). Add job `install-smoke` (matrix `ubuntu-latest`, `macos-latest`; checkout with `fetch-depth: 0`; setup-go; `goreleaser/goreleaser-action` with `install-only: true`; run `make install-smoke`). Add job `release`: `needs: [ci, test, install-smoke]`, `if: startsWith(github.ref, 'refs/tags/v')`, job-level `permissions: contents: write`, checkout `fetch-depth: 0`, setup-go, `goreleaser/goreleaser-action` with `args: release --clean`, `env: GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}`. Workflow-level permissions stay `contents: read`.

- [ ] **Step 4: Verify config**

Run: `goreleaser check` and `actionlint .github/workflows/ci.yml` (skip actionlint if not installed; then review YAML by eye)
Expected: both report no errors.

- [ ] **Step 5: Update docs**

README Install: the two curl commands from the spec (latest; `XME_VERSION=1.2.0`), env vars `XME_VERSION`, `XME_INSTALL_DIR`, default dir rules, re-run to update, Docker usage `RUN curl -fsSL .../install.sh | XME_VERSION=1.2.0 sh` (pin in images), note that `go install` does not work and building from source stays `make build`. README release section: pushing a `vX.Y.Z` tag publishes the release via CI. `docs/architecture-map.md`: module path `github.com/xme-digital/xme-cli`, repo and releases `github.com/xm-online/xme-cli` (synonyms, no rename); Release line mentions `install.sh` asset; CI line mentions shellcheck, install smoke, release on tags; delete the "assumed" bullet at line 99.

- [ ] **Step 6: Full verification**

Run: `make lint && make test && make install-smoke`
Expected: all pass.

- [ ] **Step 7: Commit**

```bash
git add .goreleaser.yaml scripts/install-smoke.sh Makefile .github/workflows/ci.yml README.md docs/architecture-map.md
git commit -m "ci: Publish releases with install.sh on tags, add install smoke and shellcheck"
```
