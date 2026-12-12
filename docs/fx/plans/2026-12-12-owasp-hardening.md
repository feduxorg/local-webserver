# OWASP / CWE Hardening Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Plan-ID:** eadcb644

**Goal:** Close the OWASP Top 10 (2021) and MITRE CWE weaknesses in `lw`, its image and its CI, including GitHub issue #1.

**Approval:** The human partner sent "plan aproved" before this plan was written. It is executed without a second gate; nothing is pushed, merged or closed.

**Architecture:** All request hardening moves into `internal/cli` (testable with `httptest`); `cmd/lw` only wires it. File access goes through `os.Root`.

**Tech Stack:** Go 1.26 language / 1.27.5 toolchain, gorilla/handlers 1.5.2, GitHub Actions, Docker.

## Global Constraints

- No new flags, no configuration file (REQUIREMENT.md non-goals).
- No new third-party dependency.
- Default bind stays `127.0.0.1`.
- Not in scope: `--silent`, version stamping, `bin/setup`, `bin/docker/*`, kingpin.

## Findings (all reproduced or scanned on 3d10181)

| # | Finding | OWASP | CWE | Task |
|---|---------|-------|-----|------|
| 1 | CI builds with go.mod's Go 1.13: 42 reachable stdlib vulnerabilities | A06 | CWE-1104 | 1 |
| 2 | `.env`, `.git/config` served and listed | A01/A05 | CWE-538 | 2 |
| 3 | Symlinks escape the served directory | A01 | CWE-59 | 2 |
| 4 | Any `Host` accepted on loopback (DNS rebinding) | A01/A07 | CWE-350 | 3 |
| 5 | `DELETE`/`PUT`/`POST` answer 200 | A05 | CWE-650 | 3 |
| 6 | Userinfo in the request line forges log lines | A09 | CWE-117 | 3 |
| 7 | No server timeouts (slowloris) | A05 | CWE-400 | 3 |
| 8 | No `X-Content-Type-Options` | A05 | CWE-430 | 3 |
| 9 | `InterfaceList.Get(len)` panics | - | CWE-193 | 4 |
| 10 | `math/rand` port (gosec G404) | A02 | CWE-338 | 4 |
| 11 | Actions on mutable refs, `@master` gets Docker Hub password (issue #1) | A06/A08 | CWE-829 | 5 |
| 12 | Default `GITHUB_TOKEN` permissions; tag name interpolated into shell | A05/A03 | CWE-250, CWE-94 | 5 |
| 13 | Image runs as root on EOL bases | A05/A06 | CWE-250, CWE-1104 | 6 |

No finding: committed secrets (gitleaks, betterleaks), injection in the server, SSRF, XSS in directory listings (Go escapes names).

Accepted residual risk: no TLS/authentication (non-goal); directory listing is the product; non-loopback binds accept any `Host`; Windows 8.3 short names could reach dotfiles; open question in REQUIREMENT.md about a non-loopback warning stays with the human partner.

## Tasks

### Task 1: Toolchain and dependencies

**Files:** `go.mod`, `go.sum`

- [ ] `go mod edit -go=1.26 -toolchain=go1.27.5`
- [ ] `go get github.com/gorilla/handlers@v1.5.2 && go mod tidy`
- [ ] `go vet ./... && go test ./... && govulncheck ./...` pass
- [ ] Commit

### Task 2: Confined file system

**Files:** create `internal/cli/filesystem.go`, `internal/cli/filesystem_test.go`

**Interfaces:** Produces `NewSafeFileSystem(root *os.Root) http.FileSystem`.

- [ ] Failing tests: dotfile 404, nested dotfile 404, `.well-known` 200, dotfiles absent from listing, escaping symlink 404, relative inside symlink 200
- [ ] Implement wrapper over `http.FS(root.FS())` with `isHidden(name string) bool`
- [ ] Tests pass, commit

### Task 3: Handler chain and server

**Files:** replace `internal/cli/server.go`, create `internal/cli/server_test.go`, modify `cmd/lw/main.go`

**Interfaces:** Produces `NewHandler(fs http.FileSystem, bindHost string, accessLog io.Writer) http.Handler` and `NewServer(h http.Handler) *http.Server`.

- [ ] Failing tests: foreign Host on loopback 403, `localhost`/`127.0.0.1`/`[::1]` 200, any Host on `0.0.0.0` 200, DELETE 405 with `Allow`, `nosniff` set, userinfo never reaches the log, timeouts non-zero
- [ ] Implement, wire `main.go` (listen before opening the browser)
- [ ] Tests pass, `curl` probe of the binary, commit

### Task 4: Index bounds and port randomness

**Files:** `internal/cli/network_interfaces.go`, `internal/cli/config.go`, tests

- [ ] Failing test: `Get(Count())` returns `InvalidNetworkInterfaceError`
- [ ] `>=` in `Get`; `crypto/rand` in `randomInt`
- [ ] Tests pass, commit

### Task 5: CI

**Files:** `.github/workflows/go.yml`, `.github/workflows/dockerimage.yml`, `renovate.json`

- [ ] Pin actions to commit SHAs, least-privilege `permissions`, replace archived release actions with `gh`, replace `actions-hub/*` with `docker/login-action`, login only on tags, tag name via `env`
- [ ] `actionlint` passes, commit

### Task 6: Image

**Files:** `docker/Dockerfile`

- [ ] `golang:1.27.5-alpine`, `alpine:3.24`, `USER 65534:65534`
- [ ] Build, run, `curl`; commit

### Task 7: Documentation

**Files:** `README.md`, `README.dev.md`, `AGENTS.md`, `REQUIREMENT.md`, `CHANGES.md`, `CHANGES.llm.md`

- [ ] Describe behaviour changes, remove stale Go 1.13 / deprecated-action statements, commit
