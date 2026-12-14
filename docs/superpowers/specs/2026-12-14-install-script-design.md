# Install script design

Size: small change. Status: approved 2026-12-14.

## Intent

Developers on macOS and Linux, and remote Linux servers, install and update `xme` with one command,
without Go or a package manager. Re-running the command updates in place. Docker image builds use
the same script with a pinned version.

```sh
curl -fsSL https://github.com/xm-online/xme-cli/releases/latest/download/install.sh | sh
curl -fsSL https://github.com/xm-online/xme-cli/releases/latest/download/install.sh | XME_VERSION=1.2.0 sh
```

## Goals, non-goals

- Goals: macOS and Linux, amd64 and arm64; latest or pinned version; checksum-verified; works in CI
  and Docker builds without a GitHub token.
- Non-goals (now): `xme update` self-update (next step), Homebrew, a published Docker image, Windows,
  code signing.
- Anti-goals: installing an unverified binary; depending on a third-party installer service; failing
  in CI because of GitHub API rate limits.

## Constraints

- Repo and releases: public `github.com/xm-online/xme-cli` (git remote `origin`).
- Go module path stays `github.com/xme-digital/xme-cli` (xme-digital, xm-online, xme are synonyms;
  rename not needed). Consequence: `go install github.com/xm-online/xme-cli/...` does not work; the
  install script is the supported install path.
- Archives already produced by GoReleaser: `xme_<version>_<os>_<arch>.tar.gz` (version without `v`)
  and `checksums.txt`.
- macOS: files fetched by `curl` carry no quarantine attribute, so unsigned binaries run.

## Approaches

- **A. Hand-written POSIX `sh` script, attached to each release (picked).** No dependencies beyond
  `curl`/`wget`, `tar` and a SHA-256 tool.
- B. godownloader-generated script: project archived.
- C. Hosted installer service (e.g. `i.jpillora.com`): third-party dependency on every install.
- D. `eget`/`ubi`: needs another tool installed first.
- (Earlier rejected for this scope: Homebrew tap, deb/rpm repositories, `go install`.)

## Design

`install.sh` in the repo root, published with each release via GoReleaser `release.extra_files`.

1. Detect OS via `uname -s` (`Darwin` → `darwin`, `Linux` → `linux`) and arch via `uname -m`
   (`x86_64`/`amd64` → `amd64`, `arm64`/`aarch64` → `arm64`). Anything else: clear error, non-zero exit.
2. Version: `XME_VERSION` (accepted with or without `v`), else latest, resolved from the redirect of
   `https://github.com/xm-online/xme-cli/releases/latest` (not the GitHub API: 60 req/h anonymous limit).
3. Download archive and `checksums.txt` into a temp dir (removed on exit) with `curl`, falling back to
   `wget`. Download base overridable (`XME_DOWNLOAD_BASE`) for tests.
4. Verify SHA-256 with `sha256sum` or `shasum -a 256`; mismatch or missing entry aborts, nothing installed.
5. Install dir: `XME_INSTALL_DIR` if set; else `/usr/local/bin` if writable; else `/usr/local/bin`
   via `sudo` if available; else `~/.local/bin`, with a hint if it is not on `PATH`.
6. Replace the binary in place (re-run = update), then print `xme version`.

Release pipeline: new CI job on `v*` tags runs `goreleaser release` (`permissions: contents: write`,
`GITHUB_TOKEN`). `.goreleaser.yaml` `release.github.owner` changes to `xm-online`.

Checks: `shellcheck` in CI; smoke job on Linux and macOS runs the script against locally built
snapshot archives via `XME_DOWNLOAD_BASE`.

Docs: README "Install" section; `docs/architecture-map.md` replaces the "org assumed" note with the
module path / repo fact above.

## Left to the builder

Exact smoke-test harness (local HTTP server vs `file://`), script messages, flag vs env naming beyond
the variables above. First published release is the next tag after merge (e.g. `v0.0.4`); pushing to
`origin` is confirmed with the user separately.
