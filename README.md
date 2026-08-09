# Static Comics

Static Comics is a terminal application for searching, reading, and downloading
manga and comics. It includes built-in providers, Lua custom scrapers, multiple
export formats, an interactive TUI, inline JSON output, local history, caching,
and optional AniList integration.

> **Clean break:** Static Comics does not read or migrate any previous application
> configuration, history, AniList state, custom sources, cache, or temporary state.
> Start with the new Static Comics configuration and
> `STATIC_COMICS_*` environment contract.

## Current status

There is intentionally no published Static Comics release yet. Installers,
package integrations, prebuilt downloads, and release-based update workflows
will be documented after the first release. For now, build from source.

## Features

- Lua 5.1 custom scrapers alongside built-in Mangadex, Manganelo, Manganato,
  and Mangapill sources.
- Download and read chapters as PDF, CBZ, ZIP, or plain images.
- Interactive TUI, mini mode, and scriptable inline JSON mode.
- Local history and caching for faster repeated use.
- Optional metadata and AniList integration.
- A single binary with no runtime dependency on Lua or a separate scraper VM.

## Build from source

Install [Go](https://go.dev/doc/install), then build from this checked-out
source tree:

```shell
make build
./static-comics version --short
```

To install the binary into Go's binary directory:

```shell
make install
```

The equivalent direct commands are:

```shell
go build -o static-comics \
  -ldflags "-X 'github.com/ryanmccool/static-comics/constant.BuiltAt=$(date -u)' \
  -X 'github.com/ryanmccool/static-comics/constant.BuiltBy=$(whoami)' \
  -X 'github.com/ryanmccool/static-comics/constant.Revision=$(git rev-parse --short HEAD)' -s -w"
go install -ldflags "-X 'github.com/ryanmccool/static-comics/constant.BuiltAt=$(date -u)' \
  -X 'github.com/ryanmccool/static-comics/constant.BuiltBy=$(whoami)' \
  -X 'github.com/ryanmccool/static-comics/constant.Revision=$(git rev-parse --short HEAD)' -s -w"
```

Cross-compile by setting `GOOS` and `GOARCH`, for example:

```shell
GOOS=windows GOARCH=amd64 make build
```

Future prebuilt releases and supported installation channels will be listed
here only after they exist.

## Updating

Source builds are updated by rebuilding from source. Until a release exists,
`static-comics update --check` reports that no published release is available
and does not change the installation.

## Usage

Run `static-comics` for the TUI, or use the command-line modes:

```shell
static-comics mini
static-comics inline schema
static-comics help
```

Inline mode is intended for automation. Its JSON contract retains the existing
`Mangal`/`mangal` compatibility fields.

## Configuration

Static Comics uses TOML configuration under the `static-comics.toml` filename.
Use `static-comics where --config` to find the configuration directory and
`static-comics env` to list the current environment contract.

`STATIC_COMICS_CONFIG_PATH` may select a dedicated private configuration
directory. On Unix, new configuration directories are created with mode `0700`
and configuration files are enforced as `0600`; Windows relies on account ACLs.

Useful commands include:

```shell
static-comics config get
static-comics config set
static-comics config reset
static-comics config info
static-comics config write
```

## Custom scrapers

The default scraper registry is the existing verified external compatibility
registry [ryanmccool/static-mangal-scrapers](https://github.com/ryanmccool/static-mangal-scrapers),
pinned to revision `2a77a1502f0d4cac1de61a4ccd28db6cbcd995db`. It remains the
deliberate old-name external dependency until a verified replacement registry
exists. Static Comics does not claim ownership of that registry.

Browse and install its signed scrapers with:

```shell
static-comics sources install
```

Create a local scraper template with:

```shell
static-comics sources gen --name example --url https://example.com
```

Local sources are stored under the directory reported by
`static-comics where --sources` and can be tested with
`static-comics run <filepath>`.

## AniList

AniList integration can fetch metadata and optionally synchronize reading
progress. It is disabled for account synchronization by default; configure it
through the documented `anilist.*` settings and protect credentials as you
would any other plaintext configuration value.
