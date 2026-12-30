# Rolabox backend

The backend service for Rolabox, an Android music and podcast player with a click wheel. Its first
feature is **Live Radio**: a clean list of local US radio stations for the app to play.

It is at an early stage. Today it runs on a developer's computer, and serves the stations of California,
Utah and Wyoming from a saved sample.

## Run it

You need [Go](https://go.dev/doc/install) and `make`, which macOS includes with Apple's command line
tools. On a Mac with Homebrew, `brew install go` installs Go.

The API is only for approved apps, so it needs at least one API key to start. Create one for yourself:

```bash
make key
```

It shows the key once, and a line to put in a file named `.env` in this folder. Git ignores that file.
Then start the server:

```bash
make run
```

Open <http://localhost:8080/health>. It answers `{"status":"ok"}`. Press Ctrl+C to stop the server.

`localhost` means this computer, and `8080` is the port, a number that tells apart the programs
listening on it. If another program is using 8080, choose another with `PORT=9000 make run`.

Any other path needs the key, in a header:

```bash
curl -H "X-Api-Key: <your key>" "http://localhost:8080/v1/radio/stations?country=US&region=US-UT"
```

It answers with Utah's stations. Without the key, it answers `401`. The
[API contract](api/openapi.yaml) has every path.

## Clients

Each approved app is a **client**. They are listed in the setting `API_CLIENTS`, in JSON:

| Field | What it is |
| --- | --- |
| `name` | Identifies the client in the logs. Lower case letters, digits and hyphens |
| `keyHashes` | The hashes of its one or two keys, from `make key`. Never a key itself |
| `requestsPerMinute` | Its request limit, shared by everyone who uses the app |
| `off` | `true` to refuse it. Can be left out |

## Check it

```bash
make check
```

This checks the formatting, looks for common mistakes, and runs the tests and the checks of the
project's own rules. The first run takes longer, because Go downloads and builds the linter.

GitHub runs it on every pull request, with three more commands that you can also run:

- `make contract` checks the API contract, and that a change to it can't break a released app.
- `make secrets` looks for passwords and keys in every commit.
- `make vulnerabilities` looks for known security problems in Go and in the libraries we use.

`make` on its own lists every command.

## What is where

| Folder | What it is |
| --- | --- |
| `api` | The contract between the service and the apps, as an OpenAPI file |
| `cmd/api` | The program for the public API. It reads the settings, connects the parts and starts |
| `cmd/newkey` | A command that creates an API key |
| `internal/platform` | What any feature needs to run, such as the web server and its settings |
| `internal/radio` | Live Radio: its part of the API, and the rules that clean the list of stations |
| `internal/checks` | Tests of this repo's own rules, such as which package may use which |
| `tools` | The version of each development tool |
| `.github` | What GitHub runs on each pull request, and the automatic updates |
| `docs/adr` | The decisions behind the architecture, and the rules that follow from them |
| `docs/features` | How each feature behaves today |
| `docs/design` | The plans for the service and for Live Radio |

Each feature is a folder in `internal/`, next to `platform`.

## If you are new to Go

- A **package** is a folder of code. A **module** is the whole project, described in `go.mod`.
- A name that starts with a capital letter can be used from other packages. The rest are private.
- Code in `internal/` can't be used by other projects.
- Tests are in files that end in `_test.go`, next to the code they test.
- Functions return errors as values, so `if err != nil` is where a failure is handled.

[A Tour of Go](https://go.dev/tour/) teaches the language in the browser.

## How it is built

The design and the decisions are the developer's, written and built with an AI assistant. Start with the
[design of the service](docs/design/001-backend-service.md), then the
[architecture decisions](docs/adr/README.md).
