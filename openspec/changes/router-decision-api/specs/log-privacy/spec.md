# Spec Delta: log-privacy

## ADDED Requirements

### Requirement: Callout decision input stays transient

For `POST /v1/route`, no log line, no database row and no error response SHALL contain message text, the `session`
value or a `hints` value of the request, on the decision, default, tie-breaker and rejection paths. Lines MAY carry byte
lengths, counts, the client, the profile, the category, the chosen model, status codes and durations.

#### Scenario: Decision paths

- **WHEN** requests whose last user message, system message and `session` contain the marker `ZQX-MARKER-17` are
  answered as scored, tie-broken and budget-default decisions
- **THEN** the captured log and every row passed to `SaveRoutingDecision` do not contain the marker
  (`cmd/server/router_privacy_test.go`)

#### Scenario: Rejection paths

- **WHEN** a malformed body containing the marker, an oversized body and a request of an unknown client with the
  marker in its messages are rejected
- **THEN** neither the captured log nor the response bodies contain the marker

#### Scenario: Selector answer echoes the prompt

- **WHEN** the tie-breaker is on, the prompt contains the marker, and the `httptest` selection provider answers a
  `modelname` and a `reason` that contain the marker
- **THEN** the captured log does not contain the marker and the deterministic winner is answered
  (`cmd/server/router_tiebreak_test.go`)
