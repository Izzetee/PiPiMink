# Spec Delta: router-decision-api

## Purpose

Defines the decision endpoint an AI gateway calls for a virtual model: who may call it, what it accepts and answers,
how it picks a model from the caller's allowed set, how it stays within its time budget and what it records.

## ADDED Requirements

### Requirement: Router service credential

`POST /v1/route` SHALL accept a request only when its `Authorization` header is `Bearer <token>` and the token equals
`ROUTER_TOKEN`, compared as SHA-256 digests in constant time. Every other request SHALL get `401`: no or a wrong token,
a valid `X-API-Key`, a personal `ppm_` token, a session cookie, and any request while `ROUTER_TOKEN` is unset, whatever
`REQUIRE_AUTH_FOR_CHAT` says. The router token SHALL open no other endpoint.

#### Scenario: Valid router token

- **WHEN** a request with `Authorization: Bearer <ROUTER_TOKEN>` and a valid body is posted to `/v1/route`
- **THEN** the response is `200` (`cmd/server/router_auth_test.go`)

#### Scenario: Other credentials

- **WHEN** `/v1/route` is called without credentials, with a wrong bearer token, with the admin `X-API-Key`, with the
  `ppm_` token of an admin user, or with a valid session cookie, once with `REQUIRE_AUTH_FOR_CHAT` false and once true
- **THEN** each answers `401`, no user lookup is made, and `pipimink_router_rejected_total{reason="unauthorized"}` rises
  by one per request (`cmd/server/router_auth_test.go`)

#### Scenario: Endpoint disabled

- **WHEN** `ROUTER_TOKEN` is unset and a request carries any bearer token
- **THEN** the response is `401`

#### Scenario: Router token elsewhere

- **WHEN** the router token is sent as `Bearer` to `GET /models` with `REQUIRE_AUTH_FOR_CHAT=true` and to
  `GET /admin/settings`
- **THEN** both answer `401`

### Requirement: Router configuration at start

When `ROUTER_TOKEN` is set, the service SHALL refuse to start, with an error that names the variable or file and the
problem but never the token, if the token is shorter than 32 characters, if `ROUTER_DECISION_BUDGET` is not a Go duration
greater than 0 and below `10s`, or if the profiles file (`ROUTER_PROFILES_FILE`, default `router-profiles.json` in the
working directory) is missing or invalid. When `ROUTER_TOKEN` is unset, the profiles file SHALL not be read.

#### Scenario: Short token

- **WHEN** configuration is loaded with a 31-character `ROUTER_TOKEN`
- **THEN** loading fails with an error that contains `ROUTER_TOKEN` and does not contain the token
  (`internal/config/router_config_test.go`)

#### Scenario: Missing profiles file

- **WHEN** `ROUTER_TOKEN` is set and `ROUTER_PROFILES_FILE` names a file that does not exist
- **THEN** loading fails with an error that names `ROUTER_PROFILES_FILE`

#### Scenario: Bad budget

- **WHEN** `ROUTER_DECISION_BUDGET` is `0s`, `-1s`, `10s` or `abc` with `ROUTER_TOKEN` set
- **THEN** loading fails with an error that names `ROUTER_DECISION_BUDGET`

#### Scenario: Router disabled

- **WHEN** `ROUTER_TOKEN` is unset and `ROUTER_PROFILES_FILE` names a missing file
- **THEN** loading succeeds and the server starts with the endpoint answering `401`

#### Scenario: Start-up line

- **WHEN** the server starts with a valid router configuration of 2 profiles and 3 clients
- **THEN** the log contains one line with the profile count, client count, budget and tie-breaker flag, and no client
  or model name (`cmd/server/router_handlers_test.go`, helper `routerStatusLine`)

### Requirement: Profiles file

The profiles file SHALL be a JSON object with `version` 1, `profiles` (1 to 100 names matching
`^[a-z0-9][a-z0-9_-]{0,63}$`, each with `models`, `default_model` and optional `reasoning_effort`), optional `clients`
(at most 10000, client name to profile) and optional `default_profile`, validated as design D3 lists: `models` 1 to 200
unique names matching the model name pattern and no profile name, `default_model` among them. Unknown fields SHALL be
rejected.

