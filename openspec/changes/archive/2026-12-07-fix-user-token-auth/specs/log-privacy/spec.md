# Spec Delta: log-privacy

## Purpose

Defines what the server log may contain, so that user content does not reach log storage.

## ADDED Requirements

### Requirement: No user content in the log

No server log line SHALL contain a user prompt, a model's output, a routing reason, extracted tag output or a benchmark
judge's explanation. Lines MAY carry model names, counts, byte lengths, status codes and scores.

#### Scenario: Routing

- **WHEN** a prompt is routed and the routing model returns a reason
- **THEN** the captured log contains neither the prompt nor the reason (`internal/llm/log_privacy_test.go`)

#### Scenario: Tagging

- **WHEN** a model returns tag JSON during tagging
- **THEN** the captured log does not contain the tag text (`internal/llm/log_privacy_test.go`)

#### Scenario: Judge success

- **WHEN** the judge returns scores and a reason
- **THEN** the captured log shows the scores and not the reason (`internal/benchmark/scorer_log_test.go`)
