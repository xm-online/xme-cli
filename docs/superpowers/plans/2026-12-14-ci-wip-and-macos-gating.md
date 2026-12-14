# CI WIP gate and macOS-on-tags Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Skip all test jobs for draft or `WIP`-labeled PRs (with a failing `wip-check`), and run `test-macos` only on `v*` tags and manual runs.

**Architecture:** One `gate` job (name `wip-check`) fails on WIP PRs; `ci`, `test`, `install-smoke`, `test-macos` `needs: gate` and skip on its failure. `test-macos` gets an extra tag/dispatch `if:`.

**Tech Stack:** GitHub Actions, actionlint.

**Spec:** `docs/superpowers/specs/2026-12-14-ci-wip-and-macos-gating-design.md`

## Global Constraints

- WIP = `github.event_name == 'pull_request' && (github.event.pull_request.draft || contains(github.event.pull_request.labels.*.name, 'WIP'))`.
- `pull_request.types: [opened, synchronize, reopened, ready_for_review, labeled, unlabeled]`.
- `release` job and its `needs: [ci, test, install-smoke]` unchanged.
- Push triggers (`main`, `v*` tags) and `workflow_dispatch` unchanged.

## Review Focus

- `release` on a tag: gate passes on push events, so `release` still runs; `test-macos` runs but does not block.
- `test-macos` `if:` must keep the implicit `success()` (do not use `always()`), so a failed gate still skips it.
- Gate job must not check out code (no wasted time); it only evaluates the expression.
- PR from a fork: `labels` and `draft` are in the event payload, no token needed.
- Updated comments above `test-macos` and `release` must not contradict the new behaviour.

---

### Task 1: Gate job, triggers and macOS condition

**Files:**
- Modify: `.github/workflows/ci.yml`

**Interfaces:**
- Produces: job id `gate`, display name `wip-check` (the name an admin adds as a required check).

- [ ] **Step 1: Baseline lint**

Run: `actionlint .github/workflows/ci.yml`
Expected: no output, exit 0.

- [ ] **Step 2: Edit `ci.yml`**

- `on.pull_request:` gains `types:` from Global Constraints.
- New first job `gate`, `name: wip-check`, `runs-on: ubuntu-latest`, one step that runs when the WIP expression is true and does
  `echo "::error::PR is a draft or labeled WIP; tests are skipped. Mark it ready for review or remove the WIP label." ; exit 1`.
  On non-WIP the step is skipped and the job passes.
- `ci`, `test`, `install-smoke`, `test-macos`: add `needs: gate`.
- `test-macos`: add `if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'workflow_dispatch'`; update its comment to say it runs on version tags and manual runs only.

- [ ] **Step 3: Lint**

Run: `actionlint .github/workflows/ci.yml`
Expected: no output, exit 0.

- [ ] **Step 4: Commit on a feature branch**

```bash
git switch -c ci/wip-gate
git add .github/workflows/ci.yml docs/superpowers/specs/2026-12-14-ci-wip-and-macos-gating-design.md docs/superpowers/plans/2026-12-14-ci-wip-and-macos-gating.md
git commit -m "ci: Skip tests for draft/WIP PRs, run macOS tests on tags only"
```

- [ ] **Step 5: Live check (after push, by the user)**

Open the PR as draft: `wip-check` fails, other jobs skipped. Mark ready: full run without `test-macos`. Add `WIP` label: `wip-check` fails again.
