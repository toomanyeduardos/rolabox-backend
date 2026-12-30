# Rolabox backend

The backend service for Rolabox, an Android music and podcast player. Its plans are in `docs/design/`:
`001-backend-service.md` for the service and `002-live-radio.md` for its first feature. Read the one a
task belongs to before starting.

## Architecture decisions

The architecture is defined by the ADRs in `docs/adr/`. This file only points to them.

@docs/adr/README.md

- Before adding a package, an import between packages, or a library, read the **Rules** section of
  the relevant ADR and follow it.
- If a request contradicts an accepted ADR, stop and say which ADR and rule. Don't deviate quietly,
  and don't edit the ADR to make the change fit.
- Where a design doc and an ADR differ, the ADR is right.
- The Android app has its own ADRs with the same numbers. Say "the app's ADR-NNN" when you mean one.

## Git workflow

The developer makes every commit. Never commit, push, rebase or open pull requests. Leave all changes
in the working tree for review.

## This repo is written to be public

Never put any of these in a file, including tests, samples and comments:

- Passwords, keys, tokens or connection strings
- The owner's email address, or billing and account details
- Legal advice or correspondence

## How we build

- Build something only when a feature needs it.
- Tests are part of every change, and never call an outside data source.
- Write Go the way experienced Go developers do. Don't carry over patterns from the Android app, such
  as `:api` and `:impl` modules, use cases, or an interface for every class.
- Explain a Go or backend term the first time a document uses it. The developer knows Kotlin and
  Android well, and is new to Go and backends.