#### Scenario: Valid example

- **WHEN** `router-profiles.example.json` from the repository root is loaded
- **THEN** loading succeeds (`internal/config/router_profiles_test.go`)

#### Scenario: Invalid files

- **WHEN** a table test loads files with: `version` 2, no profiles, 101 profiles, an unknown field, a bad profile name,
  empty `models`, a duplicate model, a model name with a space, a model named like a profile, a `default_model` outside
  `models`, `reasoning_effort` `max`, an empty client name, a client name with a newline, a client mapped to a missing
  profile, a `default_profile` naming a missing profile, invalid JSON
- **THEN** each fails with an error that names the offending JSON path, e.g. `profiles.std.default_model`
  (`internal/config/router_profiles_test.go`)

### Requirement: Reserved router names

`ROUTER_TOKEN`, `ROUTER_PROFILES_FILE`, `ROUTER_DECISION_BUDGET` and `ROUTER_LLM_TIEBREAK` SHALL be PiPiMink
configuration names, so the API key vault and every provider or per-model `api_key_env` reject them with `400`.

#### Scenario: Router token in the vault

- **WHEN** an admin sends `PUT /admin/api-keys/ROUTER_TOKEN` with a value
- **THEN** the response is `400` and `.env` is byte-identical (`internal/config/router_config_test.go` for
  `ValidateKeyName`, `cmd/server/router_auth_test.go` for the endpoint)

### Requirement: Decision request

The body SHALL be a JSON object with `messages` (an array) and optional `requested`, `client`, `session` (each a string
or null) and `hints` (an object or null). A message is an object with a string `role` and a `content` that is a string
or an array of parts whose text parts have `type` `text` and a string `text`; other elements and parts SHALL be ignored,
as SHALL unknown top-level fields. `hints` and `session` SHALL not influence the decision.

#### Scenario: Spike-shaped request

- **WHEN** the committed fixture `cmd/server/testdata/router/callout-request.json` (the body the example gateway
  configuration produces: `messages`, `requested` `auto`, `client`, `session` `""`) is posted
- **THEN** the response is `200` (`cmd/server/router_contract_test.go`)

#### Scenario: Content parts

- **WHEN** the last user message has `content` `[{"type":"text","text":"refactor this golang function"},{"type":"image_url","image_url":{"url":"data:,x"}}]`
- **THEN** the decision uses category `coding`

#### Scenario: Malformed body

- **WHEN** the body is not JSON, is a JSON array, lacks `messages`, has `messages` null or a string, or has `client` as
  a number
- **THEN** each answers `400` with body `{"error":"bad_request"}` and `pipimink_router_rejected_total{reason="bad_request"}`
  rises (`cmd/server/router_handlers_test.go`)

#### Scenario: Body too large

- **WHEN** the body is one byte larger than `MAX_REQUEST_SIZE`
- **THEN** the response is `413` with body `{"error":"too_large"}`

### Requirement: Decision response

A decision SHALL be answered `200`, `Content-Type: application/json`, with a JSON object holding `model` (string),
`reason` (at most 200 ASCII characters built only from fixed words, the category, counts and scores), `decision_id` (a
new random UUID per answer) and `reasoning_effort` only when the resolved profile sets one. Non-`200` answers SHALL have
the body `{"error":"<reason>"}` with the rejection reason, except `401`.

#### Scenario: Response shape

- **WHEN** the spike-shaped fixture is posted for a client whose profile has no `reasoning_effort`
- **THEN** the JSON has exactly the keys `model`, `reason`, `decision_id`; `decision_id` matches
  `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$` (`cmd/server/router_contract_test.go`)

#### Scenario: Reasoning effort

- **WHEN** the client's profile sets `reasoning_effort` `high`
- **THEN** the JSON also has `reasoning_effort` `high`

#### Scenario: Reason carries no prompt text

- **WHEN** the last user message contains the marker `ZQX-MARKER-17`
- **THEN** neither `reason` nor any other response field contains the marker

### Requirement: Per-client candidate set

The service SHALL resolve the profile from `client`: a client listed in `clients` uses its profile; an empty, missing
or unlisted client uses `default_profile` when the file sets one and otherwise gets `403` with
`{"error":"unknown_client"}`. Candidates SHALL be the profile's `models` that are enabled in the model registry and have
capability tags that parse as a JSON object. The answered `model` SHALL always be one of the profile's `models`.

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

