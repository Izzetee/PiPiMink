# Spec Delta: log-privacy

## ADDED Requirements

### Requirement: Callout decision input stays transient

For `POST /v1/route`, no log line of the router or of Management, no decision record, no database row, no metric, no
snapshot file and no error response SHALL contain message text, the `session` value or a `hints` value, on the decision,
default, panic and rejection paths. Lines MAY carry byte lengths, counts, the client (except when it is rejected as
unknown), the profile, the category, the chosen model, status codes and durations.

#### Scenario: Decision paths

- **WHEN** requests whose last user message, system message, `session` and `hints` contain the marker `ZQX-MARKER-17`
  are answered as scored, budget-default and panic-default decisions
- **THEN** the captured log, the decision batch, the metrics output and the snapshot file do not contain the marker
  (`router/service/tests/privacy.rs`)

#### Scenario: Rejection paths

- **WHEN** a malformed body with the marker, an oversized body, a request whose unknown `client` is the marker and one
  whose `requested` is the marker plus a newline are rejected
- **THEN** neither the captured log nor the response bodies contain the marker (`router/service/tests/privacy.rs`)

#### Scenario: Records in Management

- **WHEN** `POST /router/decisions` gets a record with an additional field `prompt` that contains the marker and a
  malformed batch with the marker
- **THEN** neither the captured log, the rows passed to the database nor the answers contain the marker
  (`cmd/server/router_sync_test.go`)
