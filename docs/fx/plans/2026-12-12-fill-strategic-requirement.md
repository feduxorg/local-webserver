# Fill Strategic Requirement Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Task 0 of this plan is the only worktree setup (see Global Constraints, item 3).

**Plan-ID:** d61102a3

**Goal:** Fix the `go vet` failure in `internal/cli/network_interfaces.go` test-first, then replace the template stub in `REQUIREMENT.md` with the project's real strategic requirement, derived from `AGENTS.md`, `README.md` and the code.

**Architecture:** Two content tasks in an isolated worktree on branch `fx/fill-strategic-requirement`, delivered as one GitHub pull request into `master`. Task 1 is a small TDD bug fix: the "unknown interface number" error converts an `int` with `string(…)` and so shows a rune instead of digits, which is also why `go vet ./...` and `go test ./...` fail today. It adds the repository's first test and updates the docs that say no tests exist and vet fails. Task 2 rewrites `REQUIREMENT.md`, whose acceptance criterion "`go vet ./...` passes" is then true on the landed tree, and adds one `CHANGES.llm.md` entry.

**Tech Stack:** Go (module says 1.13; sandbox has go1.27.5), git worktrees, `gh` (GitHub CLI), `gitleaks`

## Delivery Parameters

| Parameter | Value |
|---|---|
| CLONE | `/Users/d/Projects/p/local-webserver/work` |
| DEFAULT_BRANCH | `master` |
| BRANCH | `fx/fill-strategic-requirement` |
| WT | `/Users/d/Projects/p/local-webserver/work/.worktrees/fill-strategic-requirement` |
| PLAN_FILE | `docs/fx/plans/2026-12-12-fill-strategic-requirement.md` |
| PR_TOOL | `gh` |
| PR_TARGET | `feduxorg/local-webserver` |
| BASE | `655e410e7ccb0efbfc34dce3d1f0a496a38eb6dc` |
| MERGE_EFFECT | No release and no Docker Hub push: both workflows publish on tags only. Both workflows run `on: [push]` on every branch. The branch push does not run them, because every commit on this branch carries `[skip ci]` in its message. The merge into `master` does run them (the merge commit has no `[skip ci]` unless the human partner adds it): `go.yml` (Go 1.13 via `actions/setup-go@v1`; it now runs the new `internal/cli` test) and `dockerimage.yml`, whose unpinned `actions-hub/docker/login@master` step receives the `DOCKER_USERNAME`/`DOCKER_PASSWORD` secrets, as on every earlier push to `master`. |

## Scope / Risks / Done

- **Scope:** `internal/cli/network_interfaces.go` (one import, one line), new `internal/cli/network_interfaces_test.go`, `README.dev.md` and `AGENTS.md` (only the lines that say no tests exist or vet fails), `REQUIREMENT.md` (full rewrite), `CHANGES.llm.md` (one entry), this plan file. Not touched: the other known issues in `AGENTS.md` (`--silent` ignored, version stamping, `go get -d`, Docker base image, deprecated actions), `README.md`, `.github/`, `bin/`, `Makefile`, `go.mod`.
- **Risks:**
  - Workflow secrets on branch push (an unpinned third-party action receives the Docker Hub secrets). Mitigation: `[skip ci]` in every commit message on the branch; Task 3 Step 4 checks it before pushing. Owner: executor.
  - The merge into `master` runs both workflows with those secrets (unchanged behaviour of every `master` push). Mitigation: the PR body says so; the human partner decides whether to add `[skip ci]` to the merge commit message. Owner: the human partner.
  - A squash merge replaces the checkpoint commits, so the plan's `- Commit:` lines then point at branch-only commits; `git log --grep='Plan-ID: d61102a3'` finds the landed commit only if the squash message keeps the trailer. Mitigation: `gh` cannot set a merge strategy, so the PR body asks for a merge commit. Owner: the human partner.
  - The base moves while the PR waits, so `CHANGES.llm.md` conflicts. Mitigation and owner: the human partner resolves the conflict when merging (keep both entries); agents never rebase checkpoint commits.
  - Rollback: record the pre-merge `master` SHA from the PR page; revert the merge commit on `master`. Nothing is published by the merge.
  - Fails loudly: the failing-test check (Task 1 Step 2) must fail for the stated reason; the prelude guards, hash checks, gitleaks count check, `[skip ci]` check and channel re-check stop with `BLOCKED: …`.
- **Done when:** Tasks 0, 1 and 2 are committed on `fx/fill-strategic-requirement`, `go vet ./...` and `go test ./...` pass in `$WT`, the secret scan passed with `N` = 3 commits scanned, and EITHER `- PR: <url>` is recorded under Task 3 (branch head: `checkpoint(fill-strategic-requirement): task 3 — record PR URL`, pushed to `origin`) OR `- DELIVERY BLOCKED: …` is recorded under Task 3 (branch head: `checkpoint(fill-strategic-requirement): task 3 — delivery blocked`, local only, or pushed when only the PR channel failed).

## Current State

Checked 2026-12-12 12:10 CET.

