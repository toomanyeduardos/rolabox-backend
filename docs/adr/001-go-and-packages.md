# ADR-001: Go, its standard library, and one package per feature

- **Status:** Accepted
- **Date:** 2026-12-29
- **Author:** Eduardo Flores
- **Reviewers:** AI-assisted review
- **Revised 2026-12-29:** Rules 1 to 3 are now `[enforced]`. BE_INFRA/02 added their check. Tool
  versions are fixed in `tools/`, where Dependabot can update them.
- **Revised 2026-12-29:** `cmd/` can also hold small commands for the developer. The first,
  `cmd/newkey`, creates an API key, and doesn't belong in the public API's program.

## Context

This is the first backend for Rolabox, an Android app written in Kotlin. It is built by one
developer who knows Kotlin well and is new to both Go and backends, working with an AI assistant.
Part of its purpose is to be built the way an experienced backend team would build it.

It is a small service that answers web requests with data from a database, and runs a job once a
month. To cost nothing at launch, it shuts down when nobody uses it, so the first request after a
quiet period waits for it to start.

It starts with one feature, Live Radio, and podcasts are expected to follow. A second feature must be
possible to add without changing the first, and to move to a service of its own later if there is a
measured reason.

One codebase is deployed in three roles: the public API, the admin site and the jobs. The
[service's design doc](../design/001-backend-service.md) explains why.

## Decision

### Language and framework

We will write the service in **Go**, with **no web framework**. Go's standard library includes a web
server and a router, in `net/http`, that are used in production as they are. It also covers JSON,
structured logs (`log/slog`) and tests.

A library is added when the standard library would leave us writing and maintaining something hard,
such as a Postgres driver.

### Layout

In Go, a **package** is a folder of code, and a **module** is the whole project, with its
dependencies listed in `go.mod`. The whole backend is one module in one Git repo, with every feature
in it. It follows [Go's own layout for servers](https://go.dev/doc/modules/layout):

```
go.mod
cmd/
  api/         the public API
  admin/       the admin site
  jobs/        the scheduled jobs
  newkey/      a command for the developer, which creates an API key
internal/
  platform/    what any feature needs to run
  radio/       the Live Radio feature
  checks/      tests of this repo's own rules
tools/         the version of each development tool
```

Each folder is created when something needs it, not before. The first is `cmd/api`.

| Part | What it holds |
| --- | --- |
| `cmd/<role>` | One small program per role. It reads the settings, connects the parts and starts |
| `cmd/<command>` | A small command that the developer runs by hand. It is never deployed |
| `internal/platform` | What is needed to run any feature: configuration, the database connection, logging, errors, API keys, request limits, admin login and the audit log. Each is a package inside it |
| `internal/<feature>` | Everything about one feature: its endpoints, its logic, its jobs, its queries and its section of the admin site |

```mermaid
flowchart LR
    cmd["cmd/api, cmd/admin, cmd/jobs"] --> radio[internal/radio]
    cmd -.->|later| podcasts[internal/podcasts]
    cmd --> platform[internal/platform]
    radio --> platform
    podcasts -.-> platform
```

An arrow means "may import". Any folder directly inside `internal/`, other than `platform` and
`checks`, is a feature. The check of the rules uses that definition, so a new feature follows them
without being added to a list.

**One program per role.** The public API's program doesn't import the admin code, so an admin page
can't be exposed by a wrong setting. They are still one codebase, tested and released together.

**What belongs in `platform`.** Something goes there when it is about running the service. Something
about content, such as stations or episodes, stays in its feature. When a second feature needs the
same thing, the shared part can move to `platform`, without anything specific to either feature.

### Inside a feature

A feature's code has up to three parts, all in the feature's own package:

```mermaid
flowchart LR
    request[Web request] --> handler[Handler]
    handler --> logic[Logic]
    job[Job] --> logic
    logic --> store[Store]
    store --> db[(Stored data)]
```

- A **handler** reads a web request, asks for what it needs, and writes the response.
- The **logic** is the feature's rules, such as merging duplicate stations. It knows nothing about web
  requests or the database. When there are no rules to apply, a handler uses the store directly.
- A **store** is the only part that reads and writes stored data. It is what the Android app calls a
  repository. Live Radio's first store reads a saved file, and a later one reads Postgres, without
  changing the other parts.

The parts of `platform` that keep data, such as API keys, have stores too. How a store talks to
Postgres is for the database ADR, written before stage 5.

### Style

We write Go the way Go developers do, not Kotlin in Go's syntax. In particular:

- A type receives what it needs through a constructor function, such as `NewHandler(store)`. The
  program in `cmd/` calls the constructors, with no dependency injection library.
- An interface is small, and is declared by the package that uses it, not the one that implements it.
  There is one only where something has to be replaced, as in a test.
- Errors are returned, with context added on the way up, and are never ignored silently.
- A function that does network or database work takes a `context.Context` first, so it can be
  cancelled or time out.

### Tools

`make check` checks the formatting (`gofmt`), and runs the linters (`golangci-lint`) and the tests,
with Go's race detector. Two more commands look for secrets
(`gitleaks`) and for known security problems (`govulncheck`). GitHub runs all of them on every pull
request.

The Go version is fixed in `go.mod`. Each tool's version is fixed in a small `go.mod` of its own in
`tools/`, so that tools don't affect each other or the service.

## Alternatives considered

- **Kotlin with Ktor.** The strongest alternative, and the first plan: the developer already knows the
  language and tools. But it runs on the JVM, which starts more slowly and uses more memory, and that
  shows in a service that shuts down when idle. Go is also more widely used for small cloud services.
- **Kotlin or Java with Spring Boot.** Very common in large companies, with ready-made parts for almost
  everything. It has the same JVM costs, and more happens out of sight.
- **Python with FastAPI.** Quick to write, and strong for data work. Types are optional and aren't
  checked when it runs, and cleaning one list a month doesn't need its data tools.
- **TypeScript with Node.** Popular, with good hosting options. It has no advantage here over Go, and
  usually brings many more dependencies.
- **A Go framework, such as Gin or Echo.** They add shortcuts for reading and checking requests. They
  also bring their own way of writing handlers, which ties the code to them.
- **chi, a small router for Go.** It works with standard handlers, and is good at applying a check to a
  group of paths. The standard router is enough for a few endpoints. Since chi uses the same handlers,
  moving to it later would be a small change.
- **A Go module for each feature.** Go supports it, but it is meant for parts with their own versions
  and releases. A check on imports gives the same boundary with less work.
- **A service per feature from the start.** The strongest boundary. With one developer, it adds network
  failures and more deployments, with no benefit yet.
- **A Git repo per feature.** Common where each team owns its own service. Here, one change could need
  several pull requests, and each repo would need its own pipeline.

## Consequences

- The service starts quickly, uses little memory, and is deployed as small self-contained programs.
- There are few dependencies to update, and little that happens out of sight.
- **The developer is learning Go while building with it.** Reviewing the assistant's code is harder at
  first. Strict linters, tests and small changes help, but don't replace being able to read it.
- No code or build tools are shared with the app. What the two have in common is the API contract.
- Go is more explicit than Kotlin: errors are handled by hand, and simple code takes more lines.
- Two features that need the same thing can't borrow it from each other. It is moved to `platform`, or
  written twice.

## Rules

1. `[enforced]` `internal/platform` imports no other package of this repo outside itself.
2. `[enforced]` A feature imports no package of this repo except its own and those in
   `internal/platform`.
3. `[enforced]` Nothing imports a package in `cmd/`.
4. `[planned: stage 5]` A feature reads and writes only the tables in its own Postgres schema.
5. `[convention]` `internal/platform` holds nothing about any feature's content. It never mentions
   stations or episodes.
6. `[convention]` A program in `cmd/` only reads settings, connects parts and starts. It holds no
   feature logic.
7. `[convention]` Web requests are handled with `net/http`, without a framework. A library is added only
   when the standard library would leave us maintaining something hard.
8. `[convention]` Types receive what they need through constructor functions, called in `cmd/`. There is
   no dependency injection library.
9. `[convention]` An interface is declared by the package that uses it, and only where something has to
   be replaced.
10. `[convention]` Only a store reads or writes stored data. Handlers and logic contain no queries.

**How they are checked:**

| Rules | Check |
| --- | --- |
| 1 to 3 | A test in `internal/checks` reads the imports of every package, tests included, and fails with the number of the broken rule. It has an allowed and a forbidden case for each rule. Go itself also refuses to import a program |
| 4 | Each feature's database tests run on a real Postgres that has only the schemas of that feature and `platform`. A query on another feature's table fails, because the table isn't there. The database ADR, written before stage 5, settles the details |
| 5 | In part by rule 1: `platform` can't use a feature's code. A test can't tell what code is about, so the rest is for review |
| 6 to 10 | Review |
