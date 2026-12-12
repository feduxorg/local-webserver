# Developer Guide

Developer and tooling documentation for `lw`. End-user documentation is in
[README.md](README.md). The default branch is `master`.

## Prerequisites

| Tool | Version found | Notes |
| --- | --- | --- |
| Go | `go.mod`: `go 1.26`, `toolchain go1.27.5`; Dockerfile: `golang:1.27.5-alpine` | Needs at least 1.26; keep `go.mod` and the Dockerfile in step |
| `make` | any | Only one target |
| POSIX shell | `sh` | `bin/setup` uses `bash`; `bin/docker/*` need a shell that knows `source` and `==` (bash, zsh) |
| Docker | any | For `bin/docker/*` |

Dependencies (`go.mod`): `alecthomas/kingpin` v2.2.6 (flags),
`gorilla/handlers` v1.5.2 (request logging), `skratchdot/open-golang`
(browser launch).

## Build

```sh
make build                            # = bin/build; linux/amd64 by default
GOOS=darwin GOARCH=arm64 bin/build    # any target; output: dist/<GOOS>/<GOARCH>/lw
GOOS=windows GOARCH=amd64 bin/build   # note: output is still named lw (no .exe)
```

`bin/build` runs `go build` with `CGO_ENABLED=0 -a -installsuffix cgo` and
`-ldflags "-w -s -X .../cli.CommitHash=... -X .../cli.BuildDate=..."` (the
`-X` flags have no effect, see Known issues). Extra arguments are passed to
`go build`, e.g. `bin/build -v`. `dist/` is git-ignored.

## Make targets

The Makefile has a single target and no `help` target (gap: AGENTS.md asks
for a machine-parsable `help` target once more targets are added).

| Target | Description |
| --- | --- |
| `make build` | Build `lw` for `$GOOS/$GOARCH` (default linux/amd64) by running `bin/build` |

## Scripts in `bin/`

| Script | What it does | Status |
| --- | --- | --- |
| `bin/build` | Static build into `dist/<GOOS>/<GOARCH>/lw` | Works |
| `bin/test` | `go test -v ./...` | Works: runs the `internal/cli` tests |
| `bin/setup` | `go get -d -v ./...` (fetch modules) | Obsolete in module mode; use `go mod download` |
| `bin/package` | `tar.gz` the binary into `dist/<GOOS>/<GOARCH>/local-webserver-<GOOS>_<GOARCH>.tar.gz`; needs `GOOS`/`GOARCH` matching a previous build | Works |
| `bin/docker/build` | `docker build -t $CI_REGISTRY/$CI_PROJECT_PATH:$CI_COMMIT_SHA -f docker/Dockerfile .` (defaults from `env.sh`: `registry-1.docker.com/feduxorg/local-webserver:latest`) | Fails under `dash` (`source`, `==`); run with `bash bin/docker/build` |
| `bin/docker/run [sh\|args]` | `docker run --rm` the image as `${CI_PROJECT_NAME}-1`; `sh` gives an interactive shell, other args are appended | Same shell caveat |
| `bin/docker/deploy` | `docker push` the tag from `env.sh` | Same shell caveat |

All scripts must be run from the repository root (they use relative paths).

Other useful commands:

```sh
go vet ./...            # passes
go mod download         # replacement for bin/setup
```

## Test

Tests live in `internal/cli`: interface list (`network_interfaces_test.go`),
served files (`filesystem_test.go`) and request handling (`server_test.go`).
`bin/test` (`go test -v ./...`) runs them; `go vet ./...` passes.
`filesystem_windows_test.go` (8.3 short names) only runs on Windows, which the
`windows` CI job covers. Check for
known vulnerabilities with
`go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...`, as CI does.

Manual smoke test without the interactive prompt (output recorded on
linux/arm64, hence `GOARCH=arm64` and `dist/linux/arm64/`; on amd64 use plain
`make build` and `dist/linux/amd64/lw`):

```sh
GOARCH=arm64 make build
./dist/linux/arm64/lw --no-browser --interface 127.0.0.1 --port 8089 &
curl -sI http://127.0.0.1:8089/index.html
# HTTP/1.1 301 Moved Permanently
# Location: ./
kill %1
```

The server log shows:

```text
Server listens on 127.0.0.1:8089

Requests:
127.0.0.1 - - [12/Dec/2026:00:43:27 +0100] "HEAD /index.html HTTP/1.1" 301 0 "" "curl/8.14.1"
```

Always pass `--interface`, `--port` and `--no-browser` in scripts and tests:
without `--interface` the interface prompt blocks for 7 seconds.

## CI and releases

GitHub Actions build and test on pull requests and on pushes to `main`; on
tags they also publish:

- `.github/workflows/go.yml`: `go vet`, `bin/test`, `govulncheck` and
  `bin/build` for linux and darwin (amd64, arm64) and windows (amd64); a second job
  runs the tests on Windows.
- `.github/workflows/dockerimage.yml`: builds the image with `buildx` for
  linux/amd64 and linux/arm64, starts both and checks that they answer, run as
  UID 65534 and contain a binary of their architecture.

Actions are pinned to commit SHAs; Renovate
(`helpers:pinGitHubActionDigests`) keeps the pins current.

Releasing means: update `CHANGES.md`, then push a tag, e.g.
`git tag lw-0.4.0 && git push origin lw-0.4.0`. After the tests pass, `go.yml`
creates the GitHub release with linux and darwin archives (amd64, arm64) and a
windows archive (amd64).
`dockerimage.yml` pushes `latest` and the version (the tag without `lw-`) as
multi-platform image to Docker Hub, which needs the repository secrets `DOCKER_USERNAME` and
`DOCKER_PASSWORD`. The version printed by
`lw --version` comes from the constant `LocalWebserverVersionNumber` in
`internal/cli/config.go` (currently `0.4.0`); bump it by hand.

## Conventions

- Changelog entries go under `## [Unreleased]` in [CHANGES.md](CHANGES.md)
  (Keep a Changelog).
- Keep `README.md` usage examples in sync with flag changes, and update this
  file in the same commit when a `bin/` script or `make` target changes.
- When changing defaults, flags or the Docker `CMD`, state what becomes
  reachable from the network: `lw` serves a whole directory on the chosen
  interface.

## Known issues

Flagged, not fixed (see AGENTS.md: propose a scoped modernisation step):

- `--silent` has no effect: `Config.ParseArgs` in `internal/cli/config.go`
  never copies the `silent` flag into `Config.Silent`.
- Version stamping is broken: `bin/build` sets
  `-X github.com/feduxorg/local-webserver/cli.CommitHash`, but the package is
  `internal/cli` and `CommitHash`/`BuildDate` are constants, so
  `lw --version` prints `v0.4.0-`.
- `bin/setup` uses `go get -d`, obsolete in module mode.
- `bin/docker/*` use `source` and `==` under `#!/usr/bin/env sh`, which fails
  where `sh` is dash.
- Windows builds are named `lw` without `.exe`.
