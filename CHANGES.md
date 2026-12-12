# Changelog

All notable changes to this project are documented here.
Format follows Keep a Changelog (https://keepachangelog.com).

## [Unreleased]

### Added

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

### Security

- Build with a supported Go version (Go 1.13 had 42 reachable standard library
  vulnerabilities).
- Prevent disclosure of dotfiles and of files outside the served directory.
- Prevent DNS rebinding on loopback, log forging, and unlimited slow
  connections; send `X-Content-Type-Options: nosniff`.
