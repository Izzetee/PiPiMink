# Spec Delta: routing-core

## Purpose

Defines that Management reaches its LLM functions only through their interface.

## ADDED Requirements

### Requirement: LLM functions are used through their interface

The server SHALL start with any implementation of its LLM interface and SHALL ask for the MLX detection through it.

#### Scenario: Other implementation at start

- **WHEN** the server starts with a stub implementation and a provider whose base URL is `http://localhost:1234`
- **THEN** start-up completes without a panic and the stub's MLX detection was called (`cmd/server/mlx_status_test.go`)
