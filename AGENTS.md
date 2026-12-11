# AGENTS.md

Agent instructions for this project. User documentation belongs in
`README.md`; developer tooling belongs in `README.dev.md`; strategic
requirements belong in `REQUIREMENT.md`.

## Project: local-webserver (`lw`)

`lw` is a single-binary Go web server that serves the directory it is stored
in (or `--directory`), lets the user pick a network interface interactively
(7 s timeout, default `127.0.0.1`), picks a random port, and opens the
browser. Flags (kingpin): `--port`, `--interface`, `--silent`, `--directory`,
`--browser` / `--no-browser`. The default branch is `master`.

Layout:

- `cmd/lw/main.go`: entry point; `internal/cli/`: flags and version
  (`config.go`), interface selection (`network_interfaces.go`), output
  (`output.go`), HTTP server (`server.go`).
- `bin/`: developer scripts (`build`, `test`, `setup`, `package`,
  `docker/{build,run,deploy}`); `env.sh`: Docker defaults.
- `docker/Dockerfile`: multi-stage image serving `/data` on port 80.
- `.github/workflows/`: `go.yml` (test, cross-build, release on tags) and
  `dockerimage.yml` (Docker Hub push on tags).
- `resources/`: icons and the README illustration.

Commands:

```sh
make build                          # = bin/build, linux/amd64 by default
GOOS=darwin GOARCH=arm64 bin/build  # output: dist/<GOOS>/<GOARCH>/lw
bin/test                            # go test -v ./... (no tests exist yet)
GOOS=linux GOARCH=amd64 bin/package # tar.gz next to the binary
bin/docker/build                    # image from docker/Dockerfile, tag from env.sh
bin/docker/run                      # run it (pass "sh" for an interactive shell)
go vet ./...
```

Known issues to flag, not to fix unasked: there are no `*_test.go` files;
`bin/build` stamps `-X github.com/feduxorg/local-webserver/cli.CommitHash`,
but the values are constants in `internal/cli`, so version stamping has no
effect; `bin/setup` uses `go get -d` (obsolete in module mode); the
Dockerfile uses `golang:1.12` while `go.mod` says 1.13; the workflows use
deprecated actions and `::set-output`; `bin/docker/*` use `source` and `==`
under `sh`.

## Required Plugins

This project's agent workflow depends on the `fx` and `superpowers` Claude
Code plugins — the rules below reference skills those plugins provide
(`fx:brainstorming`, `fx:writing-plans`, `fx:committing-changes`,
`superpowers:systematic-debugging`, and others). Before following any other
section in this file, verify both plugins are installed and available. If
either is missing, stop and ask the human partner to install it — do not
silently skip a rule because the skill it names is unavailable.

```sh
/plugin install fx@fx-agents-plugins --scope project
/plugin install superpowers@claude-plugins-official --scope project
```

## Planning And Approval

- Use `fx:writing-plans` for every plan you write.
- Do not implement a plan until the human partner has approved that plan.
- Use the harness default structured ask-user mechanism for plan approval,
  blocking decisions, and other required human input.
- If the current harness has no structured ask-user tool, ask the same
  structured question in chat and wait for the answer before continuing.

## Project Workflow

- For change requests, unclear requirements, software development capture,
  holiday or travel planning, research scoping, and other pre-planning
  discovery, use `fx:brainstorming` to clarify intent, output shape,
  constraints, and acceptance criteria before planning or implementation.
- After requirements are clear, write a plan and wait for human approval before
  implementation.
- Every more complex or larger change — code, harness, or skill — requires a
  git worktree (use `superpowers:using-git-worktrees`; worktrees live in
  `.worktrees/` or `.claude/worktrees/`).
- After the spec is created and the worktree is created, move the spec into
  the worktree at the same relative path — the spec travels with the branch
  and lands on the main branch with the implementation.
- For very complex changes, use `fx:execute-pipeline` to drive the work end to
  end and `fx:finishing-pipeline` for the wrap-up.
- During implementation, use `superpowers:subagent-driven-development` when
  independent workstreams make sense; otherwise work inline.
- Commit each completed task as a checkpoint commit in the worktree. Task
  commits are required — do not hold all changes for a single commit at the
  end of the work.
