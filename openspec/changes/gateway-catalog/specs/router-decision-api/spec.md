# Spec Delta: router-decision-api

## ADDED Requirements

### Requirement: Snapshot lists only served models

The snapshot SHALL list a model only when it is enabled and not removed upstream and, while an `agentgateway` provider
is enabled, only when it comes from that provider's source, so the router never scores a model the gateway does not
serve.

#### Scenario: Snapshot omits a removed model

- **WHEN** a profile allows `m-a` and `m-r`, both enabled with tags, and `m-r` has `removed_upstream_at` set
- **THEN** the snapshot lists `m-a` and not `m-r`; after the next refresh that returns `m-r` it lists both
  (`internal/routersync/gateway_source_test.go`)

#### Scenario: Direct-source model omitted

- **WHEN** an `agentgateway` provider named `gateway` is enabled and a profile allows `m-a` (source `gateway`) and `m-d`
  (source `openai`, better scores)
- **THEN** the snapshot lists `m-a` and not `m-d`; without the gateway provider it lists both
  (`internal/routersync/gateway_source_test.go`)