- `$CLONE` is on `master` at `655e410e7ccb0efbfc34dce3d1f0a496a38eb6dc` (`Fill partner name in AGENTS.md profile`), equal to `origin/master`. The default branch is `master`, not `main`.
- `git -C "$CLONE" status --porcelain` shows exactly one entry:
  ```text
  ?? docs/
  ```
  `docs/` contains only this plan file and is not tracked at all, so Task 0 Step 5 removes `docs/fx/plans`, `docs/fx` and `docs`.
- `git -C "$CLONE" worktree list` shows only the main checkout. Neither `.worktrees/` nor `.DS_Store` is ignored (`git check-ignore` exits 1 for both); Task 0 Step 3 adds both to `$CLONE/.git/info/exclude` (local, never committed).
- `go vet ./...` (go1.27.5) fails today with exit 1:
  ```text
  internal/cli/network_interfaces.go:15:40: conversion from int to string yields a string of one rune, not a string of digits
  ```
  The code is `return "Unknown interface number: " + string(e.InterfaceNumber)`, so for number 42 the message reads `Unknown interface number: *`. `go test ./...` fails the same way (`[build failed]`, because `go test` runs vet). There are no `*_test.go` files.
- Docs that describe this state and must change with the fix: `README.dev.md:10` (Go row: "`go vet`/`go test` fail"), `README.dev.md:46` (`bin/test` row: "vet error, no test files"), `README.dev.md:58` (`# currently fails`), `README.dev.md:64-71` (Test section), `README.dev.md:134-135` (Known issues bullet); `AGENTS.md:32` (`(no tests exist yet)`), `AGENTS.md:39` ("there are no `*_test.go` files;"), `AGENTS.md:242-245` ("There is no test suite. …").
- The fix was reproduced in a scratch clone: with the test below and `strconv.Itoa`, `go vet ./...` exits 0, `go test ./...` prints `ok  	github.com/feduxorg/local-webserver/internal/cli`, and `make build` exits 0.
- `REQUIREMENT.md` is byte-identical to the fx 9.16.0 template stub.
- `CHANGES.llm.md:7-9`: `## [Unreleased]`, a blank line, then the 2026-12-12 agent setup entry.
- `.tmp/` content is git-ignored (`.gitignore:6:.tmp/*`) and `.tmp/keep` is tracked, so `$WT/.tmp/` exists in a fresh worktree.
- `cmd/lw/main.go:60-63` prints `Server listens on <interface>:<port>` unless `silent`, but `--silent` has no effect: `Config.ParseArgs` never copies the flag (`README.dev.md:128-129`). `lw` prints no warning when it binds to a non-loopback interface.
- Workflows: `.github/workflows/go.yml` and `.github/workflows/dockerimage.yml` both run `on: [push]` for every branch; release and Docker Hub push steps are guarded by `startsWith(github.ref, 'refs/tags/')`. `dockerimage.yml` runs `actions-hub/docker/login@master` with the Docker Hub secrets on every push. No workflow runs on `pull_request`.
- Channels at planning time: `ssh-add -l` lists two keys; `gh api repos/feduxorg/local-webserver --jq .full_name` prints `feduxorg/local-webserver`. Re-checked in Task 0 Step 6 and Task 3 Step 4.
- Base ref for the worktree: `master`.

## Global Constraints

### Delivery (every task inherits these)

1. **Shell prelude.** Every Bash call made by any task starts with this exact block. Task 0 Step 2 replaces the empty `BASE=` with the full SHA (and fills the BASE row of Delivery Parameters); only Task 0 Steps 1-2 run with `BASE` empty.
   ```bash
   CLONE=/Users/d/Projects/p/local-webserver/work
   WT=/Users/d/Projects/p/local-webserver/work/.worktrees/fill-strategic-requirement
   BRANCH=fx/fill-strategic-requirement
   DEFAULT_BRANCH=master
   PLAN_FILE=docs/fx/plans/2026-12-12-fill-strategic-requirement.md
   BASE=655e410e7ccb0efbfc34dce3d1f0a496a38eb6dc
   test -n "$WT" && test -n "$CLONE" || { echo "PRELUDE EMPTY"; exit 2; }
   ```
   Every task after Task 0 additionally runs, first:
   ```bash
   test -d "$WT" && test -n "$BASE" && git -C "$WT" cat-file -e "$BASE^{commit}" && test "$(git -C "$WT" branch --show-current)" = "$BRANCH" || { echo "WRONG WORKSPACE"; exit 2; }
   ```
