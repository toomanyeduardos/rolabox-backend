# ADR-002: The API contract

- **Status:** Accepted
- **Date:** 2026-12-29
- **Author:** Eduardo Flores
- **Reviewers:** AI-assisted review
- **Revised 2026-12-29:** Rule 4 is now `[enforced]`. BE_INFRA/05 added API keys, and the details of the
  request limit.
- **Revised 2026-12-29:** Rule 3 is now `[enforced]`. BE_RADIO/02 added its test, and the router's errors now
  follow the format.

## Context

The Rolabox app will call this service, and other approved apps may follow. Once a version of an app is
released, we can't change it, and some people never update. So what the service sends has to keep working
for as long as anyone has an old version installed.

The app and the service are in separate repos, and share no code. They need one description of the API
that both can trust, written before either side is built.

The API serves only public data, and nothing about a person. It is on the public internet, with a hosting
bill to protect.

The [service's design](../design/001-backend-service.md#public-api) says what the API is for, and the
[design of Live Radio](../design/002-live-radio.md#public-api) sketches its first endpoints.

## Decision

### One file is the contract

The contract is [`api/openapi.yaml`](../../api/openapi.yaml). **OpenAPI** is a standard format that
describes an API's paths, parameters, answers and errors, and that many tools can read.

It is written by hand, and changed before the code or together with it. It uses OpenAPI 3.0, which more
tools support than the newer 3.1.

### Versions

Every feature's path starts with `/v1` and the feature's name, such as `/v1/radio/stations`. `/health` is
for the host, and has no version.

Within `/v1`, a change can only add:

| Allowed | Not allowed |
| --- | --- |
| A new path | Removing or renaming a path or a parameter |
| A new field in an answer | Removing or renaming a field, or changing its type or meaning |
| A new optional parameter | A new required parameter, or requiring one that was optional |
| Always sending a field that was optional | No longer always sending a field that was |

Anything else needs that path in `/v2`, with `/v1` still working for the apps that use it.

For this to work, an app has to ignore a field or a value that it doesn't know. The contract says so. Text
with a set of known values, such as `removedBy`, is described in words and not as a fixed list, because
some generated code fails on a value outside the list.

**Until the first app is released,** nobody depends on the contract. The developer can merge a breaking
change to `/v1` although the check fails, with the reason in the pull request.

### Fields without a value

A field with no value is left out. It is never `null`, zero or a placeholder. This matters for Live Radio:
6% of the stations in our saved sample have no known bitrate, so `bitrateKbps` isn't always sent.

### API keys

Each approved app is a **client** with its own key, sent in the `X-Api-Key` header. Every path needs one,
except `/health`. A key is never in a URL, because URLs end up in logs.

- **A key identifies an app, and isn't a secret that protects data.** Anyone can extract it from the app.
  It lets us limit, measure and switch off one client without touching the others.
- We store only a **hash** of each key: a value that is computed from the key, and can't be turned back
  into it.
- A client can have two working keys, so a new app version can change to a new one while older versions
  keep the old one.
- A missing, unknown or switched-off key gets the same `401`, which doesn't say which it was.
- Over its request limit, a client gets a `429`, with the seconds to wait in `Retry-After`.
- The limit is **for the whole client**, so everyone who uses an app shares it. It protects the bill, and
  isn't meant to be reached. The service counts requests in memory: each running copy has its own count,
  so the real limit is multiplied by the number of copies, which hosting keeps small.
- Without a valid list of clients, the service doesn't start. A deployment with a bad setting then fails,
  instead of refusing every app.

### Errors

Every error has the format of [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457), the internet standard for
errors in an API, with the type `application/problem+json`:

```json
{ "title": "Not Found", "status": 404, "detail": "there is no region US-ZZ" }
```

An app decides what to do by the status code. `detail` is for a developer to read, and can change at any
time. It never contains a key, or anything internal such as a query or a file name.

### Saved copies

An answer that an app keeps has an `ETag`, a label for that version of it. The app sends it back in
`If-None-Match`, and gets an empty `304 Not Modified` if nothing has changed. `Cache-Control` says how long
to wait before asking again. It is `private`, so that a shared cache between the app and the service
doesn't hand an answer to someone without a key.

### Testing

Three checks, for three ways to break the contract:

| Risk | Check |
| --- | --- |
| The file is wrong | `make contract` validates it, and checks that each example fits its description |
| A change breaks a released app | `make contract` compares the file with the one on `main` |
| The code doesn't do what the file says | Tests compare the real answers with the file |

The tests read the file with [`kin-openapi`](https://github.com/getkin/kin-openapi), a library that only test
files import, so it isn't part of the deployed program. They also fail on a field that the code sends and
the file doesn't have.

The other two use [`oasdiff`](https://github.com/oasdiff/oasdiff), and run on every pull request. By
default it accepts removing a field that isn't always sent, or anything marked as deprecated first. An old
app can depend on both, so [`api/severity.txt`](../../api/severity.txt) makes them fail.

## Alternatives considered

- **Generating the file from the code.** The two can't differ. But the contract would then follow the code,
  and a careless change in Go would change it unnoticed. It also couldn't exist before the code.
- **Generating Go code from the file.** Also keeps them the same. For a few read-only endpoints, it adds a
  tool and code nobody wrote, to save very little.
- **No file, only documentation.** Less work, but nothing could check it.
- **GraphQL or gRPC.** GraphQL lets an app choose its fields, and gRPC is compact with strict types. Both
  bring libraries on each side, and make plain HTTP caching harder. We serve a few small lists.
- **The version in a header, or a date.** Paths stay the same, but a request is harder to read, to try in a
  browser and to send to another service.
- **Our own error format.** A few characters shorter. The standard one is already known by developers and
  tools, and can be extended.
- **User sign-in instead of keys.** Real protection, but Live Radio works for people without an account.
- **A limit for each IP address too.** One abuser couldn't use up the whole client's limit. But the service
  would handle an address for each user, and phones on one mobile network can share one. An app that gets a
  `429` uses its saved copy, so the harm is small.
- **Play Integrity from the start,** which proves that a request comes from a genuine copy of the app. It
  ties the API to Android and to Google. It is the next step if a key is abused.
- **Checking for breaking changes only in review.** They are easy to miss, and can't be undone once an app
  is released.

## Consequences

- App work can start from the file, before the endpoints exist.
- A mistake in a field's name stays until `/v2`, so names deserve care in review.
- Every change to an endpoint is made in two places, the file and the code.
- The check can't see a change of meaning, such as `bitrateKbps` in another unit. That is for review.
- Go's router answers an unknown path in plain text, so the service has a little code that replaces it.
- An error from the host, such as when the spend cap pauses the service, doesn't have our format.

## Rules

1. `[enforced]` `api/openapi.yaml` is valid, and its examples match its descriptions.
2. `[enforced]` A change to the contract doesn't break a released app: within `/v1`, nothing is removed,
   renamed, given another type or newly required. Until the first app is released, the developer can
   accept a break, with the reason in the pull request.
3. `[enforced]` Every answer of the service matches the contract.
4. `[enforced]` Every path needs an API key, except those listed as open. Only `/health` is.
5. `[convention]` A key is never in a URL, a log or this repo, and only its hash is stored.
6. `[convention]` The contract changes before the code, or in the same pull request.
7. `[convention]` A feature's paths start with `/v1/<feature>/`.
8. `[convention]` Every error is `application/problem+json`, and reveals nothing internal.
9. `[convention]` A field with no value is left out, and the contract doesn't list it as required.
10. `[convention]` Text whose values may grow isn't an `enum` in the contract.
11. `[convention]` An answer that an app keeps has an `ETag` and a `Cache-Control`.

**How they are checked:**

| Rules | Check |
| --- | --- |
| 1 and 2 | `make contract`, which GitHub runs on every pull request. It compares with the version where the branch left `main` |
| 3 | A test in `cmd/api` compares the answers of every path in the contract, errors included, with it. A `500` is only tested in the feature, because nothing real makes one happen |
| 4 | A test in `cmd/api` asks for every path of the contract without a key, and expects a `401` from all but `/health` |
| 5 to 11 | Review |
