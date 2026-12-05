# Spec Delta: routing-core

## Purpose

Defines the contract of the PiPiMink routing core and the rules for introducing an alternative implementation: equal
decisions on recorded exchanges, shadow comparison without user impact, a safe fallback and a one-setting rollback.

## ADDED Requirements

### Requirement: Stable routing decision contract

For a prompt and a snapshot of enabled models with their capability tags and benchmark scores, any routing core SHALL
return the selected model, the reason, the matching tags, the tag relevance, the evaluator model, the evaluation time,
and the cache-hit and fallback flags, with the same field names and meaning as today.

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
  prompt hash but not the prompt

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
