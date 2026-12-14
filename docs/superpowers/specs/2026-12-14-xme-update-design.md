# `xme update` self-update design

Size: small change. Status: approved 2026-12-14.

## Intent

Developers who installed `xme` with `install.sh` (macOS, Linux) update it with one command instead of
re-running the curl pipe, and can check for a newer version without changing anything. Follows the
[install script design](2026-12-14-install-script-design.md).

## Goals, non-goals, anti-goals

- Goals: `xme update` (latest), `xme update --version X` (any version, downgrade allowed),
  `xme update --check` (report only); checksum-verified, atomic replace; works without a GitHub token.
- Non-goals: automatic or passive "new version available" notices (users run `--check`); Windows;
  Homebrew; container detection (images are rebuilt, documented in README); signing.
- Anti-goals: prompting for a password or invoking `sudo`; replacing a local dev build with a
  release silently; leaving a broken or partial binary; GitHub API rate limits breaking `--check` in CI.

## Approaches

- **A. Own Go code (picked).** Stdlib `net/http`, `archive/tar`, `compress/gzip`, `crypto/sha256`,
  `os.Rename`, mirroring `install.sh`. No new dependencies, no GitHub API, `httptest`-testable.
- B. `creativeprojects/go-selfupdate`: uses the GitHub API (60 req/h anonymous), large dependency tree.
- C. Own download + `minio/selfupdate` apply: its value is Windows, which is out of scope.
- Rejected earlier for the no-permission case: re-running via `sudo`, handing off to `install.sh`.

## Design

Command: top-level `xme update` (like `xme version`), one options struct
`{Version string; Check bool; Format output.Format}` and `runUpdate(deps, opts)`.

1. Refuse early:
   - OS not `darwin`/`linux` or arch not `amd64`/`arm64` (`runtime.GOOS/GOARCH`) →
     `clierr.Conflict`, reason `update.unsupported_platform`.
   - Current version is a dev build (`deps.Build.Version` has a `-dev` prerelease, e.g.
     `0.0.0-dev+abc`, `1.0.1-dev.3+abc`) → `clierr.Conflict`, reason `update.dev_build`, message
     points to `install.sh`. `--check` is exempt: it still reports, showing the dev version as-is.
2. Target version: `--version` (with or without `v`, must be valid semver, else `clierr.Usage`) or the
   latest, resolved from the redirect of `<base>/latest` (`.../tag/vX.Y.Z`), never the GitHub API.
   Base URL default `https://github.com/xm-online/xme-cli/releases`, injectable via `Deps` for tests.
3. `--check`: print and exit 0, no download.
   Table: `current 0.0.5, latest 0.0.6 (update available)` or `xme 0.0.5 is up to date`.
   JSON: `{"current":"0.0.5","latest":"0.0.6","update_available":true}`.
4. Target equals current → `xme 0.0.5 is up to date`, exit 0, nothing downloaded.
   Target older than current → warning `downgrading from 0.0.6 to 0.0.5` (stderr / `warnings`).
5. Download `xme_<ver>_<os>_<arch>.tar.gz` and `checksums.txt` from `<base>/download/v<ver>/`.
   404 → `clierr.NotFound`, reason `update.version_not_found`. Other HTTP/network errors → general (1).
6. Verify SHA-256 against the exact-name line in `checksums.txt`; missing line or mismatch →
   `clierr.Conflict`, reason `update.checksum_mismatch`; nothing changed.
7. Extract only the `xme` entry from the archive (size-capped read).
8. Replace: target path = `os.Executable()` resolved with `filepath.EvalSymlinks`. Write the new binary
   to a temp file in the same directory, `chmod 0755`, `os.Rename` over the target. Permission error
   (temp create or rename) → `clierr.Conflict`, reason `update.no_permission`, message
   `cannot replace <path>: permission denied; run: sudo xme update`. Temp file removed on any failure.
9. Success: `updated xme 0.0.5 → 0.0.6 (<path>)`; JSON `{"previous","current","path"}`.

Not destructive (reversible with `--version`), so no `--yes`/confirmation; `--check` serves as the dry run.

Tests: unit tests against an `httptest` fake release server (latest redirect, pinned, downgrade
warning, up to date, 404, checksum mismatch/missing, dev build refusal, `--check` table/JSON,
no-permission via a read-only temp dir, symlink target), with the executable path injected through
`Deps`. A testscript for flag validation and `--check` JSON shape. Docs: README Install/commands.

## Left to the builder

Package placement (`internal/cli/update/` group vs a file next to `version.go`, plus an
`internal/selfupdate` helper if it keeps the command thin), exact `Deps` field names for the base
URL and executable path, HTTP timeouts, archive size cap.
