# Spec Delta: router-decision-api

## MODIFIED Requirements

### Requirement: Router service credential

The router SHALL answer `POST /v1/route` only when `Authorization` is `Bearer <token>` and the token equals
`ROUTER_TOKEN` or a set `ROUTER_TOKEN_PREVIOUS` (gateway), or `ROUTER_SYNC_TOKEN` or a set `ROUTER_SYNC_TOKEN_PREVIOUS`
(Management, for the internal modes of `routing-profiles`), compared as SHA-256 digests in constant time, before it
reads the body. Every other request SHALL get `401 {"error":"unauthorized"}`. Other paths of this listener SHALL answer
`404`.

#### Scenario: Valid router token

- **WHEN** a valid body is posted with the current token, and again with the previous token
- **THEN** both answers are `200`; with the current and the previous sync token and `mode` `proxy` or `preview` they are
  `200` as well (`router/service/tests/auth.rs`)

#### Scenario: Other credentials

- **WHEN** `/v1/route` is called without credentials, with a wrong bearer token, with an `X-API-Key` header, with a
  `ppm_` token, and with an empty bearer value while both previous tokens are unset
- **THEN** each answers `401` without reading the body and `pipimink_router_rejected_total{reason="unauthorized"}` rises
  by one per request (`router/service/tests/auth.rs`)

#### Scenario: Nothing else on the listener

- **WHEN** `GET /v1/route`, `GET /metrics`, `GET /healthz` and `POST /v1/chat/completions` are sent to the decision
  listener with the router token
- **THEN** the first answers `405`, the others `404` (`router/service/tests/auth.rs`)

### Requirement: Management configuration for the router

Management SHALL refuse to start, with an error that names the variable or file and never the token, when a sync token
is shorter than 32 characters, equals `ADMIN_API_KEY` or is only a previous one, `ROUTER_DECISION_BUDGET` is not a
duration greater than 0 and below `10s`, `ROUTER_URL` is no `http` or `https` origin or is set without
`ROUTER_SYNC_TOKEN`, `ROUTER_PROFILES_FILE` names a missing file, or an existing profiles file is invalid. A missing
file at the default path SHALL be no error, with or without `ROUTER_SYNC_TOKEN`.

#### Scenario: Short sync token

- **WHEN** configuration is loaded with a 31-character `ROUTER_SYNC_TOKEN`
- **THEN** loading fails with an error that contains `ROUTER_SYNC_TOKEN` and not the token
  (`internal/config/router_config_test.go`)

#### Scenario: Unsafe sync tokens

- **WHEN** configuration is loaded with `ROUTER_SYNC_TOKEN` equal to `ADMIN_API_KEY`, and with only
  `ROUTER_SYNC_TOKEN_PREVIOUS`
- **THEN** both fail with an error that names the variable and not the value (`internal/config/router_config_test.go`)

#### Scenario: Missing explicit profiles file

- **WHEN** `ROUTER_PROFILES_FILE` names a missing file, with and without `ROUTER_SYNC_TOKEN`
- **THEN** loading fails with an error that names `ROUTER_PROFILES_FILE` (`internal/config/router_config_test.go`)

#### Scenario: Bad budget or router address

- **WHEN** `ROUTER_DECISION_BUDGET` is `0s`, `-1s`, `10s` or `abc`, or `ROUTER_URL` is `ftp://x`, has user information
  or is set without `ROUTER_SYNC_TOKEN`
- **THEN** loading fails with an error that names the variable; `ROUTER_URL` with `http` loads and logs the clear-text
  warning (`internal/config/router_config_test.go`)

#### Scenario: Missing default file

- **WHEN** `ROUTER_PROFILES_FILE` is unset and `router-profiles.json` does not exist in the working directory
- **THEN** loading succeeds and the profiles come from the database (`internal/config/router_config_test.go`)

#### Scenario: Upgraded instance without a router

