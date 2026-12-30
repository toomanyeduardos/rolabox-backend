# Architecture Decision Records

Why this service is built the way it is. Each ADR covers one area: its context, the decision, the
alternatives considered, and the rules that follow. They are living documents, edited in place when a
decision changes.

**Before writing one, read "When to write what" in
[ADR-000](000-record-architecture-decisions.md#decision).** Most changes need no ADR edit.

| ADR | Area | Status |
| --- | --- | --- |
| [000](000-record-architecture-decisions.md) | Record architecture decisions | Accepted |
| [001](001-go-and-packages.md) | Go, its standard library, and one package per feature | Accepted |
| [002](002-api-contract.md) | The API contract: versions, API keys, errors and testing | Accepted |

The ADRs still to come, and the stage each is written before, are listed in the design docs for
[the service](../design/001-backend-service.md#where-decisions-go) and
[Live Radio](../design/002-live-radio.md#where-decisions-go).

To add one, copy [`template.md`](template.md), take the next number, and add it to this table.
