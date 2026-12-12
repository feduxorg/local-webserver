# Agent Changelog

Agent-facing record of notable changes made by AI agents in this project.
One entry per change set: what changed, why, and how it was verified. Newest
entries on top.

## [Unreleased]

- 2026-12-13 Added GitHub Actions for Go (including Windows) and the Docker image with publishing on tags — requested by Dennis after the workflows had been removed — verification: actionlint and local runs with act; results on GitHub in the pull request
- 2026-12-12 OWASP Top 10 / CWE hardening of server and image (Plan-ID eadcb644, docs/fx/plans/2026-12-12-owasp-hardening.md) — requested by the human partner, including GitHub issue #1 — verification: new tests failed before and pass after; govulncheck reports nothing; curl probes against the binary and the container; the workflow changes were dropped because main removed the workflows, which also removes the subject of issue #1
- 2026-12-12 Fixed the "unknown interface number" error message (`strconv.Itoa` instead of `string(int)`, which yielded a rune and made `go vet`/`go test` fail), added the first test, updated README.dev.md/AGENTS.md, and filled REQUIREMENT.md with the strategic requirement of `lw` (open questions on releases and a non-loopback warning) — vet was red and REQUIREMENT.md was still the fx template — verification: the new test failed before the fix and passes after it; `go vet ./...` and `go test ./...` pass; grep shows no template placeholders, the title and the four section headings
- 2026-12-12 Added agent setup with fx 9.16.0 (AGENTS.md, REQUIREMENT.md stub, changelogs, README stubs, .gitignore entries) — first-time project onboarding for agent work — verification: grep of AGENTS.md for every required rule, git status