- **WHEN** no `ROUTER_` variable is set and no profiles file exists
- **THEN** loading succeeds and both `/router/` paths answer `401` (`internal/config/router_config_test.go`,
  `cmd/server/router_sync_test.go`)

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

- **WHEN** a table test loads files with: `version` 3, no profiles, 101 profiles, an unknown field, a bad profile name,
  empty `models`, a duplicate model, a model name with a space, a model named like a profile, a `default_model` outside
  `models`, `reasoning_effort` `max`, an empty client name, a client name with a newline, a client mapped to a missing
  profile, a `default_profile` naming a missing profile, invalid JSON, a file of 4194305 bytes
- **THEN** each fails with an error that names the offending JSON path, e.g. `profiles.std.default_model`, or `file too
  large`
  (`internal/config/router_profiles_test.go`)

### Requirement: Decision request

The body SHALL be a JSON object with `messages` (an array of objects with a string `role` and a `content` that is a
string or an array of text parts) and optional `requested`, `client`, `user`, `session` (each a string or null) and
`hints` (an object or null). Other elements, parts and top-level fields SHALL be ignored; `hints` and `session` SHALL
not influence the decision. A `requested`, `client` or `user` with more than 128 characters or a control character SHALL
be refused.

#### Scenario: Gateway-shaped request

- **WHEN** the committed fixture `router/testdata/contract/callout-request.json` (the body the example gateway
  configuration produces) is posted
- **THEN** the response is `200` (`router/service/tests/route.rs`)

#### Scenario: Content parts

- **WHEN** the last user message has `content` `[{"type":"text","text":"refactor this golang function"},{"type":"image_url","image_url":{"url":"data:,x"}}]`
- **THEN** the decision uses category `coding` (`router/core/tests/request.rs`)

#### Scenario: Malformed body

- **WHEN** the body is not JSON, is an array, lacks `messages`, has `messages` null or a string, has `client` or `user`
  as a number, repeats `client`, nests deeper than 128 levels, or has a `client`, `user` or `requested` of 129
  characters or with a newline
- **THEN** each answers `400 {"error":"bad_request"}` and `pipimink_router_rejected_total{reason="bad_request"}` rises
  (`router/service/tests/route.rs`)

#### Scenario: Longest identity values

- **WHEN** `client` (listed), `user` and `requested` have exactly 128 characters, umlauts included
- **THEN** the answer is `200` and the queued record holds `client` and `requested` unchanged
  (`router/service/tests/records.rs`)

#### Scenario: Any bytes

- **WHEN** the parser gets 100000 generated inputs (random bytes and mutations of the fixture)
- **THEN** each returns a parsed request or a rejection, never a panic (`router/core/tests/request.rs`)

#### Scenario: Limits

- **WHEN** a body is one byte larger than `ROUTER_MAX_REQUEST_SIZE`, a body stalls for more than 5 seconds, and a 33rd
  request arrives while 32 are being read
- **THEN** the answers are `413 {"error":"too_large"}`, `408`, and `503 {"error":"busy"}`
  (`router/service/tests/route.rs`)

### Requirement: Per-client candidate set

The router SHALL resolve the profile as `routing-profiles` "Profile resolution" defines and take the candidates its
"Candidate rules" define. Every answered `model`, scored or default, SHALL be one of the resolved profile's `models`
**and** listed by the active snapshot, and for a gateway request have `callout` true; otherwise the answer SHALL be `503
{"error":"no_safe_default"}`.

#### Scenario: Better model outside the allowlist

- **WHEN** client `c1`'s profile allows `m-a` and `m-b`, and `m-c` has the highest score for the prompt's category
- **THEN** the answer is `m-a` or `m-b` (`router/core/tests/score.rs`)

#### Scenario: Never outside the allowlist

- **WHEN** 500 decisions run over generated snapshots and profiles (with and without tags and overrides), including
  forced default answers
- **THEN** every answered `model` is in the resolved profile's `models` and in the snapshot, for the gateway with
  `callout` true
  (`router/core/tests/score.rs`, `router/service/tests/profiles.rs`)

