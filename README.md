# Local Webserver

## Introduction

This repository provides `lw`, a local webserver which serves the local
directory in which it is stored.

![Description](resources/description.png)

If the server is stored at `/home/user/tmp/mydir/lw` it will serve
all files in `/home/user/tmp/mydir/` - please see the ["Usage"](#usage)-section
for a more complete example.

After starting, the server opens `http://<interface>:<port>/index.html` in
your web browser. You can also choose the network interface the server should
listen on.

To open the browser with the url, `open` is used on Mac OS X, `start` under
Windows and `xdg-open` on Linux/Other operating systems.

You may want to use `lw` to ...

* share data on demand from your local machine without the hassle of filesystem
  permissions or setting up a network share
* serve a built presentation &ndash; e.g. [`reveal.js`](https://github.com/hakimel/reveal.js)
* load data from your local machine onto some network device

What makes `lw` so nice and sweet?

* It's just one single executable
* It has just a few options and does not use a configuration file
* It can be compiled for multiple platforms - e.g. Mac OS X, Windows and Linux
* It chooses a random port on startup, so there's no conflict with other
  instances of `lw` &ndash; can be overridden
* You can choose which interface the server should listen on.

> **Security note:** `lw` serves the whole directory, including
> subdirectories, to everyone who can reach the chosen interface. Pick
> `127.0.0.1` unless you really want to share with your network.

What `lw` refuses to do:

* Hidden files and directories (`.env`, `.git/`, `.ssh/`) are neither served
  nor listed; `.well-known` is the exception.
* Symlinks which point outside of the served directory return `404`. Absolute
  symlinks do so too, even if they point inside; use relative ones.
* Only `GET` and `HEAD` are allowed.
* On a loopback interface, requests must use `localhost` or a loopback address
  as host name, which protects against DNS rebinding. Behind a reverse proxy,
  have it send such a `Host` header.

There is no TLS and no authentication.

## Quick start

Download a release (see below) or build from source with Go:

```sh
git clone https://github.com/feduxorg/local-webserver.git
cd local-webserver
make build                                 # writes dist/linux/amd64/lw
GOOS=darwin GOARCH=arm64 bin/build         # or any other platform: dist/<GOOS>/<GOARCH>/lw
```

Serve the current directory on localhost, port 8080, without the interface
prompt and without opening a browser:

```sh
./dist/linux/amd64/lw --directory "$PWD" --interface 127.0.0.1 --port 8080 --no-browser
```

## Download

You can use the following commandline to download and extract the current
version of "local-webserver" to the current working directory. You find all
releases of "local-webserver"
[here: https://github.com/feduxorg/local-webserver/releases/latest](https://github.com/feduxorg/local-webserver/releases/latest).
Each release archive contains a single binary named `lw`.

* Linux

  ~~~sh
  curl -s https://api.github.com/repos/feduxorg/local-webserver/releases/latest \
  | grep -e "browser_download_url.*linux.*" \
  | cut -d : -f 2,3 \
  | tr -d \" \
  | xargs -I {} sh -c 'curl -L {} | tar -xzf -'
  ~~~

* Windows

  ~~~sh
  curl -s https://api.github.com/repos/feduxorg/local-webserver/releases/latest \
  | grep -e "browser_download_url.*windows.*" \
  | cut -d : -f 2,3 \
  | tr -d \" \
  | xargs -I {} sh -c 'curl -L {} | tar -xzf -'
  ~~~

* MacOS

  ~~~sh
  curl -s https://api.github.com/repos/feduxorg/local-webserver/releases/latest \
  | grep -e "browser_download_url.*darwin.*" \
  | cut -d : -f 2,3 \
  | tr -d \" \
  | xargs -I {} sh -c 'curl -L {} | tar -xzf -'
  ~~~

Releases are built for `amd64` only (Linux, Windows, macOS). For other
architectures, e.g. Apple Silicon, build from source (see Quick start).

## Usage

```text
usage: lw [<flags>]

Flags:
  --help          Show context-sensitive help (also try --help-long and
                  --help-man).
  --port=50347    The port to be used.
  --interface=""  The network interface to be used. If not given a list is
                  presented you can choose from.
  --silent        Make server silent
  --directory="/path/to/the/lw/binary"
                  Directory to serve files from
  --browser       Open in browser
  --version       Show application version.
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `--port` | random, 1024 to 65534 | TCP port to listen on |
| `--interface` | none: ask interactively | Address to bind to, e.g. `127.0.0.1`, `0.0.0.0`, `::1` (IPv6 addresses are bracketed automatically) |
| `--directory` | directory containing the `lw` binary | Directory to serve |
| `--browser` / `--no-browser` | `--browser` | Open the URL in the default browser |
| `--silent` | off | Intended to suppress output; currently has no effect (see [README.dev.md](README.dev.md#known-issues)) |
| `--version` | | Print the version, e.g. `v0.1.0-` |

If `--interface` is not given, the server will ask you which interface it
should use on startup. If you do nothing and wait 7s or press ENTER
127.0.0.1 will be chosen. In scripts, always pass `--interface`, `--port` and
`--no-browser` so nothing blocks.

### Start server with random port (1023 < port < 65535) and `localhost` as interface (mind the `*` ) and be verbose:

~~~
./lw
# => Available Interfaces
# => [ 1]               enp0s25: 151.217.104.62
# => [ 2]               enp0s25: 2001:67c:20a1:1104:7cab:7900:6e5:49bd
# => [ 3]*                   lo: 127.0.0.1
# => [ 4]                    lo: ::1
# => [ 5]              vboxnet0: 192.168.99.1
# => Enter Number [1-5] (Timeout: 7s, Default: 3, Press Enter for Default):
~~~

### Start server with port and interface defined

~~~
./lw --port 1234 --interface 127.0.0.2
# => Open browser with http://127.0.0.2:1234/index.html
# => Server listens on 127.0.0.2:1234
# =>
# => Requests:
~~~

### Serve a different directory

~~~
./lw --directory /usr/share/doc
# or
./lw --directory ~/
# =>
# => Available Interfaces
# => [ 1]               enp0s25: 151.217.104.62
# => [ 2]               enp0s25: 2001:67c:20a1:1104:7cab:7900:6e5:49bd
# => [ 3]*                   lo: 127.0.0.1
# => [ 4]                    lo: ::1
# => [ 5]              vboxnet0: 192.168.99.1
# => Enter Number [1-5] (Timeout: 7s, Default: 3, Press Enter for Default):
# =>
# => Server listens on 127.0.0.1:17150
# =>
# => Requests:
~~~

### Serve without opening a browser and watch the request log

Every request is logged in Apache combined log format:

~~~
./lw --directory ./slides --interface 127.0.0.1 --port 8089 --no-browser
# => Server listens on 127.0.0.1:8089
# =>
# => Requests:
# => 127.0.0.1 - - [12/Dec/2026:00:43:27 +0100] "HEAD /index.html HTTP/1.1" 301 0 "" "curl/8.14.1"
~~~

(The `301` is Go's file server redirecting `/index.html` to `./`, which then
serves `index.html`.)

### Share with your network

~~~
./lw --interface 0.0.0.0 --port 8080 --no-browser
~~~

Everyone who can reach your machine on port 8080 can now read the directory.

### Run in Docker

The image serves `/data` on port 80 (`--interface=0.0.0.0 --port=80 --no-browser`):

~~~sh
# image published to Docker Hub by CI on tags
docker run --rm -p 8080:80 -v "$PWD:/data:ro" feduxorg/local-webserver:latest

# or build it locally
bin/docker/build    # tags registry-1.docker.com/feduxorg/local-webserver:latest
docker run --rm -p 8080:80 -v "$PWD:/data:ro" registry-1.docker.com/feduxorg/local-webserver:latest
~~~

The local tag comes from `env.sh` (`$CI_REGISTRY/$CI_PROJECT_PATH:$CI_COMMIT_SHA`);
override the variables in the environment, e.g. `CI_COMMIT_SHA=dev bin/docker/build`.
Then open `http://localhost:8080/`.

The server runs as `nobody` (UID 65534), so the files mounted at `/data` must be
readable by that user. To run it as yourself, add `--user "$(id -u):$(id -g)"`.

Docker's default network lets this user listen on port 80. With
`--network host`, or on runtimes which reserve ports below 1024, it cannot; add
`--user 0`, or run `lw` with another `--port`.

## Repository layout

| Path | Content |
| --- | --- |
| `cmd/lw/main.go` | Entry point: signal handling, browser launch, HTTP file server |
| `internal/cli/` | Flags and version (`config.go`), interface selection (`network_interfaces.go`), output helpers, server type |
| `bin/` | Developer scripts: `build`, `test`, `setup`, `package`, `docker/{build,run,deploy}` |
| `docker/Dockerfile` | Multi-stage image serving `/data` on port 80 |
| `env.sh` | Defaults for the Docker scripts (registry, tag, project path) |
| `resources/` | Icons and the README illustration |

## Development

This project was built with Google `Go`. See [this
page](https://golang.org/doc/) for some documentation about developing software
with "Go". If you're interested to cross-compile this application: I wrote an
[blog article](https://www.fedux.org/articles/2017/07/29/bootstrapping-go.html)
about how a setup an environment for that.

Requirements: [`Go`](http://golang.org), `make` and a
[`Bourne (compatible) shell`](http://en.wikipedia.org/wiki/Bourne_shell).

```bash
bin/setup             # fetch Go modules
./bin/build           # build into dist/<GOOS>/<GOARCH>/lw (defaults GOOS=linux, GOARCH=amd64)
./bin/docker/build    # build the docker image
```

All scripts, CI, release flow and known issues are documented in
[README.dev.md](README.dev.md).

## For agents and contributors

- [AGENTS.md](AGENTS.md): agent instructions, layout and known issues.
- [README.dev.md](README.dev.md): toolchain, every script and make target,
  tests, CI and releases.
- [REQUIREMENT.md](REQUIREMENT.md): strategic requirement.
- [CHANGES.md](CHANGES.md): changelog.

## License

Please see the [LICENSE.md](LICENSE.md).
