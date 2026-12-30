# Design 001: The backend service

- **Status:** Approved
- **Date:** 2026-12-23
- **Author:** Eduardo Flores, written with an AI assistant
- **Revised 2026-12-29:** Go and its standard library, instead of Kotlin and Ktor. The reasons are in
  [ADR-001](../adr/001-go-and-packages.md).

This is a plan, not permanent documentation. As each stage is built, its lasting decisions move to
an ADR, a feature doc or the API contract (see [Where decisions go](#where-decisions-go)).

## Summary

Rolabox is an Android music and podcast player with a click wheel. This is the design of its first
backend: one service, with a public API for approved apps and an admin site for its owner.

The service has two layers:

- **The platform:** what every feature needs, such as API keys, admin login, the database connection
  and deployment. This document describes it.
- **Features:** what the service is for. Each has its own design doc. The first is
  [Live Radio](002-live-radio.md), and podcasts are expected to follow.

**The platform is built through Live Radio, not before it.** Each shared part is built when radio
needs it, so nothing is built that nobody uses.

## Goals

- Run a small service the way a larger one is run: tested, repeatable and observable.
- Add a feature without changing the ones already there.
- Cost nothing, or close to it, at launch.
- Never be the reason that an app stops working.

## Not in the first version

- User accounts, or anything stored about a person
- Offering the API to other people's apps
- More than one deployed service
- Kubernetes, message queues, GraphQL, or a CDN

## Architecture

```mermaid
flowchart LR
    client[Approved apps] -->|API key| api[Public API]
    owner[Owner] -->|signs in| admin[Admin site]
    schedule[Schedules] --> jobs[Jobs]
    admin -->|starts| jobs
    api --> db[(Postgres)]
    admin --> db
    jobs --> db
```

It is **one codebase deployed in three roles**: the public API, the admin site and the jobs. The
admin site is deployed separately so that its login covers all of it, and the public API contains no
admin routes.

It isn't split into independent microservices. With one developer, that would add network failures
and deployments with no benefit. The boundaries are inside the code instead.

| Part | Choice | Why |
| --- | --- | --- |
| Language and framework | Go, with its standard library | Starts quickly, uses little memory, and is widely used for services like this |
| Hosting | Google Cloud Run | Runs a standard container and scales to zero |
| Database | Postgres on Neon | Standard Postgres with a free plan |
| Admin login | Identity-Aware Proxy | Google handles the login, before a request reaches our code |
| Infrastructure | Terraform | Cloud setup is reviewed and repeatable |
| Delivery | GitHub Actions | Tests, builds and deploys from the repo |

### Packages

```mermaid
flowchart LR
    cmd["cmd: one program per role"] --> radio[radio]
    cmd -.->|later| podcasts[podcasts]
    cmd --> platform[platform]
    radio --> platform
    podcasts -.-> platform
```

- **`cmd`** has a small program for each role, which connects the parts and starts.
- **`radio`**, and later `podcasts`, each hold one feature.
- **`platform`** holds configuration, the database connection, logging, errors, API keys, request
  limits, admin login and the audit log.

The rules, checked by tests:

- A feature never uses another feature's code or tables.
- `platform` never depends on a feature, and knows nothing about stations or episodes.

[ADR-001](../adr/001-go-and-packages.md) has the full layout and rules.

Each feature has its own part of everything: its paths (`/v1/radio/...`), its Postgres schema, its
jobs, and its section of the admin site.

**What belongs in `platform`.** Something goes there when it is about running the service, such as
API keys. Something that is about content stays in its feature until a second feature needs the same
thing. In particular, there is no general "content refresh" system built from radio alone.

**Splitting later.** A feature becomes a service of its own when there is a measured reason, such as
long or heavy jobs, a different need for scale, or failures that affect the others. Its paths stay
the same, and a router in front sends them to the new service, so the app doesn't notice. That is
easier with [our own domain](#open-questions).

### Alternatives considered

- **A static file on GitHub Pages.** The simplest option, and enough for radio alone. It has no
  admin site and doesn't build the pipeline that later features need.
- **Cloudflare Workers.** Its free plan can never produce a bill, but it means TypeScript, and its
  free CPU limit is too small to process radio's whole directory in one request.
- **Firestore.** Already used by the app, but the app makes no Firebase requests for signed-out
  users, and these features must work for them.
- **Other languages and frameworks,** including Kotlin with Ktor, the first plan. They are compared in
  [ADR-001](../adr/001-go-and-packages.md#alternatives-considered).

## Public API

The contract is an OpenAPI file in this repo, written before the code. Each feature's design doc
sketches its own endpoints. The rules here apply to all of them.

### API keys

The API is on the public internet, but only for apps the owner has approved. Each approved app is a
**client** with its own key, sent in the `X-Api-Key` header of every request, never in the URL.

- A request with a missing, unknown or switched-off key gets a `401`. Only `/health` needs no key.
- Each client has its own request limit. Over it, the answer is a `429` with `Retry-After`, and the
  app keeps using what it saved.
- A client can have two working keys at once, so a new app version can move to a new key while older
  versions still use the old one.
- Staging and production have different keys. We store only a hash of each key.
- Keys are required from the first version. Requiring them later would break released apps.
- Until stage 7, clients come from the deployment settings. After it, they are managed in the admin
  site.

**A key identifies an app. It isn't a secret that protects data.** A key inside a mobile app or a
website can be extracted. That is acceptable while the API serves only public data and holds nothing
about users. The risk is extra traffic, which request limits, the instance limit and the spend cap
contain. If a copied key is abused, the next step is Play Integrity, which checks that a request
comes from a genuine copy of the app.

A key never identifies a person, and it never opens the admin site. A feature that stores anything
personal needs user sign-in, and a revision of this design.

### Rules for every endpoint

- **A released app keeps working.** Within `/v1`, fields can be added, but not removed, renamed or
  given a new meaning. Anything else needs `/v2`.
- **Nothing is sent twice without need.** Responses have an `ETag`. The app sends it back, and gets
  an empty `304 Not Modified` when nothing has changed.
- **The backend decides how often apps ask,** with `Cache-Control`, so it can change without an app
  release.
- **The app always keeps its last good copy,** and uses it when the backend is slow, down or paused.
- **Errors have one format** across all features.

### `GET /health`

Says that the service is up. It needs no key and doesn't use the database.

## Admin site

A plain site for one person. The platform provides its login, its audit log and the management of
clients. Each feature adds its own section.

- Approve an app, give it a new key, change its limit or switch it off. A key is shown only once.
- See each app's usage.
- See the audit log, which records every admin action in any feature.

## Platform data

| Table | Holds |
| --- | --- |
| `api_client` | Each approved app: its name, the hashes of its keys, its request limit, and whether it is on |
| `audit_log` | Every admin action: what changed, when, and the values before and after |

These are in the platform's own Postgres schema. Every schema changes only through versioned
migrations, which run in staging before production.

## Security and privacy

- Only the owner's Google account can open the admin site. The code also checks the identity that
  the proxy sends, so a setup mistake alone doesn't expose it.
- The repo is written to be public. Secrets are in Google Secret Manager, never in the repo, and the
  owner's email is a deployment setting.
- GitHub Actions deploys with short-lived credentials, not a stored key. Pull requests from forks
  never receive credentials.
- The API receives no account ID. It sees the app's key, what was requested and, like any web
  service, the phone's IP address, which hosting logs may keep for a limited time.
- The app's API key isn't committed to any repo. It is added when the app is built.
- The app's privacy policy must describe this service before the first feature that uses it is
  released.

## Cost

Expected: **$0 a month at launch.** Each feature's design doc estimates its own traffic.

- **Google Cloud needs a billing account.** Cloud Run gets a monthly
  [spend cap](https://docs.cloud.google.com/billing/docs/how-to/budgets-spend-caps) of $5 in
  production and $1 in staging, plus a $1 email alert for everything else.
- **The cap isn't a guarantee.** It isn't instant, and it covers only Cloud Run. It pauses the
  service, and apps then use what they saved.
- **A $0 cap isn't practical.** The cap counts usage at list price, before the free allowance.
- **Instances are limited** to a small maximum. The service scales to zero, so the first request
  after a quiet period is slower.
- **Neon's free plan doesn't bill overages.**

## Testing

Tests are part of every stage. A stage isn't done until they run in CI. Each feature's design doc
adds its own.

| Test | What it proves | From stage |
| --- | --- | --- |
| API | Each endpoint returns the right data and errors | 2 |
| Package rules | Features don't use each other, and the platform doesn't use features | 2 |
| Contract | A change can't break a released app | 3 |
| API key | Requests with a missing, unknown or switched-off key are refused, and limits apply | 3 |
| Smoke | A new deployment responds | 4 |
| Database | Queries and migrations work on real Postgres | 5 |
| Access | Nobody but the owner reaches the admin site | 7 |

- **CI never calls an outside data source.** Tests use small saved samples.
- **The app is tested in its own repo,** with fixed data, plus a small separate check against
  staging.
- **Load testing** is one short run before production, to confirm that the instance limits hold.

## Stages

The service and Live Radio are built together. Each stage ends with something that can be seen
working.

| Stage | Done when | New accounts or tools |
| --- | --- | --- |
| 1. Repo | Both design docs are approved and committed | None |
| 2. Run locally | `localhost:8080/health` answers in a browser | Go, golangci-lint |
| 3. First endpoint | Utah's stations are served from a saved sample to a request with a key, the cleanup rules are tuned, and CI runs the tests | None |
| 4. Staging | The same endpoint answers on a public URL, deployed by GitHub Actions | Google Cloud, Terraform, Docker |
| 5. Database | Stations are read from Postgres | Neon |
| 6. Refresh job | Every state has real stations, and a bad download is held | None |
| 7. Admin site | The owner can hide a station, refresh the list and approve an app, and nobody else can open the site | None |
| 8. Production | The app has a stable URL, with alerts and a tested rollback | A domain, if we choose one |

App work can start after stage 3, once the contract is settled.

## Where decisions go

An ADR is written just before the stage that builds on it. Each feature's design doc lists its own.

| Decision | Permanent home | Before stage |
| --- | --- | --- |
| How ADRs work, Go and package rules | ADR in this repo | 2 |
| API contract, API keys, versioning and testing | ADR in this repo, and the OpenAPI file | 3 |
| Hosting, environments, secrets and cost limits | ADR in this repo | 4 |
| Database schemas and migrations | ADR in this repo | 5 |
| Admin access and the audit log | ADR in this repo | 7 |

## Risks

| Risk | What we do about it |
| --- | --- |
| The platform grows ahead of what features need | Build shared parts only when a feature needs them |
| An app's key is copied and abused | Limit requests, give the app a new key, and add Play Integrity if it continues |
| Unexpected cost | Spend caps, instance limits and alerts |
| Running a service takes ongoing time | Few parts, automatic dependency updates, and apps that work without it |

## Open questions

1. Do we want our own domain? It gives the app an address that we control, so the backend could move
   to another host without breaking released apps. It isn't needed until stage 8. A domain usually
   costs $10 to $15 a year.
