# CI: skip tests for WIP pull requests, macOS tests on version tags only

Small change to `.github/workflows/ci.yml`.

## Intent

Every PR commit, and every push to `main`, runs the whole pipeline, including the macOS job on scarce
runners. Save runner time: run nothing while a PR is work in progress, and run macOS tests only
when they matter for a release.

## Goals

- Linux tests, lint, generate-check and install-smoke run on every non-WIP PR commit, every push to
  `main` and every version tag (unchanged).
- macOS tests (`test-macos`) run only on `v*` tags and on manual `workflow_dispatch`.
- A PR is WIP when it is a **draft** or carries the **`WIP` label**. A WIP PR runs no tests.
- Marking a PR "Ready for review" or removing the `WIP` label starts the tests right away, with no
  new commit.
- A WIP PR shows a failing check, so it cannot pass required status checks.

## Non-goals

- WIP detection by branch name.
- Changing what `release` depends on (stays `ci`, `test`, `install-smoke`; macOS stays non-blocking).
- Cancelling superseded runs (`concurrency`).

## Approaches

1. **Gate job** (picked): one `gate` job decides WIP; test jobs `needs: gate`. One place for the rule.
2. Same `if:` expression copied into four jobs: no extra job, but four copies to keep in sync.

The `on:` trigger cannot filter by draft state or label, so in both approaches the run starts and
jobs skip.

## Design

- `on.pull_request.types: [opened, synchronize, reopened, ready_for_review, labeled, unlabeled]`.
- New job `gate` (name `wip-check`, ubuntu, no checkout): fails when
  `github.event_name == 'pull_request' && (github.event.pull_request.draft || contains(github.event.pull_request.labels.*.name, 'WIP'))`,
  with a message saying why. Passes on push, tag and manual runs.
- `ci`, `test`, `install-smoke`, `test-macos` get `needs: gate`. A failed gate skips them (default
  `success()` condition), so no extra `if:` is needed.
- `test-macos` adds `if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'`.
- `release` unchanged.

Builder calls (made in design, not discussed):

- The gate and the merge guard are one job: a failing gate both skips the tests and blocks
  merge. A separate guard job would duplicate the same check.
- Any label change re-runs the pipeline, not only `WIP`. Filtering other labels would make a later
  run mark already-passed checks as "skipped" on the same commit, which is more confusing than a
  rare re-run.

## Trade-offs accepted

- A macOS-only regression (including the macOS part of `test/install`) is found at tag time. The fix
  needs a new tag. Mitigation: run the workflow manually before tagging.
- WIP PRs show a red check.

## Verification

- `actionlint` on the workflow, if available.
- After merge: a draft PR shows `wip-check` failed and the other jobs skipped; Ready for review starts
  them; a push to `main` skips `test-macos`; a manual run includes it.
- To enforce the merge guard, `wip-check` must be a required check in the `main` branch protection
  (repository settings, done by a repository admin).