- After implementation, finish the worktree: use the finishing task workflow
  (`fx:finishing-pipeline`) to land, hand off, or discard it — do not leave
  the worktree dangling. Use `fx:committing-changes` when a commit is
  requested.
- Land implementation changes on the repository default branch when that
  branch is `main` or `master` and it is the current checkout, or in an
  isolated worktree created or verified via `superpowers:using-git-worktrees`.
- Do not create a feature branch in the current working tree for task
  isolation (for example `git checkout -b <feature>` in the checkout the
  human partner already has open).
- Do not switch the checkout branch of the current repository to pursue a
  task. Use `superpowers:using-git-worktrees` for isolation instead of
  `git checkout` / `git switch` on the existing working tree.
- If the current checkout is already on a non-default branch the human
  partner chose, or the default branch is neither `main` nor `master`,
  either continue in that checkout only when the human partner explicitly
  directed work there, or invoke `superpowers:using-git-worktrees` without
  changing the existing checkout's `HEAD`. Do not invent a third path by
  creating another local feature branch in-place.
- Preserve unrelated dirty changes. If it is unclear whether creating a
  worktree is safe, stop and ask before creating one — do not stash,
  relocate, or discard the human partner's uncommitted work to satisfy this
  rule.
- If landing directly on the checked-out default branch, state that intent
  and get the human partner's confirmation before the first commit when the
  session has not already established it (repos without a commit-approval
  workflow otherwise get silent main-branch commits).
- If the repository requires pull requests into its default branch
  (protected branch), do not commit to it directly even when checked out —
  create an isolated worktree via `superpowers:using-git-worktrees`, branch
  there, and land via a PR.
- If HEAD is detached, or no rule above matches the repository's state,
  stop and ask the human partner instead of improvising a branch layout.

## Debugging

- **Always use the `superpowers:systematic-debugging` skill to identify the root cause of any bug, test failure, or unexpected behaviour — before proposing or writing a fix.** Do not patch the symptom. Reproduce the failure, find the underlying cause, then fix the root cause (see also **Before fixing an edge case, look at the big picture** under Code Conventions).
- **After finding the root cause, fix it test-first using the `superpowers:test-driven-development` skill.** If a test suite exists, add a **failing** test that reproduces the bug, confirm it fails for the right reason, then make the minimal change to turn it green — so the bug can never silently return.
- **If a software project has no test suite, stop and ask the user whether to add one** (via `AskUserQuestion`) before fixing the bug. Do not silently fix a bug in an untested project; a regression test is the point. (Non-software artifacts — docs, plans, specs — are exempt.)

## Development Conventions

- Preserve user-authored work and unrelated dirty changes.
- Keep setup and configuration changes project-local unless the human partner
  explicitly asks for user-level setup.
- Prefer small, verified changes over broad rewrites.
- Run relevant tests or checks before claiming work is complete.

## Skill Priority

- When an `fx:` skill and a skill from another plugin cover the same domain, invoke the `fx:` skill first. Use the other plugin's skill only as supporting guidance where it does not conflict with fx rules.

## Tool Guidance

- Prefer harness-native file, search, edit, browser, and structured question
  tools when they are available.
- In Claude Code, use tools such as `Read`, `Edit`, `Write`, `Glob`, `Grep`,
  `LS`, `WebFetch`, `WebSearch`, `TodoRead`, and `TodoWrite` where they fit
  the task.
- In Codex, use tools such as `apply_patch` for edits, `rg` or `rg --files`
  for search and discovery, browser MCP tools for browser work, and
  `request_user_input` when structured human input is available.
- In Cursor, use tools such as `Read` for file access, `Grep` for search,
  Cursor's edit/apply-file tools for changes, `Shell` for shell commands
  (the Cursor equivalent of Claude `Bash`), and `AskQuestion` for structured
  human input (the Cursor equivalent of `AskUserQuestion` /
  `request_user_input`). See `fx:using-fx`'s `references/cursor-tools.md`
  for the full tool translation table.
- In Antigravity, use tools such as `read_file`, `write_file`, `edit_file`,
  `run_command`, `search_web`, `ask_question`, `update_steps`, and
  `invoke_subagent`. Activate skills by reading their `SKILL.md` path from
  `<skills>` (no `Skill` tool exists). See `fx:using-fx`'s
  `references/antigravity-tools.md` for the full tool translation table.