2. **Workspace.** All edits, stages and commits happen in `$WT` via `git -C "$WT" …`; Go commands run as `go -C "$WT" …`. `$CLONE` is touched only by the Task 0 steps that say so. The session cwd is unrelated (it is itself a git repo, `/Users/d/Projects`); never rely on it.
3. **No foreign workspace tooling.** Executors do not invoke superpowers:using-git-worktrees, the EnterWorktree tool, or any finishing skill (fx:finishing-pipeline, superpowers:finishing-a-development-branch). Task 0 is the only worktree setup. Any progress ledger (for example subagent-driven-development's workspace script) is created only after Task 0, with an explicit `-C "$WT"`, and the plan of record is `$WT/$PLAN_FILE`. Never run `git worktree prune`, `git gc --prune`, or remove/unlock any worktree but `$WT`.
4. **Commits** are path-limited: `git -C "$WT" commit -F "$WT/.tmp/commit-task-N.txt" -- <paths>`. Each step shows the message file content verbatim: subject `checkpoint(fill-strategic-requirement): task <N> — <summary>`, blank line, body, blank line, the line `[skip ci]`, blank line, `Plan-ID: d61102a3`, `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. The `[skip ci]` line keeps the branch push from running the GitHub workflows (see MERGE_EFFECT). Every task commit includes `$PLAN_FILE` (ticks plus the `- Commit:` line of the PREVIOUS task). Never `git commit -m`, `git add -A`, `--force` or `--no-verify`.
5. **Measured, not pre-written.** Counts are relative to `$BASE`. The PR body contains slots (`{{TEST_RESULT}}`, `{{SCAN_RESULT}}`, `{{COMMITS}}`) filled from actual command output in Task 3.
6. **Escalation.** A subagent never asks the human partner directly. On any gate failure it stops and returns `BLOCKED: <step> — <reason>` to the controller, leaving the worktree as-is. The controller relays the question to the human partner.
7. Nobody merges except the human partner. The human partner must not run `repos commit` / `repos push` for this clone until `$WT` is removed; the controller's kickoff message and final report repeat this.

### Plan-specific

- The human partner asked for this fix, so AGENTS.md's "no test suite → ask whether to add one" gate is answered: Task 1 adds the first test.
- Keep the change minimal (AGENTS.md: legacy codebase, no modernisation folded in). The test must compile with Go 1.13 (CI): no `t.Cleanup`, no generics.
- `README.md` stays unchanged (no flag, `bin/` script or `make` target changes). `README.dev.md` and `AGENTS.md` change only where they say no tests exist or vet/test fail.
- Record the change set in `CHANGES.llm.md` under `## [Unreleased]`, newest entry on top (format: `- <date> <what> — <why> — verification: <how>`).
- Open questions in `REQUIREMENT.md` are written as `[Open: …]` and placed as the last bullets of `## Constraints`, never inside `## Acceptance Criteria`. Every acceptance criterion is checkable on the landed tree. Task 3 copies the open questions into the PR body.

## Progress And Commit Linkage

On completion tick each step (`- [x]`). Record each checkpoint commit as a `- Commit: <full-40-char-sha>` line directly under its task heading; because a commit cannot contain its own SHA, each task's commit records the **previous** task's SHA, and Task 3 records the last ones. Every checkpoint commit carries the `Plan-ID: d61102a3` trailer, so `git -C "$WT" log --grep='Plan-ID: d61102a3'` finds all commits of this plan regardless of the plan's filename. After Task 0 Step 5, all ticks, `- Commit:`, `- Channels:`, `- PR:` and `- DELIVERY BLOCKED:` lines are written to `$WT/$PLAN_FILE` only.

---

### Task 0: Pre-flight and worktree

- Base: 655e410e7ccb0efbfc34dce3d1f0a496a38eb6dc
- Channels: ssh=ok pr=ok
- Commit: a3a51d9e44e9325892d0b5192a6d8f9c35e744fc

**Files:**
- Modify: `$CLONE/$PLAN_FILE` (BASE value, Step 2), then Create: `$WT/$PLAN_FILE` (Step 5)
- Modify: `$CLONE/.git/info/exclude` (Step 3)

**Interfaces:**
- Produces: the locked worktree `$WT` on `$BRANCH` at `$BASE`, the committed plan, and the `- Channels:` line that Task 3 Step 4 re-checks.

- [x] **Step 1: Pre-flight (local)** (prelude with `BASE` empty)
  ```bash
  git -C "$CLONE" status --porcelain
  git -C "$CLONE" worktree list
  ```
  Expected: status prints exactly `?? docs/`; worktree list prints only `/Users/d/Projects/p/local-webserver/work  655e410 [master]` (or a newer SHA, see Step 2). Any other modified/staged path, or any other worktree with writes in the last 30 minutes → `BLOCKED: Task 0 Step 1 — foreign session`.
- [x] **Step 2: Base** (prelude with `BASE` empty)
  ```bash
  git -C "$CLONE" fetch origin
  git -C "$CLONE" rev-list --count master..origin/master
  git -C "$CLONE" rev-parse master
  ```
  If `fetch` fails (ssh down), note `fetch: skipped (<first error line>)` under the Task 0 heading and continue from local `master`. Expected: the count prints `0` (more → `BLOCKED: Task 0 Step 2 — master behind origin/master`; the controller asks the human partner whether to pull). The last command prints the 40-char SHA. Edit `$CLONE/$PLAN_FILE` now: put that SHA into the BASE row of Delivery Parameters and into the prelude line (`BASE=<that sha>`), and add `- Base: <that sha>` under the Task 0 heading.
- [x] **Step 3: Local excludes (no tracked-file change)**
  ```bash
  git -C "$CLONE" check-ignore -q .worktrees/x || echo '.worktrees/' >> "$CLONE/.git/info/exclude"
  git -C "$CLONE" check-ignore -q .DS_Store || echo '.DS_Store' >> "$CLONE/.git/info/exclude"
  git -C "$CLONE" check-ignore -q .worktrees/x && git -C "$CLONE" check-ignore -q .DS_Store && echo IGNORED
  git -C "$CLONE" diff --quiet -- .gitignore && echo gitignore-untouched
  ```
  Expected: `IGNORED`, then `gitignore-untouched` (both entries are appended today).
- [x] **Step 4: Worktree**
  ```bash
  git -C "$CLONE" worktree add "$WT" -b "$BRANCH" "$BASE"
  git -C "$CLONE" worktree lock --reason "fx plan d61102a3 in flight" "$WT"
  git -C "$CLONE" worktree list --porcelain
  ```
  Expected: `Preparing worktree (new branch 'fx/fill-strategic-requirement')`; the porcelain listing shows `worktree /Users/d/Projects/p/local-webserver/work/.worktrees/fill-strategic-requirement`, `branch refs/heads/fx/fill-strategic-requirement` and a `locked fx plan d61102a3 in flight` line.
- [x] **Step 5: Plan file into worktree**
  ```bash
  mkdir -p "$WT/docs/fx/plans" "$WT/.tmp"
  cp "$CLONE/$PLAN_FILE" "$WT/$PLAN_FILE"
  sha256sum "$CLONE/$PLAN_FILE" "$WT/$PLAN_FILE"
  ```
  Expected: identical hashes (otherwise `BLOCKED: Task 0 Step 5 — plan copy differs`). Then tick Steps 1-5 in `$WT/$PLAN_FILE` and write `$WT/.tmp/commit-task-0.txt` with exactly:
  ```text
  checkpoint(fill-strategic-requirement): task 0 — add plan

  Add the approved plan to the branch it describes.

  [skip ci]

  Plan-ID: d61102a3
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  ```
  ```bash
  git -C "$WT" add -- "$PLAN_FILE"
  git -C "$WT" commit -F "$WT/.tmp/commit-task-0.txt" -- "$PLAN_FILE"
  git -C "$WT" rev-list --count "$BASE"..HEAD
  ```
  Expected: the commit succeeds and the count prints `1`. Only then remove the untracked original and its now-empty untracked directories:
  ```bash
  rm "$CLONE/$PLAN_FILE"
  rmdir "$CLONE/docs/fx/plans" "$CLONE/docs/fx" "$CLONE/docs"
  git -C "$CLONE" status --porcelain
  ```
  Expected: the status prints nothing. From here on edit only `$WT/$PLAN_FILE`.
- [x] **Step 6: Delivery channels (record only; never stops)**
  ```bash
  ssh-add -l
  git -C "$CLONE" ls-remote origin HEAD
  gh api repos/feduxorg/local-webserver --jq .full_name
  ```
  Record under the Task 0 heading in `$WT/$PLAN_FILE`: `- Channels: ssh=<ok|down> pr=<ok|down>` (ssh=ok when `ssh-add -l` lists a key and `ls-remote` prints a SHA; pr=ok when `gh api` prints `feduxorg/local-webserver`). This line is committed with Task 1.

### Task 1: Fix the interface-number error message (TDD)

- Tests: `go vet ./...` exit 0; `?   	github.com/feduxorg/local-webserver/cmd/lw	[no test files]`; `ok  	github.com/feduxorg/local-webserver/internal/cli	0.002s`
- Commit: a71008cc13f9ae7cd86ac9f1a1cd04687c04a725

**Files:**
- Create: `$WT/internal/cli/network_interfaces_test.go`
- Modify: `$WT/internal/cli/network_interfaces.go:4-8` (import `strconv`) and `:15` (use `strconv.Itoa`)
- Modify: `$WT/README.dev.md:10`, `:46`, `:58`, `:64-71`, `:134-135`; `$WT/AGENTS.md:32`, `:39`, `:242-245`
- Modify: `$WT/$PLAN_FILE` (progress)

**Interfaces:**
- Consumes: the worktree and the committed plan from Task 0.
- Produces: `InvalidNetworkInterfaceError.Error()` returns `"Unknown interface number: " + strconv.Itoa(n)` (unchanged signature `func (e InvalidNetworkInterfaceError) Error() string`); `go vet ./...` and `go test ./...` pass, which Task 2's acceptance criterion relies on.

- [x] **Step 1: Write the failing test** (prelude plus the workspace guard)

Create `$WT/internal/cli/network_interfaces_test.go` with exactly:

```go
package cli

import "testing"

func TestInvalidNetworkInterfaceErrorShowsNumberAsDigits(t *testing.T) {
	err := InvalidNetworkInterfaceError{InterfaceNumber: 42}

	got := err.Error()
	want := "Unknown interface number: 42"

	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
```

- [x] **Step 2: Run it to verify it fails for the right reason**

Run: `go -C "$WT" test -vet=off -run TestInvalidNetworkInterfaceErrorShowsNumberAsDigits -v ./internal/cli/`
Expected: exit 1 with
```text
    network_interfaces_test.go:12: Error() = "Unknown interface number: *", want "Unknown interface number: 42"
--- FAIL: TestInvalidNetworkInterfaceErrorShowsNumberAsDigits
```
(`-vet=off` is needed only here: with vet on, the package does not build because of the same bug, which would hide the assertion.) Any other failure → `BLOCKED: Task 1 Step 2 — <first error line>`.

- [x] **Step 3: Minimal fix**

In `$WT/internal/cli/network_interfaces.go` change the import block to:

```go
import (
	"errors"
	"net"
	"sort"
	"strconv"
	"strings"
)
```

and line 15 (inside `func (e InvalidNetworkInterfaceError) Error() string`) to:

```go
	return "Unknown interface number: " + strconv.Itoa(e.InterfaceNumber)
```

- [x] **Step 4: Run the test, vet, the whole suite and the build**

```bash
go -C "$WT" test -run TestInvalidNetworkInterfaceErrorShowsNumberAsDigits -v ./internal/cli/
go -C "$WT" vet ./...
go -C "$WT" test ./...
gofmt -l "$WT/internal"
make -C "$WT" build
```
Expected: `--- PASS: TestInvalidNetworkInterfaceErrorShowsNumberAsDigits`; vet prints nothing and exits 0; `go test ./...` prints `?   	github.com/feduxorg/local-webserver/cmd/lw	[no test files]` and `ok  	github.com/feduxorg/local-webserver/internal/cli	<time>`; `gofmt -l` prints nothing; `make build` exits 0 (`dist/` is git-ignored). Save the `go vet` exit status and the two `go test ./...` lines as `{{TEST_RESULT}}` (write them under the Task 1 heading as `- Tests: …`).

- [x] **Step 5: Update the docs that say no tests exist or vet fails**

In `$WT/README.dev.md`:
- line 10, replace `Current Go (tested with 1.27) builds it, but `go vet`/`go test` fail, see [Known issues](#known-issues) |` with `Current Go (tested with 1.27) builds, vets and tests it |`;
- line 46, replace `| Fails with current Go: vet error, no test files |` with `| Works: runs the `internal/cli` tests |`;
- line 58, replace `go vet ./...            # currently fails, see Known issues` with `go vet ./...            # passes`;
- replace lines 64-71 (from `There are no `*_test.go` files. `bin/test` currently fails before running` through the closing ```` ``` ```` of the `text` block) with these three lines:
  ```markdown
  `internal/cli/network_interfaces_test.go` holds the first test: the
  "unknown interface number" error shows the number as digits. `bin/test`
  (`go test -v ./...`) runs it; `go vet ./...` passes.
  ```
- delete lines 134-135 (the Known issues bullet `- `go vet` and therefore `go test` fail on current Go (see Test). No tests` / `  exist.`).

In `$WT/AGENTS.md`:
- line 32, replace `(no tests exist yet)` with `(tests in internal/cli)`;
- line 39, replace `Known issues to flag, not to fix unasked: there are no `*_test.go` files;` with `Known issues to flag, not to fix unasked:`;
- replace lines 242-245 (`- There is no test suite. Before fixing a bug, ask whether to add one, as the` … `  `httptest`).`) with:
  ```markdown
  - The test suite is small (`internal/cli/network_interfaces_test.go`). Fix
    bugs test-first (Debugging section) and extend the tests in `internal/cli`
    (interface listing, flag defaults, server handler with `httptest`).
  ```

Run: ``grep -nE 'no tests|No tests|no test files|no `\*_test|is no test suite|currently fails|vet error|`go test` fail' "$WT/README.dev.md" "$WT/AGENTS.md"; echo rc=$?``
Expected: no output lines, then `rc=1`.

Run: `git -C "$WT" diff --stat`
Expected: `AGENTS.md`, `README.dev.md`, `docs/fx/plans/2026-12-12-fill-strategic-requirement.md` and `internal/cli/network_interfaces.go` changed (the new test file is untracked until Step 6).

- [x] **Step 6: Commit**

Tick Steps 1-6 of this task and add Task 0's `- Commit: <sha>` line under `### Task 0` (the SHA printed by `git -C "$WT" log -1 --format=%H --grep='task 0 — add plan'`). Write `$WT/.tmp/commit-task-1.txt` with exactly:

```text
checkpoint(fill-strategic-requirement): task 1 — fix interface-number error message

InvalidNetworkInterfaceError.Error() converted the int with string(),
which yields a rune ("Unknown interface number: *" for 42) and made
go vet, and therefore go test, fail. Use strconv.Itoa and add the first
test (internal/cli/network_interfaces_test.go). Update README.dev.md and
AGENTS.md, which said no tests exist and vet fails.

[skip ci]

Plan-ID: d61102a3
Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

```bash
git -C "$WT" add -- internal/cli/network_interfaces.go internal/cli/network_interfaces_test.go README.dev.md AGENTS.md "$PLAN_FILE"
git -C "$WT" commit -F "$WT/.tmp/commit-task-1.txt" -- internal/cli/network_interfaces.go internal/cli/network_interfaces_test.go README.dev.md AGENTS.md "$PLAN_FILE"
git -C "$WT" rev-list --count "$BASE"..HEAD
git -C "$WT" status --porcelain
```

Expected: the commit succeeds; the count prints `2`; the status prints nothing.

### Task 2: Fill strategic requirement

- Commit: 5e51e7a4bd82eed2a9640b7c5e244fc69a4adac2

**Files:**
- Modify: `$WT/REQUIREMENT.md` (whole file, currently the 20-line template stub)
- Modify: `$WT/CHANGES.llm.md:9` (new first entry under `## [Unreleased]`)
- Modify: `$WT/$PLAN_FILE` (progress)

**Interfaces:**
- Consumes: Task 1's passing `go vet ./...` and `go test ./...`.
- Produces: `REQUIREMENT.md` referenced by `AGENTS.md` § Strategic Requirement.

- [x] **Step 1: Verify the baseline** (prelude plus the workspace guard)

Run: `grep -c 'One sentence that states the project' "$WT/REQUIREMENT.md"; go -C "$WT" vet ./... && echo VET-OK`
Expected: `1`, then `VET-OK`.

- [x] **Step 2: Write `REQUIREMENT.md`**

Replace the whole of `$WT/REQUIREMENT.md` with:

```markdown
# Strategic Requirement

`lw` is a single-binary, configuration-free Go web server that serves a directory on a user-chosen interface and a random port, without setting up a web server or network share.

## Goals

- Start serving with one command: `lw` serves its own directory (or `--directory`), lets the user pick a network interface (7 s timeout, default `127.0.0.1`), picks a random port between 1024 and 65535 unless `--port` is given, and opens the browser unless `--no-browser` is given.
- Stay a single executable with a handful of flags (`--port`, `--interface`, `--silent`, `--directory`, `--browser`/`--no-browser`, `--version`) and no configuration file.
- Build for Linux, macOS and Windows from one source tree (`bin/build` with `GOOS`/`GOARCH`), publish release archives on tags (`.github/workflows/go.yml`) and a Docker image serving `/data` on port 80 (`docker/Dockerfile`).
- Be safe by default: bind to `127.0.0.1` unless the user explicitly chooses a wider interface, and print the bound address (`Server listens on <interface>:<port>`) at startup.

## Non-Goals

- Not a production web server: no TLS, authentication, access control, uploads or dynamic content.
- No configuration file and no growing option surface beyond the few flags above.
- No toolchain modernisation folded into feature work (Go 1.13, kingpin, GitHub Actions v1 stay until a separate, scoped modernisation step is approved).

## Constraints

- Legacy codebase: Go 1.13 (`go.mod`), kingpin flags, default branch `master`.
- The test suite is small (`internal/cli/network_interfaces_test.go`); agents fix bugs test-first and extend it. Before fixing a bug in an area without tests, agents get a decision from the human partner on whether to add tests there first.
- Known issues stay as they are unless a task asks for them: `--silent` has no effect (`Config.ParseArgs` never copies the flag), version stamping via `-X` has no effect, `bin/setup` uses `go get -d`, the Dockerfile uses `golang:1.12`, workflows use deprecated actions and `::set-output`.
- [Open: Is publishing new releases (GitHub release archives, Docker Hub image) still a goal, or is `lw` now built only from source for personal use?]
- [Open: Should `lw` print an explicit warning when it binds to an interface other than `127.0.0.1`, so the user sees that the directory is reachable from the network?]

## Acceptance Criteria

- `make build` produces `dist/linux/amd64/lw`, and `GOOS=darwin GOARCH=arm64 bin/build` produces `dist/darwin/arm64/lw`.
- `./dist/linux/amd64/lw --directory "$PWD" --interface 127.0.0.1 --port 8080 --no-browser` starts without the interface prompt, prints `Server listens on 127.0.0.1:8080`, and `curl -sI http://127.0.0.1:8080/` returns `HTTP/1.1 200 OK`.
- Without `--interface`, `lw` falls back to `127.0.0.1` after 7 seconds, so nothing is exposed to the network unless the user picks another interface.
- `go vet ./...` and `go test ./...` pass, and `README.md` usage examples match the flags `lw --help` prints.
```

- [x] **Step 3: Verify the new content**

Run: `grep -c 'One sentence that states the project\|\[Primary goal\|\[Observable condition' "$WT/REQUIREMENT.md"; grep -c '^## \(Goals\|Non-Goals\|Constraints\|Acceptance Criteria\)$' "$WT/REQUIREMENT.md"; head -1 "$WT/REQUIREMENT.md"; sed -n '/^## Acceptance Criteria$/,$p' "$WT/REQUIREMENT.md" | grep -c '\[Open:'; sed -n 3p "$WT/REQUIREMENT.md" | wc -w`
Expected:
```text
0
4
# Strategic Requirement
0
29
```

Run: `go -C "$WT" vet ./... && go -C "$WT" test ./... >/dev/null && echo AC-VET-TEST-OK`
Expected: `AC-VET-TEST-OK` (the acceptance criterion holds on this tree).

- [x] **Step 4: Add the `CHANGES.llm.md` entry**

Insert this line directly below `## [Unreleased]` and its blank line in `$WT/CHANGES.llm.md` (above the existing 2026-12-12 setup entry):

```markdown
- 2026-12-12 Fixed the "unknown interface number" error message (`strconv.Itoa` instead of `string(int)`, which yielded a rune and made `go vet`/`go test` fail), added the first test, updated README.dev.md/AGENTS.md, and filled REQUIREMENT.md with the strategic requirement of `lw` (open questions on releases and a non-loopback warning) — vet was red and REQUIREMENT.md was still the fx template — verification: the new test failed before the fix and passes after it; `go vet ./...` and `go test ./...` pass; grep shows no template placeholders, the title and the four section headings
```

Run: `sed -n '7,10p' "$WT/CHANGES.llm.md" | cut -c1-60`
Expected: line 1 `## [Unreleased]`, line 2 empty, line 3 `- 2026-12-12 Fixed the "unknown interface number" error mess`, line 4 `- 2026-12-12 Added agent setup with fx 9.16.0 (AGENTS.md, R`.

- [x] **Step 5: Commit**

Tick Steps 1-5 of this task and add Task 1's `- Commit: <sha>` line under `### Task 1` (the SHA printed by `git -C "$WT" log -1 --format=%H --grep='task 1 — fix'`). Write `$WT/.tmp/commit-task-2.txt` with exactly:

```text
checkpoint(fill-strategic-requirement): task 2 — fill REQUIREMENT.md

Replace the fx template stub with the strategic requirement of lw,
derived from AGENTS.md, README.md and the code. Two open questions
(releases, non-loopback warning) are marked in Constraints. The
"go vet ./... and go test ./... pass" criterion holds after task 1.

[skip ci]

Plan-ID: d61102a3
Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

```bash
git -C "$WT" add -- REQUIREMENT.md CHANGES.llm.md "$PLAN_FILE"
git -C "$WT" commit -F "$WT/.tmp/commit-task-2.txt" -- REQUIREMENT.md CHANGES.llm.md "$PLAN_FILE"
git -C "$WT" rev-list --count "$BASE"..HEAD
git -C "$WT" status --porcelain
```

Expected: the commit succeeds; the count prints `3`; the status prints nothing.

### Task 3: Deliver

- Secret scan: 3 commits scanned. … no leaks found (gitleaks, 655e410e..5e51e7a4)
- DELIVERY BLOCKED: PR (branch pushed) (2026-12-12T14:12Z) — resume at Task 3 Step 5 (gh pr create: GraphQL: Resource not accessible by personal access token (createPullRequest))
- PR: https://github.com/feduxorg/local-webserver/pull/2 (gh pr create after the token got PR rights, 2026-12-12)

**Files:**
- Modify: `$WT/$PLAN_FILE` (ticks, last `- Commit:` lines, `- PR:` or `- DELIVERY BLOCKED:`)
- Create: `$WT/.tmp/commit-task-3*.txt`, `$WT/.tmp/pr-body.md`, `$WT/.tmp/gitleaks.json` (git-ignored)

**Interfaces:**
- Consumes: Tasks 0-2 commits on `$BRANCH`; the `- Channels:` line from Task 0 Step 6; the `- Tests:` line from Task 1 Step 4.
- Produces: the pushed branch and the PR URL, or a committed `- DELIVERY BLOCKED:` line with its resume point.

Resume: a blocked run resumes at the step its `- DELIVERY BLOCKED:` line names, with the Global Constraints prelude (BASE filled) plus the workspace guard. Steps 1-3 are not repeated on resume.

- [x] **Step 1: Branch check** (prelude plus the workspace guard)
  ```bash
  git -C "$WT" log --oneline "$BASE"..HEAD
  git -C "$WT" status --porcelain
  go -C "$WT" vet ./... && go -C "$WT" test ./...
  ```
  Expected log (newest first): `… task 2 — fill REQUIREMENT.md`, `… task 1 — fix interface-number error message`, `… task 0 — add plan` (all `checkpoint(fill-strategic-requirement): …`). Status prints nothing. Vet and tests pass (`ok  	github.com/feduxorg/local-webserver/internal/cli`). No merge from `$DEFAULT_BRANCH` is planned.
- [x] **Step 2: Secret scan (measured)**
  ```bash
  N=$(git -C "$WT" rev-list --count "$BASE"..HEAD); echo "N=$N"; test "$N" -gt 0 || exit 2
  gitleaks git --no-color --log-opts="$BASE..HEAD" "$WT" --report-path "$WT/.tmp/gitleaks.json"
  ```
  Expected: `N=3`; gitleaks exits 0 and prints `3 commits scanned.` and `no leaks found`. A different count or any leak → `BLOCKED: Task 3 Step 2 — <line>`. Save the line `3 commits scanned. … no leaks found` as `{{SCAN_RESULT}}`.
- [x] **Step 3: Record**
  Tick Steps 1-3 of this task and add Task 2's `- Commit: <sha>` line under `### Task 2` (from `git -C "$WT" log -1 --format=%H --grep='task 2 — fill'`). Write `$WT/.tmp/commit-task-3.txt` with exactly:
  ```text
  checkpoint(fill-strategic-requirement): task 3 — record delivery

  Record the last task commit and the secret scan result.

  [skip ci]

  Plan-ID: d61102a3
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  ```
  ```bash
  git -C "$WT" commit -F "$WT/.tmp/commit-task-3.txt" -- "$PLAN_FILE"
  git -C "$WT" rev-list --count "$BASE"..HEAD
  git -C "$WT" status --porcelain
  git -C "$WT" log --oneline "$BASE"..HEAD
  ```
  Expected: count `4`; status empty. Write `$WT/.tmp/pr-body.md` from the template below, replacing `{{TEST_RESULT}}` with the `- Tests:` line from Task 1, `{{SCAN_RESULT}}` with the Step 2 line and `{{COMMITS}}` with the `log --oneline` output above.

  PR body template:
  ```markdown
  Fix the "unknown interface number" error message (it showed a rune instead of digits and made `go vet`/`go test` fail), add the first test, and fill `REQUIREMENT.md` with the strategic requirement of `lw` (it was still the fx template).

  Tasks:
  - Task 0: add plan `docs/fx/plans/2026-12-12-fill-strategic-requirement.md` to the branch
  - Task 1: `internal/cli/network_interfaces.go` uses `strconv.Itoa`; new `internal/cli/network_interfaces_test.go` (failed before the fix with `Error() = "Unknown interface number: *"`); `README.dev.md` and `AGENTS.md` no longer say that no tests exist and vet fails (this edits your Custom Project Instructions bullet on the test suite — please check the wording)
  - Task 2: rewrite `REQUIREMENT.md`; `CHANGES.llm.md` entry
  - Task 3: record delivery

  Tests: {{TEST_RESULT}}

  Commits:
  {{COMMITS}}

  Merge effect: no release and no Docker Hub push (both workflows publish on tags only). The branch push ran no workflow: every commit carries `[skip ci]`. Merging into `master` runs both workflows like every earlier `master` push: `go.yml` (Go 1.13 via deprecated actions; it now runs the new test) and `dockerimage.yml`, whose unpinned `actions-hub/docker/login@master` step receives the Docker Hub secrets. Add `[skip ci]` to the merge commit message if you do not want that run.

  Open questions for the human partner:
  - Is publishing new releases (GitHub release archives, Docker Hub image) still a goal, or is `lw` now built only from source for personal use?
  - Should `lw` print an explicit warning when it binds to an interface other than `127.0.0.1`?

  Secret scan (gitleaks, branch range `BASE..HEAD`): {{SCAN_RESULT}}

  Please merge with a merge commit (gh cannot set the strategy). A squash merge replaces the checkpoint commits: the plan's `- Commit:` lines would then point at branch-only commits, and `git log --grep='Plan-ID: d61102a3'` on `master` finds the change only if the squash message keeps that trailer. Rollback: revert the merge commit. Only the human partner merges.

  Plan-ID: d61102a3
  ```
- [x] **Step 4: Re-check channels and `[skip ci]`, then push**
  ```bash
  ssh-add -l
  git -C "$CLONE" ls-remote origin HEAD
  gh api repos/feduxorg/local-webserver --jq .full_name
  git -C "$WT" log --format=%B "$BASE"..HEAD | grep -c '^\[skip ci\]$'
  ```
  Expected: a key, a SHA, `feduxorg/local-webserver`, and `4` (one `[skip ci]` line per commit). A count other than the commit count → `BLOCKED: Task 3 Step 4 — commit without [skip ci]` (do not push).
  If ssh or gh is down: append under `### Task 3` in `$WT/$PLAN_FILE` the line `- DELIVERY BLOCKED: <ssh|gh> (<UTC time>) — resume at Task 3 Step 4`, write `$WT/.tmp/commit-task-3-blocked.txt` with exactly:
  ```text
  checkpoint(fill-strategic-requirement): task 3 — delivery blocked

  A delivery channel was down at push time; the branch stays local.

  [skip ci]

  Plan-ID: d61102a3
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  ```
  commit it with `git -C "$WT" commit -F "$WT/.tmp/commit-task-3-blocked.txt" -- "$PLAN_FILE"` (expected: status empty afterwards) and return `BLOCKED: delivery` to the controller. Do not push a branch whose PR cannot be opened.
  Otherwise:
  ```bash
  git -C "$WT" push -u origin "$BRANCH"
  ```
  Expected: `* [new branch]      fx/fill-strategic-requirement -> fx/fill-strategic-requirement`.
- [x] **Step 5: Open PR**
  ```bash
  gh pr create --repo feduxorg/local-webserver --base master --head fx/fill-strategic-requirement --title "Fix interface-number error message (go vet) and fill REQUIREMENT.md" --body-file "$WT/.tmp/pr-body.md"
  ```
  Expected: a PR URL. If `gh pr create` fails after the push succeeded: record `- DELIVERY BLOCKED: PR (branch pushed) (<UTC time>) — resume at Task 3 Step 5` under `### Task 3`, commit it with the Step 4 blocked message file, `git -C "$WT" push`, and return `BLOCKED: delivery`.
  On success record `- PR: <url>` under `### Task 3`, write `$WT/.tmp/commit-task-3-pr.txt` with exactly:
  ```text
  checkpoint(fill-strategic-requirement): task 3 — record PR URL

  Record the pull request URL.

  [skip ci]

  Plan-ID: d61102a3
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  ```
  ```bash
  git -C "$WT" commit -F "$WT/.tmp/commit-task-3-pr.txt" -- "$PLAN_FILE"
  git -C "$WT" push
  git -C "$WT" status --porcelain
  ```
  Expected: push succeeds; status empty; branch head is the `task 3 — record PR URL` commit.
- [ ] **Step 6: Leave `$WT` locked in place**
  Report to the controller: the `$WT` path, the PR URL or the `DELIVERY BLOCKED` line, the `{{TEST_RESULT}}` line, and the reminder that the human partner must not run `repos commit` / `repos push` for this clone until `$WT` is removed.