#### Scenario: Default model not served by the gateway

- **WHEN** the `default_model` has `callout` false and no candidate has evidence
- **THEN** a gateway request gets `503 {"error":"no_safe_default"}` and a proxy request the `default_model`
  (`router/service/tests/profiles.rs`)

#### Scenario: Unlisted client

- **WHEN** `client` is `nobody` or missing, once with default profile `std` and once without, each with `requested`
  `auto-coding` (a profile) and `m-x` (none)
- **THEN** the answers with `std` come from `auto-coding` and `std`; without it each is `403` and counted as
  `unknown_client` (`router/service/tests/profiles.rs`)

### Requirement: Deterministic scoring

The answer SHALL be a pure function of decision input, snapshot and time, by design D6 of `router-decision-api` and
`routing-profiles` "Weighted scoring": candidates rank by evidence level, then by the weighted score; among those equal
to the best remaining one speed SHALL decide, then the cost tier, then profile tags, then tags, then the name; before
both kinds of tags every model SHALL be out that is clearly worse than any other one left. A candidate without evidence
SHALL never win a scored decision. The `reason` SHALL show the evidence level, the score parts and what decided.

#### Scenario: Scoring table

- **WHEN** the cases of `router-decision-api` design D6 are ranked with default weights
- **THEN** each yields the listed winner and `decided` word (`router/core/tests/score.rs`)

#### Scenario: Chain of near-equal scores

- **WHEN** all chains of `router-decision-api` design D6 are ranked in every input order
- **THEN** the rank is the listed one each time (`router/core/tests/score.rs`)

#### Scenario: Tags never beat a clearly better benchmark

- **WHEN** 500 random snapshots are decided with default weights, once as they are and once with random tags and profile
  tags
- **THEN** in both the winner's score is at most 0.10 below the best one of its level (`router/core/tests/score.rs`)

#### Scenario: Unmeasured model does not win

- **WHEN** for a coding request `m-a` has coding score 0.4 from 5 tasks and `m-b` has no result but the strength
  `code-generation` and the lowest latency
- **THEN** the answer is `m-a` with `evidence=category` and `decided=evidence` (`router/core/tests/score.rs`)

#### Scenario: Old results

- **WHEN** `m-a` has 0.80 from 5 tasks 200 days ago and `m-b` 0.75 from 5 tasks 10 days ago, margins 0.01, all else equal
- **THEN** the answer is `m-b`; with `m-a` at 0.95 it is `m-a`; with `coding` of `m-a` measured again completely 10 days
  ago (0.80) it is `m-a`; an incomplete repeat leaves `last_run_at` and so the answer `m-b`
  (`router/core/tests/score.rs`)

#### Scenario: Stable result

- **WHEN** the same request is decided 100 times at the same test time
- **THEN** all answers have the same `model` and `reason` (`router/core/tests/score.rs`)

### Requirement: Snapshot endpoint

`GET /router/snapshot` of Management SHALL answer the schema 2 document of `routing-profiles` design D5 with a strong
`ETag`, `304` for a matching `If-None-Match` and `503` when the database fails or the document
breaks the limits of `router-decision-api` D14. It and `POST /router/decisions` SHALL
accept only `Bearer` with `ROUTER_SYNC_TOKEN` or a set `ROUTER_SYNC_TOKEN_PREVIOUS`, compared as digests in constant
time; that token SHALL open no other path.

#### Scenario: Contract files

- **WHEN** the document is built twice from the seeded data of the test
- **THEN** both are byte-equal to `router/testdata/contract/snapshot-v2.json`, and the Rust loader accepts that file and
  `snapshot-v1.json`
  (`internal/routersync/snapshot_test.go`, `router/core/tests/snapshot.rs`)

#### Scenario: Snapshot credentials

- **WHEN** `GET /router/snapshot` is called without credentials, with an empty bearer value, with the admin `X-API-Key`,
  an admin's `ppm_` token, a session cookie and `ROUTER_TOKEN`, and once with no sync token configured
