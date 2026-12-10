# Spec Delta: router-decision-api

## MODIFIED Requirements

### Requirement: Per-client candidate set

The service SHALL resolve the profile from `client`: a listed client uses its profile; an empty, missing or unlisted
client uses `default_profile` when set, else gets `403` with `{"error":"unknown_client"}`. Candidates SHALL be the
profile's `models` that are available in the registry, have tags that parse as a JSON object and, while an
`agentgateway` provider is enabled, come from its source. The answered `model` SHALL always be one of the profile's
`models`.

#### Scenario: Better model outside the allowlist

- **WHEN** client `c1` may use `m-a` and `m-b`, and enabled model `m-c` has the highest benchmark score for the prompt's
  category
- **THEN** the answer is `m-a` or `m-b` (`cmd/server/router_handlers_test.go`)

#### Scenario: Never outside the allowlist

- **WHEN** a test runs 500 decisions over generated registries (random tags, scores, latencies, enabled flags) and
  prompts, with and without a tie-breaker that returns arbitrary names, and with forced default answers
- **THEN** every answered `model` is in the client's profile `models` (`internal/routing/score_test.go` and
  `cmd/server/router_handlers_test.go`)

#### Scenario: Unlisted client with default profile

- **WHEN** the file sets `default_profile` `std` and the request has `client` `nobody` or no `client`
- **THEN** the answer comes from profile `std` and the decision log row has profile `std` and the given client

#### Scenario: Unlisted client without default profile

- **WHEN** the file has no `default_profile` and the request has an unlisted client
- **THEN** the response is `403` with `{"error":"unknown_client"}` and
  `pipimink_router_rejected_total{reason="unknown_client"}` rises

#### Scenario: Direct-source model skipped

- **WHEN** an `agentgateway` provider named `gateway` is enabled and a profile allows `m-a` (source `gateway`) and `m-d`
  (source `openai`, better scores)
- **THEN** `POST /v1/route` answers `m-a`; without the gateway provider it answers `m-d`
  (`cmd/server/gateway_route_test.go`)