### Requirement: Deterministic scoring

Without the tie-breaker the answer SHALL be a pure function of the decision input and the candidates' tags, benchmark
scores and average latencies. The decision input SHALL be the text of all `system` messages and of the last `user`
message, joined by newlines and cut to its first 16384 bytes on a UTF-8 boundary. Classification and scoring SHALL follow
the normative tables and formula of this change's design (D5, D6); the highest score wins, ties by model name.

#### Scenario: Classification table

- **WHEN** the table test of design D5 classifies its example inputs
- **THEN** each yields the listed category, including `general` for an input without keyword hits
  (`internal/routing/classify_test.go`)

#### Scenario: Benchmark evidence decides

- **WHEN** the input is a coding request and candidates `m-a` (coding score 0.9) and `m-b` (coding score 0.6) have
  equal tags and latency
- **THEN** the answer is `m-a` with a reason starting `category=coding` (`internal/routing/score_test.go`)

#### Scenario: Weakness tag

- **WHEN** for a coding request both candidates have no benchmark scores and equal latency, and `m-a` lists
  `code-generation` as a weakness while `m-b` lists no coding tag
- **THEN** the answer is `m-b`

#### Scenario: Only the last user message counts

- **WHEN** an earlier user message asks for a poem and the last user message asks to debug a stack trace
- **THEN** the category is `coding`

#### Scenario: Stable result

- **WHEN** the same request is decided 100 times with the tie-breaker off
- **THEN** all answers have the same `model` and `reason`, and the tie-breaker is never called

### Requirement: Optional LLM tie-breaker

When `ROUTER_LLM_TIEBREAK` is true and the two best scores differ by less than 0.02, the service SHALL ask the existing
selection model, through the existing decision cache, to choose among the at most three candidates within 0.02 of the
best, with a deadline of 80% of the budget. An answer outside those candidates, an error or a timeout SHALL keep the
deterministic winner. When false (default), no LLM call SHALL be made.

#### Scenario: Close scores

- **WHEN** the tie-breaker is on, `m-a` and `m-b` score within 0.02, and the selection model answers `m-b`
- **THEN** the answer is `m-b`, the reason contains `tiebreak=llm`, and the selector received only `m-a` and `m-b`
  (`cmd/server/router_handlers_test.go`)

#### Scenario: Tie-breaker answers outside or too late

- **WHEN** the selector answers a model outside the close candidates, returns an error, or blocks past 80% of the budget
- **THEN** the answer is the deterministic winner, `200`, within the budget

#### Scenario: Cache reuse

- **WHEN** the same close-score request is decided twice with the decision cache enabled, using the real selection
  client against an `httptest` selection provider
- **THEN** the stub provider receives one selection request and `pipimink_router_cache_hits_total` rises by one
  (`cmd/server/router_tiebreak_test.go`)

### Requirement: Budget and default answers

After the body is read, the service SHALL answer within `ROUTER_DECISION_BUDGET` (default `700ms`). When the decision is
not ready in time, no candidate exists or the decision fails internally (including a panic), it SHALL answer `200` with
the profile's `default_model`, a reason `default=<cause>` with cause `budget`, `no_candidates` or `error`, and SHALL
increment `pipimink_router_defaults_total{reason=<cause>}`.

#### Scenario: No candidate

- **WHEN** none of the profile's models is enabled
- **THEN** the answer is the profile's `default_model` with reason `default=no_candidates`
  (`cmd/server/router_handlers_test.go`)

#### Scenario: Budget exhausted

- **WHEN** the decision step is blocked by a test hook and the budget is `100ms`
- **THEN** the response is `200` with the `default_model` and reason `default=budget` after at least `100ms` and at most
  `300ms`

#### Scenario: Internal failure

- **WHEN** the decision step panics
- **THEN** the response is `200` with the `default_model` and reason `default=error`, and the server keeps serving

### Requirement: Decision latency

On the deterministic path (tie-breaker off) with 20 candidates, the 95th percentile of the time from receiving a request
to the end of its answer, over 500 sequential decisions through the server's HTTP handler chain, SHALL stay below
`300ms` for request bodies of 2 KiB and of 1 MiB.

