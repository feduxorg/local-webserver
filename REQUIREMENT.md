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
- No toolchain modernisation folded into feature work (Go 1.13, kingpin, the deprecated release and Docker actions stay until a separate, scoped modernisation step is approved).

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
