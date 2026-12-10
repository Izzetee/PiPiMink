# Spec Delta: router-decision-api

## MODIFIED Requirements

### Requirement: Router configuration at start

The service SHALL refuse to start, with an error that names the variable or file and the problem but never the token,
if `ROUTER_TOKEN` is set and shorter than 32 characters, if `ROUTER_DECISION_BUDGET` is set and is not a Go duration
greater than 0 and below `10s` (with or without `ROUTER_TOKEN`, as proxy mode uses the budget), if
`ROUTER_PROFILES_FILE` is set and names a missing file, or if the profiles file exists and is invalid. A missing file at
the default path SHALL be no error.

#### Scenario: Short token

- **WHEN** configuration is loaded with a 31-character `ROUTER_TOKEN`
- **THEN** loading fails with an error that contains `ROUTER_TOKEN` and does not contain the token
  (`internal/config/router_config_test.go`)

#### Scenario: Missing explicit profiles file

- **WHEN** `ROUTER_PROFILES_FILE` names a file that does not exist, with and without `ROUTER_TOKEN`
- **THEN** loading fails with an error that names `ROUTER_PROFILES_FILE`

#### Scenario: Bad budget

- **WHEN** `ROUTER_DECISION_BUDGET` is `0s`, `-1s`, `10s` or `abc`, once with `ROUTER_TOKEN` set and once unset
- **THEN** loading fails with an error that names `ROUTER_DECISION_BUDGET` (`internal/config/router_config_test.go`)

#### Scenario: Missing default file

- **WHEN** `ROUTER_PROFILES_FILE` is unset and `router-profiles.json` does not exist in the working directory
- **THEN** loading succeeds and the profiles come from the database (`internal/config/router_config_test.go`)

#### Scenario: Start-up line

- **WHEN** the server starts with a router token, 2 profiles and 3 subjects
- **THEN** the log contains one line with the profile count, subject count, budget and tie-breaker flag, and no
  subject or model name (`cmd/server/router_handlers_test.go`, helper `routerStatusLine`)

### Requirement: Profiles file

The profiles file SHALL be a JSON document of version 1 (`profiles` with `models`, `default_model`, optional
`reasoning_effort`; optional `clients` and `default_profile`, validated as before) or version 2 (the export document of
`routing-profiles`). Unknown fields SHALL be rejected. The file SHALL only seed an empty profile store and serve as the
import format.

#### Scenario: Valid examples

- **WHEN** `router-profiles.example.json` (version 1) and `docs/examples/routing-profiles.example.json` (version 2) are
  loaded
- **THEN** both load (`internal/config/router_profiles_test.go`)

#### Scenario: Invalid files

- **WHEN** a table test loads files with: `version` 3, no profiles, an unknown field, a bad profile name, empty
  `models`, a duplicate model, a `default_model` outside `models`, `reasoning_effort` `max`, an empty client name, a
  client mapped to a missing profile, a `default_profile` naming a missing profile, invalid JSON
- **THEN** each fails with an error that names the offending JSON path, e.g. `profiles.std.default_model`
  (`internal/config/router_profiles_test.go`)

### Requirement: Decision request

The body SHALL be a JSON object with `messages` (an array) and optional `requested`, `client`, `user`, `session` (each a
string or null) and `hints` (an object or null). A message is an object with a string `role` and a `content` that is a
string or an array of parts whose text parts have `type` `text` and a string `text`; other elements, parts and unknown
fields SHALL be ignored. `hints` and `session` SHALL not influence the decision; `user` SHALL only select a user subject.

#### Scenario: Spike-shaped request

- **WHEN** the committed fixture `cmd/server/testdata/router/callout-request.json` is posted
- **THEN** the response is `200` (`cmd/server/router_contract_test.go`)

#### Scenario: Content parts

- **WHEN** the last user message has `content` `[{"type":"text","text":"refactor this golang function"},{"type":"image_url","image_url":{"url":"data:,x"}}]`
- **THEN** the decision uses category `coding`

#### Scenario: Malformed body

- **WHEN** the body is not JSON, is a JSON array, lacks `messages`, has `messages` null or a string, or has `client` or
  `user` as a number
- **THEN** each answers `400` with body `{"error":"bad_request"}` and `pipimink_router_rejected_total{reason="bad_request"}`
  rises (`cmd/server/router_handlers_test.go`)

#### Scenario: Body too large

- **WHEN** the body is one byte larger than `MAX_REQUEST_SIZE`
- **THEN** the response is `413` with body `{"error":"too_large"}`

