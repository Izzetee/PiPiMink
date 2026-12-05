# Spec Delta: routing-core

## Purpose

Defines the contract of the PiPiMink routing core and the rules for introducing an alternative implementation: equal
decisions on recorded exchanges, shadow comparison without user impact, a safe fallback and a one-setting rollback.

## ADDED Requirements

### Requirement: Stable routing decision contract

For a prompt and a snapshot of enabled models with their capability tags and benchmark scores, any routing core SHALL
return the selected model, the reason, the matching tags, the tag relevance, the evaluator model, the evaluation time,
and the cache-hit and fallback flags, with the same field names and meaning as today.

#### Scenario: Alternative adapter at start

- **WHEN** the server starts with a stub implementation of the routing seam (not the built-in Go client) and a provider
  whose base URL is `http://localhost:…`
- **THEN** start-up completes without a panic and the MLX detection is asked through the seam

#### Scenario: Golden exchange

- **WHEN** a core replays a recorded synthetic exchange (prompt, model snapshot, meta-model response) from the golden
  fixture set
- **THEN** it returns the recorded model, matching tags and tag relevance, and builds a meta-model request equal to the
  recorded one after normalisation

### Requirement: Equal cache behaviour

An alternative core SHALL derive the same cache key as the Go core for the same normalised prompt and model snapshot,
and SHALL miss after the enabled model set changes.

#### Scenario: Snapshot change

- **WHEN** the same prompt is routed before and after one model is disabled
- **THEN** the second request is a cache miss in both cores

### Requirement: Shadow mode without user impact

In shadow mode the user SHALL receive the primary core's decision and response, while the secondary core's decision is
compared and counted as match, mismatch, error or timeout, with no prompt text in logs or metrics.

#### Scenario: Secondary disagrees

- **WHEN** shadow mode is on and the secondary core selects a different model
- **THEN** the response uses the primary core's model, the mismatch counter increases by one, and the log line holds a
  keyed prompt fingerprint but neither the prompt nor its plain SHA-256 hash

#### Scenario: Secondary fails

- **WHEN** the secondary core errors or exceeds its time budget
- **THEN** the response is unchanged and the error or timeout counter increases by one

### Requirement: Fallback to the Go core

When the alternative core is primary with fallback enabled and it errors or exceeds its time budget, the service SHALL
answer with the Go core's decision for that request.

#### Scenario: Core unavailable

- **WHEN** the alternative core is unreachable or crashed
- **THEN** routed requests still succeed through the Go core and a fallback counter increases

### Requirement: Rollback by configuration

Switching the core selection back to the Go core SHALL need no database change, data migration or API change.

#### Scenario: Roll back

- **WHEN** an operator changes the core selection from the alternative core to `go` and restarts
- **THEN** routing works with the existing tables and data, and the golden tests pass for the Go core

### Requirement: Decisions re-validated by Go

The service SHALL use a core's decision only when the selected model is in the enabled model snapshot that Go sent for
that request; otherwise it SHALL use the same fallback model as the Go core does today and count the event.

#### Scenario: Decision outside the snapshot

- **WHEN** a stub core returns a model that is disabled or not in the registry
- **THEN** the request is answered by the fallback model, the response is not an error, and a counter for invalid core
  decisions increases by one

### Requirement: Core trust boundary

An alternative core SHALL expose no user-facing endpoint, SHALL accept calls only from the Go service over a private
channel with per-call authentication, SHALL never write a provider key into a log line, error text or metric, and SHALL
use a key changed through the API key vault from the next call on.

#### Scenario: Unauthenticated call rejected

- **WHEN** a contract test calls the core's seam without the per-start credential
- **THEN** the core rejects the call and makes no provider request

#### Scenario: No key in core output

- **WHEN** a contract test runs a provider call that fails, with the fake key `test-key-do-not-log` configured
- **THEN** the core's captured logs, the returned error text and the metrics output contain `0` occurrences of that key

#### Scenario: Key rotation reaches the core

- **WHEN** an admin changes a provider key through `PUT /admin/api-keys/{name}` while the core runs
- **THEN** the next provider request of the core, recorded by an `httptest` stub, carries the new key
