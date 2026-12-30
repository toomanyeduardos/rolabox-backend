# ADR-000: Record architecture decisions

- **Status:** Accepted
- **Date:** 2026-12-29
- **Author:** Eduardo Flores
- **Reviewers:** AI-assisted review
- **Revised 2026-12-29:** Rules 5 to 7 are now `[enforced]`. BE_INFRA/02 added their checks.

## Context

This service is built by one developer working with an AI assistant. Part of its purpose is to show
how decisions are made, not only what the code looks like. Without a written record, the reason for
a decision lives in a pull request or in someone's head, and the next person, or the next AI
session, follows the rule without knowing why or breaks it without knowing it existed.

The Rolabox Android app has the same need, and has tried two ways of meeting it. At first its ADRs
couldn't be edited, so each changed decision needed a new one that replaced part of an old one. That
led to 51 ADRs, and finding the rule in force meant following a chain of them. It now has one ADR
per area, edited in place. This repo starts from what was learned there.

The [design docs](../design/) are plans. They describe what we intend to build, and aren't kept up
to date once it is built.

## Decision

We will record architectural decisions as Architecture Decision Records (ADRs) in `docs/adr/`. Each
has its context, the decision, the alternatives considered, the consequences, and a list of rules
that can be checked.

**One ADR per area.** An ADR covers one area, such as the code's layout or the database, and holds every rule
in force for it. The set is small on purpose, and rule 6 caps it.

**ADRs are living documents.** When a decision changes, its ADR is edited in place, in the pull
request that makes the change, with a dated **Revised** line that says what changed and why. The file
always describes the current decision. Git keeps the earlier versions.

**Rule numbers are stable.** Code and checks refer to a rule as `ADR-NNN rule N`, so a rule keeps its
number for good. New rules go at the end. A rule that is no longer in force stays in the list as
`N. (Removed YYYY-MM-DD: why)`.

**Every rule says how it is checked,** with one of three tags:

| Tag | Meaning |
| --- | --- |
| `[enforced]` | The build fails when the rule is broken |
| `[planned: <when>]` | The build will check it, from the ticket or stage named. Until then, it is checked in review |
| `[convention]` | Checked in review only |

**When to write what.** Most changes need no ADR edit. Decide in this order:

1. **The code explains it, or it stays inside one package.** Write nothing more.
2. **It is how a feature behaves,** such as how many days pass before a missing station is removed.
   It goes in the feature's doc in `docs/features/`, which is created with the first feature.
3. **It is what an app sends or receives.** It goes in the API contract, an OpenAPI file.
4. **It changes an architectural rule in an area that has an ADR.** Revise that ADR.
5. **It is a new area that no ADR covers.** Only then write a new ADR, from
   [`template.md`](template.md).

**ADRs and design docs.** An ADR is written just before the stage that builds on it. From then on,
where the two differ, the ADR is right.

**Format.** Files are named `NNN-kebab-case-title.md`, and listed in the [index](README.md). An ADR is
proposed in a pull request, and merging it accepts it, so there is no "Proposed" status. An ADR that
is no longer relevant, with nothing replacing it, becomes `Deprecated`.

**Numbers belong to this repo.** The Android app has its own ADRs with the same numbers. Text that
means one of those says so, as in "the app's ADR-001".

## Alternatives considered

- **No written record beyond pull requests and commit messages.** Free, but the reasons are
  scattered, and nothing marks one as out of date.
- **Only the design docs.** They already hold most of the reasoning. But they mix plans, open
  questions and lasting decisions, and keeping them current would turn them into something else.
- **ADRs that can't be edited, replaced by new ones.** The classic form, which keeps the exact text
  of each decision. The app used it, and the current rule became hard to find.
- **One architecture document.** Easy to read at first, but it grows past what anyone reads.

## Consequences

- The reasons behind the structure can be read before the code, one file per area.
- Seeing what a rule used to say needs Git history.
- Large decisions take a little longer. That is intended.
- An ADR can go out of date if the code drifts from it. The more rules are `[enforced]`, the less
  that can happen.

## Rules

1. `[convention]` A change that contradicts an accepted ADR revises that ADR in the same pull
   request.
2. `[convention]` An ADR is revised in place, with a dated **Revised** line saying what changed and
   why. Rule numbers never change: new rules are added at the end, and a removed rule stays as
   `N. (Removed YYYY-MM-DD: why)`.
3. `[convention]` A new ADR is written only for a new area that no ADR covers.
4. `[convention]` Every rule has one of the three tags, and a `[planned]` rule names the ticket or
   stage that will enforce it.
5. `[enforced]` Every ADR is listed in the [index](README.md) with its current status.
6. `[enforced]` There are at most 12 ADRs. Raising the cap is a revision of this ADR.
7. `[enforced]` Every `ADR-NNN rule N` cited in this repo names an ADR that exists, and a
   rule in it that isn't removed.
8. `[convention]` Code cites an ADR rule only in a check's message, in a test of that check, or where
   it makes an exception to the rule. Other comments explain in their own words.

**How they are checked.** Rules 5 to 7 are tests in `internal/checks`, which `make check` runs. They do
the same as `checkAdrs` in the app's repo. Rules 1 to 4 and 8 need judgment, so they are for
review.
