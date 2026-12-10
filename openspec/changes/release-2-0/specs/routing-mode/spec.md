# Spec Delta: routing-mode

## Purpose

Defines whether a PiPiMink instance runs as the decision service behind an AI gateway (`gateway`) or as the routing
proxy in the token path (`proxy`): how the mode is chosen, what it changes, how it is reported and switched, and what
the gateway-mode documentation and compatibility statement contain.

## ADDED Requirements

### Requirement: Routing mode values

`ROUTING_MODE` SHALL accept `gateway` and `proxy`; any other non-empty value SHALL fail the start with an error naming
the variable. `ROUTING_MODE` SHALL be a managed setting, so the API key vault and `api_key_env` reject the name.

#### Scenario: Invalid value

- **WHEN** configuration loads with `ROUTING_MODE=router`
- **THEN** loading fails with an error that names `ROUTING_MODE` (`internal/config/routing_mode_test.go`)

#### Scenario: Reserved name

- **WHEN** an admin sends `PUT /admin/api-keys/ROUTING_MODE`
- **THEN** the response is `400`

### Requirement: Default mode

Without `ROUTING_MODE` the service SHALL run in `proxy` (source `default-existing`) when the database holds a model,
the providers file lists a provider whose type is not `agentgateway`, or no providers file exists and `OPENAI_API_KEY`
is set; otherwise in `gateway` (source `default-new`). With the variable set the source SHALL be `env`.

#### Scenario: Default table

- **WHEN** the table test of design D2 resolves its cases (set values, existing database, direct provider, environment
  key only, gateway provider only, empty instance)
- **THEN** each yields the listed mode and source (`cmd/server/routing_mode_test.go`)

### Requirement: Start-up notice

At start the service SHALL log exactly one line naming the mode and its source, with the design D3 text, and in gateway
mode one warning per missing part: no `ROUTER_TOKEN`, no enabled `agentgateway` provider.

#### Scenario: Existing installation notice

- **WHEN** an instance with models starts without `ROUTING_MODE`
- **THEN** the log contains `Routing mode: proxy (ROUTING_MODE not set; existing installation detected)` followed by the
  advice to set the variable (`cmd/server/routing_mode_test.go`)

#### Scenario: Gateway warnings

- **WHEN** an instance starts with `ROUTING_MODE=gateway`, no router token and no gateway provider
- **THEN** the log contains both warnings and the server starts

### Requirement: Gateway mode closes the proxy chat endpoints

In `gateway` mode `POST /chat`, `POST /v1/chat/completions`, `POST /api/chat`, `POST /api/generate` and
`POST /api/embeddings` SHALL answer `409` with `{"error":"routing_mode_gateway","message":<fixed text>}` after
authentication and before reading the body or calling a model; all other endpoints, including `POST /v1/route`, SHALL be
unaffected. In `proxy` mode they SHALL behave as before.

#### Scenario: Chat in gateway mode

- **WHEN** a client posts a chat request to each of the five endpoints in gateway mode
- **THEN** each answers `409` with error `routing_mode_gateway`, and no selector or provider call is made
  (`cmd/server/routing_mode_test.go`)

#### Scenario: Other endpoints

- **WHEN** `GET /v1/models`, `GET /api/tags`, `GET /models` and `POST /v1/route` (with the router token) are called in
  gateway mode
- **THEN** each answers as in proxy mode

#### Scenario: Proxy mode unchanged

- **WHEN** the build is complete
- **THEN** the existing proxy test files are unmodified (`git diff --name-only --diff-filter=MD origin/main...HEAD --
  cmd/server/handlers_test.go cmd/server/openai_handlers_test.go cmd/server/ollama_handlers_test.go
  cmd/server/original_handlers_test.go` prints nothing) and pass, the test server running in proxy mode

### Requirement: Mode in the status

`GET /admin/status` SHALL add `routingMode` (`gateway` or `proxy`), `routingModeSource` (`env`, `default-existing`,
`default-new`), `routerConfigured` and `gatewayConfigured` (booleans), and no name or value beyond these.

#### Scenario: Status fields

- **WHEN** an unauthenticated client calls `GET /admin/status` on a new instance
- **THEN** the answer has `routingMode` `gateway`, `routingModeSource` `default-new`, `routerConfigured` false and
  `gatewayConfigured` false (`cmd/server/status_handler_routing_test.go`)

### Requirement: Runtime switch

`PATCH /admin/settings` with key `ROUTING_MODE` SHALL validate the value, write it like other settings (refused with
`409` in read-only configuration) and take effect for the next request without a restart, with source `env`.

#### Scenario: Switch to proxy

- **WHEN** an admin patches `ROUTING_MODE` to `proxy` on a gateway-mode instance and posts to `/v1/chat/completions`
- **THEN** the patch answers `200`, the status reports `proxy` with source `env`, and the chat request is routed as in
  proxy mode; the test passes with `go test -race` (`cmd/server/routing_mode_test.go`)

#### Scenario: Invalid value

- **WHEN** an admin patches `ROUTING_MODE` to `both`
- **THEN** the answer is `400` and the mode is unchanged

### Requirement: Gateway mode documentation

`SETUP.md` SHALL contain the sections "Choose a mode", "Gateway mode (recommended)", "Supported agentgateway versions",
"Upgrading to 2.0" and "Proxy mode", and SHALL name the same agentgateway reference version as the constant the snippet
generator writes.

#### Scenario: Sections and version

- **WHEN** `cmd/server/docs_consistency_test.go` reads `SETUP.md` and `routing.AgentgatewayReferenceVersion`
- **THEN** every section heading exists and the section "Supported agentgateway versions" contains
  `agentgateway v1.8.1`, equal to the constant