#### Scenario: p95 below the target

- **WHEN** `cmd/server/router_latency_test.go` runs its fixed workload of design D8 (seeded registry of 20 candidates,
  500 decisions per body size)
- **THEN** the p95 of each body size is below `300ms`, and the test logs p50, p95 and max per size

### Requirement: Callout decision log

Every `200` answer SHALL add one routing decision row, written without delaying the answer, with source
`gateway-callout`, the client and requested name (each cut to 128 characters), profile, decision id, model, reason,
fallback reason (empty or the default cause), tie-breaker cache hit, decision time, status `success` or `fallback`, user
`router:gateway`, empty prompt fields and latency 0. Proxy decisions SHALL be stored with source `proxy`.

#### Scenario: Row content

- **WHEN** a scored decision for client `c1` and requested `auto` is answered
- **THEN** `SaveRoutingDecision` receives one row with these values and empty `PromptSnippet` and `FullPrompt`
  (`cmd/server/router_handlers_test.go`)

#### Scenario: Migration

- **WHEN** migrations run on a database of the previous release that holds routing decisions
- **THEN** the six new columns exist with their defaults, old rows read `source` `proxy`, and a second run applies
  nothing (`internal/database/migrate_live_test.go`, `internal/database/migrate_sqlmock_test.go`)

#### Scenario: Decision list

- **WHEN** an admin calls `GET /admin/analytics/routing-decisions` after one proxy and one callout decision
- **THEN** both rows are listed with `source`, `client`, `profile`, `requestedModel`, `decisionId` and `fallbackReason`
  (`internal/database/analytics_live_test.go`)

### Requirement: Proxy analytics unchanged

The analytics aggregates (KPI summary including its top model, model usage, latency per model, latency series and
latency percentiles, each with its user-scoped variant) SHALL count only rows with source `proxy`.

#### Scenario: Mixed rows

- **WHEN** the database holds proxy rows and callout rows in the same time range
- **THEN** every aggregate equals its value with the callout rows deleted (`internal/database/analytics_live_test.go`,
  needs PostgreSQL)

### Requirement: Router metrics

`GET /metrics` SHALL expose `pipimink_router_decisions_total{outcome}` (`scored`, `tiebreak`, `default`),
`pipimink_router_defaults_total{reason}` (`budget`, `no_candidates`, `error`),
`pipimink_router_rejected_total{reason}` (`unauthorized`, `bad_request`, `too_large`, `unknown_client`),
`pipimink_router_cache_hits_total` and the histogram `pipimink_router_decision_duration_seconds`. No label SHALL carry a
client, model or prompt value.

#### Scenario: Counters after decisions

- **WHEN** one scored, one tie-broken and one budget-default decision are answered
- **THEN** `/metrics` shows `outcome="scored"` 1, `outcome="tiebreak"` 1, `outcome="default"` 1,
  `reason="budget"` 1 and a histogram count of 3 (`cmd/server/router_metrics_test.go`)

### Requirement: Gateway example contract

The repository SHALL ship `docs/examples/agentgateway-callout.yaml`, also shown verbatim in `SETUP.md`, whose callout
body sends exactly the request fields `messages`, `requested`, `client` and `session`, which reads `model` from
`callout.body.model`, sets `failureMode.fallback`, a `requestTimeout` above the default budget, `backendAuth`, and keys
its cache on `apiKey.client` and the quoted session header expression.

#### Scenario: Example matches the contract

- **WHEN** the contract test reads the example file and `SETUP.md`
- **THEN** the body field names equal the request field names, the required keys are present, the timeout is above
  `700ms`, and `SETUP.md` contains the file content verbatim (`cmd/server/router_contract_test.go`)

### Requirement: Proxy mode unchanged

`/chat`, `/v1/chat/completions`, `/v1/models` and the Ollama-compatible endpoints SHALL behave as before; the router
SHALL add no step to them.

#### Scenario: Existing tests untouched

- **WHEN** the build is complete
- **THEN** `git diff --name-only --diff-filter=MD origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/*_test.go'`
  prints nothing and `go test -short ./...` passes