- **THEN** each answers `401` (`cmd/server/router_sync_test.go`)

#### Scenario: Sync token opens nothing else

- **WHEN** `GET /admin/settings`, `POST /models/update` and `GET /auth/tokens` are called with the sync token, and
  `POST /v1/chat/completions` with it while `REQUIRE_AUTH_FOR_CHAT` is `true`
- **THEN** each answers `401`; with `false` the chat request is handled as anonymous (`cmd/server/router_sync_test.go`)

#### Scenario: One bad model does not stop updates

- **WHEN** one model has 10000 strengths, another stored entries with score 7, margin 1.52 and NaN beside
  a good one, a third a result in the inactive category `my-own`
  beside one in `coding`, and a client is removed
- **THEN** the document is served without that client, the first model has 64 strengths, the second keeps its other
  categories and is named in the log, the third is there with `coding` and without `my-own`, and the router accepts the
  document (`internal/routersync/snapshot_test.go`)

#### Scenario: Evidence of the benchmark

- **WHEN** a model has a complete `coding` result of `benchmark-v2` with score 0.7, margin 0.05 and 5 tasks, an own active
  category with terms, and results of the old benchmark in `reasoning`
- **THEN** the document has `coding` with these values and the latency of that category, the own category with its terms,
  and nothing for `reasoning` (`internal/database/router_evidence_live_test.go`, PostgreSQL)

#### Scenario: Nothing private in the document

- **WHEN** the document is built for providers with base URLs and keys and for rows with prompts and example prompts of a category
- **THEN** its field names equal the fixed list of the test and no URL, key or prompt occurs in it
  (`internal/routersync/snapshot_test.go`)

### Requirement: Snapshot lists only served models

The snapshot SHALL list a model only when it is enabled and not removed upstream, and SHALL mark it `callout` false when
an `agentgateway` provider is enabled and the model comes from another source, so the router never answers the gateway a
model it does not serve, not even as default answer.

#### Scenario: Snapshot omits a removed model

- **WHEN** a profile allows `m-a` and `m-r`, both enabled with tags, and `m-r` has `removed_upstream_at` set
- **THEN** the snapshot lists `m-a` and not `m-r`; after the next refresh that returns `m-r` it lists both
  (`internal/routersync/gateway_source_test.go`)

#### Scenario: Direct-source model marked

- **WHEN** an `agentgateway` provider named `gateway` is enabled and a profile allows `m-a` (source `gateway`) and `m-d`
  (source `openai`, better scores)
- **THEN** `m-a` has `callout` true and `m-d` false, and a gateway request gets `m-a`; without the gateway provider both
  are true (`internal/routersync/gateway_source_test.go`, `router/core/tests/candidates.rs`)

### Requirement: Router metrics

`GET /metrics` on the operations listener SHALL expose the metrics of `router-decision-api` design D10 and
`pipimink_router_not_allowed_total`. No label SHALL carry a client, user, model or prompt value.

#### Scenario: Counters after decisions

- **WHEN** one scored decision (for a requested profile the client may not use) and one budget-default decision are
  answered and one request is unauthorized
- **THEN** the output shows `outcome="scored"` 1, `outcome="default"` 1, `reason="budget"` 1, `reason="unauthorized"` 1,
  `pipimink_router_not_allowed_total` 1 and a histogram count of 2 (`router/service/tests/metrics.rs`)

### Requirement: Proxy mode unchanged

Without routing profiles or without `ROUTER_URL`, `/chat`, `/v1/chat/completions`, `/v1/models` and the
Ollama-compatible endpoints SHALL behave as before and the router SHALL add no step to them; otherwise they SHALL follow
`routing-profiles` "Proxy mode uses profiles".

#### Scenario: Existing tests untouched

- **WHEN** the build is complete
- **THEN** `git diff --name-only --diff-filter=MD origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/*_test.go'`
  lists no file other than `cmd/server/gateway_catalog_test.go` and `cmd/server/router_sync_test.go`, and
  `go test -short ./...` passes
