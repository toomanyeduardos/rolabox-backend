# ADR-NNN: Title as a noun phrase, or in the imperative

<!-- A new ADR is only for a new area that no ADR covers. A change to an existing area is a revision
of its ADR. See "When to write what" in ADR-000. -->

- **Status:** Accepted
- **Date:** YYYY-MM-DD
- **Author:** Name
- **Reviewers:** Names, or "AI-assisted review"
- **Revised YYYY-MM-DD:** What changed and why. One line per revision, newest last. Leave this out of
  a new ADR.

## Context

The problem, the constraints, and why a decision is needed now. Facts, not the decision.

## Decision

What we will do, specific enough that a reviewer can tell whether a change follows it.

## Alternatives considered

Each option we didn't choose, and why. Be fair to them.

## Consequences

What becomes easier, what becomes harder, and the costs we accept.

## Rules

Short statements that can be checked. Numbers never change: add new rules at the end, and keep a
removed one as `N. (Removed YYYY-MM-DD: why)`. Start each with a tag:

- `[enforced]`: the build fails when it is broken
- `[planned: <ticket or stage>]`: the build will check it from then on
- `[convention]`: checked in review only

**How they are checked.** For each `[enforced]` or `[planned]` rule, what the check is.
