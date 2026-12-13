# Changelog

All notable changes to this project are documented here.
Format follows Keep a Changelog (https://keepachangelog.com).

## [Unreleased]

## [0.4.0] - 2026-12-13

### Added

- Release archives for arm64 on Linux and macOS.
- The Docker image is published for linux/amd64 and linux/arm64.
- GitHub Actions which build and test the Go code and the Docker image, and on
  tags publish a GitHub release and the image on the GitHub container registry
  (`ghcr.io/feduxorg/local-webserver`); Docker Hub gets no new versions.

### Changed

- Hidden files and directories (except `.well-known`) are no longer served or
  listed.
- Symlinks which leave the served directory, and absolute symlinks, return 404.
- Only `GET` and `HEAD` are allowed.
- The Docker image runs as `nobody`; mounted files must be readable by it, and
  with `--network host` it cannot listen on port 80.
- `lw` exits if the directory does not exist or the port is taken, before
  opening the browser.
- Building needs Go 1.26 or newer.

### Fixed

- `bin/build` without `GOOS`/`GOARCH` builds linux/amd64 as documented, not for
  the build machine.

### Security

- Build with a supported Go version (Go 1.13 had 42 reachable standard library
  vulnerabilities).
- Prevent disclosure of dotfiles and of files outside the served directory.
- Prevent DNS rebinding on loopback, log forging, and unlimited slow
  connections; send `X-Content-Type-Options: nosniff`.