### Requirement: Per-client candidate set

The service SHALL resolve the profile as `routing-profiles` "Profile resolution" defines and take the candidates its
"Candidate rules" define. The answered `model` SHALL always be one of those candidates or the resolved profile's
`default_model`.

#### Scenario: Better model outside the allowlist

- **WHEN** client `c1`'s profile allows `m-a` and `m-b` and has no tags, and enabled model `m-c` has the highest
  benchmark score for the prompt's category
- **THEN** the answer is `m-a` or `m-b` (`cmd/server/router_handlers_test.go`)

#### Scenario: Never outside the allowlist

- **WHEN** a test runs 500 decisions over generated registries, profiles (with and without tags and overrides) and
  prompts, with and without a tie-breaker that returns arbitrary names, and with forced default answers
- **THEN** every answered `model` is a candidate of the resolved profile or its default model
  (`internal/routing/score_test.go` and `cmd/server/router_profiles_test.go`)

#### Scenario: Unlisted client with default profile

- **WHEN** the default profile is `std` and the request has `client` `nobody` or no `client` and `requested` `auto`
  (not a profile)
- **THEN** the answer comes from profile `std` and the decision log row has profile `std` and the given client

#### Scenario: Unlisted client without default profile

- **WHEN** no default profile is set and the request has an unlisted client and a `requested` name that is no profile
- **THEN** the response is `403` with `{"error":"unknown_client"}` and
  `pipimink_router_rejected_total{reason="unknown_client"}` rises

#### Scenario: Direct-source model skipped

- **WHEN** an `agentgateway` provider named `gateway` is enabled and a profile allows `m-a` (source `gateway`) and `m-d`
  (source `openai`, better scores)
- **THEN** `POST /v1/route` answers `m-a`; without the gateway provider it answers `m-d`
  (`cmd/server/gateway_route_test.go`)

### Requirement: Deterministic scoring

Without the tie-breaker the answer SHALL be a pure function of the decision input, the resolved profile, the cost tiers
and the candidates' tags, benchmark scores and average latencies. The decision input SHALL be the text of all `system`
messages and of the last `user` message, joined by newlines and cut to its first 16384 bytes on a UTF-8 boundary.
Classification SHALL follow P1's design D5, scoring the `routing-profiles` "Weighted scoring"; ties go by model name.

#### Scenario: Classification table

- **WHEN** the table test of the P1 design D5 classifies its example inputs
- **THEN** each yields the listed category, including `general` for an input without keyword hits
  (`internal/routing/classify_test.go`)

#### Scenario: Benchmark evidence decides

- **WHEN** with default weights the input is a coding request and candidates `m-a` (coding score 0.9) and `m-b` (coding
  score 0.6) have equal tags and latency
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

### Requirement: Router metrics

`GET /metrics` SHALL expose `pipimink_router_decisions_total{outcome}` (`scored`, `tiebreak`, `default`),
`pipimink_router_defaults_total{reason}` (`budget`, `no_candidates`, `error`),
`pipimink_router_rejected_total{reason}` (`unauthorized`, `bad_request`, `too_large`, `unknown_client`),
`pipimink_router_not_allowed_total`, `pipimink_router_cache_hits_total` and the histogram
`pipimink_router_decision_duration_seconds`. No label SHALL carry a client, user, model or prompt value.

#### Scenario: Counters after decisions

- **WHEN** one scored, one tie-broken and one budget-default decision are answered, the scored one for a requested
  profile the client may not use
- **THEN** `/metrics` shows `outcome="scored"` 1, `outcome="tiebreak"` 1, `outcome="default"` 1, `reason="budget"` 1,
  `pipimink_router_not_allowed_total` 1 and a histogram count of 3 (`cmd/server/router_metrics_test.go`)

### Requirement: Proxy mode unchanged

Without routing profiles, `/chat`, `/v1/chat/completions`, `/v1/models` and the Ollama-compatible endpoints SHALL behave
as before and the router SHALL add no step to them; with profiles they SHALL follow `routing-profiles` "Proxy mode uses
profiles".

#### Scenario: Existing tests untouched

- **WHEN** the build is complete
- **THEN** `git diff --name-only --diff-filter=MD origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/*_test.go'`
  lists no file other than `cmd/server/gateway_catalog_test.go`, `cmd/server/router_handlers_test.go` and
  `cmd/server/router_metrics_test.go`, and `go test -short ./...` passes