- Use shell commands for project-native commands, tests, builds, and utilities
  that have no safer harness-native equivalent.
- To view any readable file in a browser — **review diffs, plans, specs,
  markdown, PDF, HTML, plaintext, JSON, logs, or any other readable content** —
  invoke `fx:viewing-files-and-apps` as the **first action**. Never substitute
  Python `http.server`, Node, Ruby, or any other runtime for this purpose.
- To test a running app, or combine file output with a live app in the browser,
  invoke `fx:viewing-files-and-apps` first. It reads the `atk viewer` tool's own help
  (which lists every mode — files only / files + app / app only — and their
  startup order) and lets the server print all runtime facts — port, URL, and
  the sandbox publish command — itself, so never hardcode a port or guess flags.

## Screenshots

- When your environment provides a mounted import directory, your human partner
  uses it to hand you screenshots and other files. Its path is supplied per
  session by the environment — it differs between agents and is not fixed here,
  so never assume a hardcoded path. Read files from that directory to access
  host-provided content.

## Communication Defaults

- Never start responses with preamble, affirmations, or restatements of the
  human partner's question.
- Go directly to the answer.
- Do not add a summary at the end unless the human partner specifically asks
  for one.
- Do not add disclaimers unless the topic genuinely requires one.

## Human Partner Profile

My name is [your name].

I work as an engineer and also run a number of private projects. My main
responsibilities are building and maintaining engineering tools (Go CLIs, MCP
servers, sandbox kits, agent plugins) and keeping personal knowledge projects
in order.

Right now my biggest goals are reliable agent workflows (plugins, policy
hooks, reproducible sandbox environments across agents), shipping and
maintaining tools with few regressions, and organizing personal knowledge as
structured, agent-usable documents.

I use Claude mostly for coding, debugging, tooling design, research, and
writing or structuring documents.

My background and knowledge level: strong engineering background, especially
Go, shell, and CLI tooling; experienced with agent harnesses and Docker
sandboxes.

How I like to receive information: detailed, with concrete examples and exact
commands.

Things I don't want: [specific dislikes].

Topics and areas I care about: Go and CLI tooling; agent harnesses and
sandboxes (Claude Code, Codex, harness portability, firewall/proxy, kits);
documents and publishing (Quarto/Typst dossiers, Hugo website, speeches,
structured Markdown knowledge bases).

## Custom Project Instructions

You are working with an engineer who knows Go, shell and CLI tooling well and
wrote this tool years ago. Skip introductions to Go or HTTP servers. Give
detailed answers with concrete examples and exact commands: name the file you
change (for example `internal/cli/network_interfaces.go`), show the relevant
code, and give the command that proves it, such as
`make build && ./dist/linux/amd64/lw --no-browser --interface 127.0.0.1 --port 8080`
followed by `curl -sI http://127.0.0.1:8080/`.

Default behaviours for this repository:

- This is an old codebase (Go 1.13, kingpin, GitHub Actions v1). Keep changes
  focused on the task. When the task touches an outdated part (the toolchain,
  deprecated actions, `go get -d`, the Dockerfile base images), name the
  problem and propose a separate, scoped modernisation step instead of
  folding it in.
- There is no test suite. Before fixing a bug, ask whether to add one, as the
  Debugging section requires; a first test would typically cover
  `internal/cli` (interface listing, flag defaults, server handler with
  `httptest`).
- Version stamping is broken (`-X` targets a non-existent package path and
  constants). Mention it when version output matters; do not fix it unasked.
- Remember that `lw` binds to whatever interface the user chooses and serves
  a whole directory. When you change defaults, flags or the Docker `CMD`, say
  what becomes reachable from the network.
- Interactive interface selection blocks for 7 seconds; in scripts and tests,
  always pass `--interface`, `--port` and `--no-browser`.
- Keep `README.md` usage examples in sync with flag changes, and update
  `README.dev.md` in the same commit when a `bin/` script or `make` target
  changes. If you add `make` targets, add a `help` target in the
  machine-parsable format.

## Strategic Requirement

The project's strategic requirement is defined in `REQUIREMENT.md` when that
file exists. Align non-trivial tasks with that requirement.
