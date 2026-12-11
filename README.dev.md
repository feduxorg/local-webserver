# Developer Guide

Developer and tooling documentation for `lw`. End-user documentation belongs
in `README.md`.

## Prerequisites

- Go (`go.mod` declares 1.13; any current Go builds it)
- `make` and a POSIX shell
- Docker for the image

## Build

```sh
make build                              # linux/amd64 by default
GOOS=darwin GOARCH=arm64 bin/build      # any target; output: dist/<GOOS>/<GOARCH>/lw
```

## Commands

The Makefile has a single target and no `help` target yet:

```
make build      # build lw (runs bin/build)
```

Scripts in `bin/`:

```sh
bin/build                            # CGO_ENABLED=0 build into dist/<GOOS>/<GOARCH>/lw
bin/test                             # go test -v ./...
bin/setup                            # go get -d -v ./... (fetch modules)
GOOS=linux GOARCH=amd64 bin/package  # dist/<GOOS>/<GOARCH>/local-webserver-<GOOS>_<GOARCH>.tar.gz
bin/docker/build                     # docker build -f docker/Dockerfile, tag from env.sh
bin/docker/run [sh|args]             # run the image ("sh" for an interactive shell)
bin/docker/deploy                    # docker push the tag from env.sh
go vet ./...                         # vet
```

Keep this section in sync with the Makefile and `bin/`: when a target or
script changes, update these docs in the same commit.

## Test

`bin/test` runs `go test -v ./...`; there are no test files yet. Manual
check without the interactive prompt:

```sh
./dist/linux/amd64/lw --no-browser --interface 127.0.0.1 --port 8080 &
curl -sI http://127.0.0.1:8080/
```

## Conventions

- GitHub Actions (`.github/workflows/go.yml`) tests and cross-builds on every
  push and creates a release with tarballs on tags;
  `.github/workflows/dockerimage.yml` pushes the Docker image on tags.
- The default branch is `master`.
