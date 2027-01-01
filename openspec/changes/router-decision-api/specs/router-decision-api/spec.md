# Spec Delta: router-decision-api

## Purpose

Defines the router, the service an AI gateway asks for a virtual model: who may call it, what it accepts and answers,
how it picks a model from the caller's allowed set from measured evidence, what it knows and how long, and what it
reports to PiPiMink Management.

## ADDED Requirements

### Requirement: Router service credential

The router SHALL answer `POST /v1/route` only when `Authorization` is `Bearer <token>` and the token equals
`ROUTER_TOKEN` or a set `ROUTER_TOKEN_PREVIOUS`, compared as SHA-256 digests in constant time, before it reads the body.
Every other request SHALL get `401 {"error":"unauthorized"}`. Other paths of this listener SHALL answer `404`.

#### Scenario: Valid router token

- **WHEN** a valid body is posted with the current token, and again with the previous token
- **THEN** both answers are `200` (`router/service/tests/auth.rs`)

#### Scenario: Other credentials

- **WHEN** `/v1/route` is called without credentials, with a wrong bearer token, with the sync token, with an
  `X-API-Key` header and with a `ppm_` token
- **THEN** each answers `401` without reading the body and `pipimink_router_rejected_total{reason="unauthorized"}` rises
  by one per request (`router/service/tests/auth.rs`)

#### Scenario: Nothing else on the listener

- **WHEN** `GET /v1/route`, `GET /metrics`, `GET /healthz` and `POST /v1/chat/completions` are sent to the decision
  listener with the router token
- **THEN** the first answers `405`, the others `404` (`router/service/tests/auth.rs`)

### Requirement: Router configuration at start

The router SHALL refuse to start, with an error that names the variable and never its value, when a required variable is
missing or a value breaks the rules of design D3.

#### Scenario: Bad values

- **WHEN** the router starts with a 31-character `ROUTER_TOKEN`, without `ROUTER_SYNC_TOKEN`, with both tokens equal,
  with `ROUTER_MANAGEMENT_URL` `ftp://x` or one with user information, with `ROUTER_DECISION_BUDGET` `0s`, `10s` or
  `abc`, and with `ROUTER_SNAPSHOT_MAX_AGE` `30m`
- **THEN** each start fails with a message that contains the variable name and not the value
  (`router/service/tests/config.rs`)

### Requirement: Management configuration for the router

Management SHALL read the profiles file only when `ROUTER_SYNC_TOKEN` is set, and SHALL then refuse to start with an
error naming the variable or file, never the token, when a sync token is shorter than 32 characters or the file is
missing or invalid. Without `ROUTER_SYNC_TOKEN` it SHALL start as before.

#### Scenario: Short sync token

- **WHEN** configuration is loaded with a 31-character `ROUTER_SYNC_TOKEN`
- **THEN** loading fails with an error that contains `ROUTER_SYNC_TOKEN` and not the token
  (`internal/config/router_config_test.go`)

#### Scenario: Missing profiles file

- **WHEN** `ROUTER_SYNC_TOKEN` is set and `ROUTER_PROFILES_FILE` names a missing file
- **THEN** loading fails with an error that names `ROUTER_PROFILES_FILE` (`internal/config/router_config_test.go`)

#### Scenario: Upgraded instance without a router

- **WHEN** no `ROUTER_` variable is set and `ROUTER_PROFILES_FILE`'s default file does not exist
- **THEN** loading succeeds and both `/router/` paths answer `401` (`internal/config/router_config_test.go`,
  `cmd/server/router_sync_test.go`)

### Requirement: Profiles file

The profiles file SHALL be a JSON object with `version` 1, `profiles` (1 to 100 names matching
`^[a-z0-9][a-z0-9_-]{0,63}$`, each with `models`, `default_model` and optional `reasoning_effort`), optional `clients`
(at most 10000, client name to profile) and optional `default_profile`, validated as design D3 lists. Unknown fields
SHALL be rejected.

#### Scenario: Valid example

- **WHEN** `router-profiles.example.json` from the repository root is loaded
- **THEN** loading succeeds (`internal/config/router_profiles_test.go`)

#### Scenario: Invalid files

- **WHEN** a table test loads files with: `version` 2, no profiles, 101 profiles, an unknown field, a bad profile name,
  empty `models`, a duplicate model, a model name with a space, a model named like a profile, a `default_model` outside
  `models`, `reasoning_effort` `max`, an empty client name, a client name with a newline, a client mapped to a missing
  profile, a `default_profile` naming a missing profile, invalid JSON, a file of 4194305 bytes
- **THEN** each fails with an error that names the offending JSON path or `file too large`
  (`internal/config/router_profiles_test.go`)

### Requirement: Reserved router names

Every variable name of design D3 SHALL be a PiPiMink configuration name, so the API key vault and every `api_key_env`
reject it with `400`.

#### Scenario: Router tokens in the vault

- **WHEN** an admin sends `PUT /admin/api-keys/ROUTER_TOKEN` and `PUT /admin/api-keys/ROUTER_SYNC_TOKEN`
- **THEN** both answer `400` and `.env` is byte-identical (`cmd/server/router_sync_test.go`)

### Requirement: Decision request

The body SHALL be a JSON object with `messages` (an array) and optional `requested`, `client`, `session` (each a string
or null) and `hints` (an object or null). A message is an object with a string `role` and a `content` that is a string
or an array of parts whose text parts have `type` `text` and a string `text`; other elements, parts and unknown
top-level fields SHALL be ignored. `hints` and `session` SHALL not influence the decision.

#### Scenario: Gateway-shaped request

- **WHEN** the committed fixture `router/testdata/contract/callout-request.json` (the body the example gateway
  configuration produces) is posted
- **THEN** the response is `200` (`router/service/tests/route.rs`)

#### Scenario: Content parts

- **WHEN** the last user message has `content` `[{"type":"text","text":"refactor this golang function"},{"type":"image_url","image_url":{"url":"data:,x"}}]`
- **THEN** the decision uses category `coding` (`router/core/tests/request.rs`)

#### Scenario: Malformed body

- **WHEN** the body is not JSON, is an array, lacks `messages`, has `messages` null or a string, has `client` as a
  number, repeats `client`, or nests deeper than 128 levels
- **THEN** each answers `400 {"error":"bad_request"}` and `pipimink_router_rejected_total{reason="bad_request"}` rises
  (`router/service/tests/route.rs`)

#### Scenario: Any bytes

- **WHEN** the parser gets 100000 generated inputs (random bytes and mutations of the fixture)
- **THEN** each returns a parsed request or a rejection, never a panic (`router/core/tests/request.rs`)

#### Scenario: Limits

- **WHEN** a body is one byte larger than `ROUTER_MAX_REQUEST_SIZE`, a body stalls for more than 5 seconds, and a 33rd
  request arrives while 32 are being read
- **THEN** the answers are `413 {"error":"too_large"}`, `408`, and `503 {"error":"busy"}`
  (`router/service/tests/route.rs`)

### Requirement: Decision response

A decision SHALL be answered `200`, `Content-Type: application/json`, with `model`, `reason` (at most 200 ASCII
characters built only from fixed words, the category, counts and numbers), `decision_id` (a new random UUID) and
`reasoning_effort` only when the profile sets one. Other answers SHALL have the body `{"error":"<reason>"}`.

#### Scenario: Response shape

- **WHEN** the fixture is posted for a client whose profile has no `reasoning_effort`
- **THEN** the JSON has exactly the keys `model`, `reason`, `decision_id`, and the id matches
  `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`; with `reasoning_effort` `high` in the profile
  it also has that value (`router/service/tests/route.rs`)

### Requirement: Per-client candidate set

The router SHALL resolve the profile from `client`: a listed client uses its profile; an empty, missing or unlisted
client uses `default_profile` when set and otherwise gets `403 {"error":"unknown_client"}`. Candidates SHALL be the
profile's `models` that the snapshot lists. The answered `model` SHALL always be one of the profile's `models`.

#### Scenario: Better model outside the allowlist

- **WHEN** client `c1` may use `m-a` and `m-b`, and `m-c` has the highest score for the prompt's category
- **THEN** the answer is `m-a` or `m-b` (`router/core/tests/score.rs`)

#### Scenario: Never outside the allowlist

- **WHEN** 500 decisions run over generated snapshots, including forced default answers
- **THEN** every answered `model` is in the client's profile `models` (`router/core/tests/score.rs`)

#### Scenario: Unlisted client

- **WHEN** `client` is `nobody` or missing, once with `default_profile` `std` and once without
- **THEN** the first answer comes from `std`; the second is `403` and counted as `unknown_client`
  (`router/service/tests/route.rs`)

### Requirement: No outside call while answering

While it answers, the router SHALL open no network connection and wait for none: no database, no Management, no LLM.

#### Scenario: Management stopped

- **WHEN** Management is stopped after the first snapshot and 1000 decisions are requested, with a stub that counts
  every connection of the router
- **THEN** all answers are `200`, none waits for a connection, and only background fetches and record batches reach the
  counter (`router/service/tests/offline.rs`)

### Requirement: Category detection

The router SHALL map the decision input (text of all `system` messages and of the last `user` message, joined by
newlines, cut to 16384 bytes on a UTF-8 boundary) to one benchmark category or `general`, for German and English, with
the classifier chosen in milestone M0. A missing or damaged model file SHALL switch it to keywords, never stop it.

#### Scenario: Classification table

- **WHEN** the keyword classifier gets the German and English inputs of design D5
- **THEN** each yields the listed category (`router/core/tests/classify.rs`)

#### Scenario: Only the last user message counts

- **WHEN** an earlier user message asks for a poem and the last one asks to debug a stack trace
- **THEN** the category is `coding` (`router/core/tests/request.rs`)

#### Scenario: Local model unavailable

- **WHEN** the router starts with `ROUTER_CLASSIFIER=auto` and the model file is missing or has another checksum
- **THEN** it starts, logs one line, answers with the keyword category, and
  `pipimink_router_classifier_info{kind="keywords"}` is 1 (`router/service/tests/route.rs`; only when M0 ended with go)

#### Scenario: Measured choice

- **WHEN** `router-eval report` runs on the committed evaluation set
- **THEN** `router/eval/RESULT.md` lists for every compared classifier the correct-category share overall, per category
  and per language, the quality lost, latency and memory, and the go or no-go by the rule of design D17
  (`scripts/router-check.sh --eval`)

### Requirement: Evaluation set

The repository SHALL hold at least 200 synthetic prompts with expected category, at least 10 per label and language, in
German and English, separate from any training prompts, none of them a real user prompt.

#### Scenario: Set is balanced and separate

- **WHEN** the set test reads `prompts.jsonl` and `train.jsonl`
- **THEN** it counts 320 prompts, 20 per label and language, none longer than 600 characters, and no normalised text in
  both files (`router/core/tests/evalset.rs`)

### Requirement: Deterministic scoring

The answer SHALL be a pure function of the decision input, the snapshot and the decision time, by the tables and formula
of design D6: candidates rank by evidence level (results for the category, results for at least four other categories,
none), then by `0.6·B + 0.3·T + 0.1·L`, then by name. A candidate without evidence SHALL never be answered as a scored
decision. The `reason` SHALL show the evidence level, the three parts and what decided.

#### Scenario: Scoring table

- **WHEN** the cases of design D6 are ranked
- **THEN** each yields the listed winner and `decided` word (`router/core/tests/score.rs`)

#### Scenario: Unmeasured model does not win

- **WHEN** for a coding request `m-a` has coding score 0.4 from 5 tasks and `m-b` has no result but the strength
  `code-generation` and the lowest latency
- **THEN** the answer is `m-a` with `evidence=category` and `decided=evidence` (`router/core/tests/score.rs`)

#### Scenario: Old results

- **WHEN** `m-a` has 0.80 from a run 200 days ago and `m-b` 0.75 from 10 days ago, all else equal
- **THEN** the answer is `m-b`; with `m-a` at 0.95 it is `m-a` (`router/core/tests/score.rs`)

#### Scenario: Stable result

- **WHEN** the same request is decided 100 times at the same test time
- **THEN** all answers have the same `model` and `reason` (`router/core/tests/score.rs`)

### Requirement: Budget and default answers

After parsing, the router SHALL answer within `ROUTER_DECISION_BUDGET` (default `700ms`). When the decision is not
ready, no candidate exists, no candidate has evidence, or it fails internally, it SHALL answer `200` with the profile's
`default_model`, reason `default=<cause>` (`budget`, `no_candidates`, `no_evidence`, `error`) and count the cause.

#### Scenario: Causes

- **WHEN** no profile model is available, no candidate has evidence, and the decision step panics
- **THEN** the answers are `200` with the `default_model` and the reasons `default=no_candidates`,
  `default=no_evidence` and `default=error`, and the router keeps serving (`router/service/tests/route.rs`)

#### Scenario: Budget exhausted

- **WHEN** the decision step is blocked by a test hook and the budget is `100ms`
- **THEN** the answer is `200` with reason `default=budget` after at least `100ms` and at most `300ms`
  (`router/service/tests/route.rs`)

### Requirement: Latency and memory targets

With 20 candidates and prompts up to 16 KiB, the 95th percentile of the answer time of the release build SHALL be below
5 ms with keywords only and below 30 ms with a local model, and the process SHALL stay below 512 MiB, or the measured
value and the owner's decision about it SHALL be recorded in `router/eval/RESULT.md`.

#### Scenario: Measured against the release build

- **WHEN** `router-eval latency` sends 2000 sequential requests each of 2 KiB and 16 KiB over loopback and
  `router-eval memory` sends 32 parallel requests of 10 MiB
- **THEN** p50, p95, maximum and peak memory are printed and compared with the targets
  (`scripts/router-check.sh --eval`)

### Requirement: Snapshot endpoint

`GET /router/snapshot` of Management SHALL answer the schema 1 document of design D14 with a strong `ETag`, `304` for a
matching `If-None-Match` and `503` when the database fails. It and `POST /router/decisions` SHALL accept only `Bearer`
with `ROUTER_SYNC_TOKEN` or a set `ROUTER_SYNC_TOKEN_PREVIOUS`, compared as digests in constant time; that token SHALL
open no other path.

#### Scenario: Contract file

- **WHEN** the document is built twice from the seeded data of the test
- **THEN** both are byte-equal to `router/testdata/contract/snapshot-v1.json`, which the Rust loader accepts
  (`internal/routersync/snapshot_test.go`, `router/core/tests/snapshot.rs`)

#### Scenario: Credentials

- **WHEN** both paths are called without credentials, with the admin `X-API-Key`, an admin's `ppm_` token, a session
  cookie and `ROUTER_TOKEN`, and `GET /admin/settings` with the sync token
- **THEN** each answers `401` (`cmd/server/router_sync_test.go`)

#### Scenario: Latest result per task

- **WHEN** a model has two results for task `t1` (0.2, then 0.8 later) and one for `t2` (0.6) in `coding`
- **THEN** the snapshot has score 0.7, `results` 2 and the later `last_run_at`
  (`internal/database/router_evidence_live_test.go`, PostgreSQL)

#### Scenario: Nothing private in the document

- **WHEN** the document is built for providers with base URLs and keys and for rows with prompts
- **THEN** its field names equal the fixed list of the test and no URL, key or prompt occurs in it
  (`internal/routersync/snapshot_test.go`)

### Requirement: Snapshot refresh

The router SHALL fetch the snapshot at start and every 5 seconds, activate a valid change as a whole, and keep the last
good snapshot when the fetch fails or the document is invalid or has an unsupported schema.

#### Scenario: Change arrives

- **WHEN** a client is moved to another profile in the stub Management
- **THEN** a decision at most 10 seconds later uses the new profile (`router/service/tests/snapshot_sync.rs`)

#### Scenario: Bad answers

- **WHEN** the stub answers `401`, `500`, a redirect, an invalid document, schema 99, or more than 16 MiB
- **THEN** decisions go on with the last good snapshot and the matching `pipimink_router_snapshot_fetch_total` result
  rises (`router/service/tests/snapshot_sync.rs`)

### Requirement: Last good snapshot

The router SHALL keep the last good snapshot in `ROUTER_SNAPSHOT_FILE` with mode `0600`, replaced atomically and
protected by an HMAC, and SHALL start and decide from it without Management. It SHALL ignore a file that is not regular,
has a wrong HMAC, is invalid or comes from the future. Without a confirmation by Management for
`ROUTER_SNAPSHOT_MAX_AGE` it SHALL answer `503 {"error":"no_snapshot"}`.

#### Scenario: Start without Management

- **WHEN** the router is stopped, Management is stopped, and the router starts again
- **THEN** `/readyz` is `200` and a decision is answered from the file (`router/service/tests/snapshot_file.rs`)

#### Scenario: Tampered or broken file

- **WHEN** one byte of the file is changed, it is cut, it is a symbolic link, or it was written with another sync token
- **THEN** it is ignored with one log line naming the cause, `/v1/route` answers `503` and a later fetch recovers;
  with the old token in `ROUTER_SYNC_TOKEN_PREVIOUS` the file loads (`router/service/tests/snapshot_file.rs`)

#### Scenario: Too old

- **WHEN** the test clock moves past the maximum age without a confirmation
- **THEN** answers change from `200` to `503`, `/readyz` is `503`, and both recover after a `304`
  (`router/service/tests/snapshot_file.rs`)

#### Scenario: Directory not writable

- **WHEN** the snapshot directory cannot be written
- **THEN** decisions work and `pipimink_router_snapshot_store_errors_total` rises
  (`router/service/tests/snapshot_file.rs`)

### Requirement: Decision records

The router SHALL send a record of every `200` answer to a gateway request to `POST /router/decisions` in the background,
from a bounded queue, and SHALL never delay, change or fail an answer because of it. Management SHALL check every
record, store valid ones once per `decision_id`, set source `gateway-callout` itself, and answer the accepted and
rejected counts.

#### Scenario: Management down and queue full

- **WHEN** Management is down and 10050 decisions are answered
- **THEN** all are `200`, 50 records are counted as `queue_full`, and the others arrive after Management returns
  (`router/service/tests/records.rs`)

#### Scenario: Repeated batch

- **WHEN** the same batch is posted twice
- **THEN** both answers are `200` and each decision has one row (`internal/database/analytics_live_test.go`, PostgreSQL)

#### Scenario: Bad records

- **WHEN** a batch holds a valid record and ones with a bad UUID, a time 8 days old, a 201-character reason, a reason
  with a newline, and a `source` field `proxy`
- **THEN** the answer is `{"accepted":2,"rejected":4}` and both stored rows have source `gateway-callout`
  (`cmd/server/router_sync_test.go`)

#### Scenario: Migration and list

- **WHEN** migrations run on a database of the previous release and an admin lists decisions after one proxy and one
  callout decision
- **THEN** old rows read source `proxy`, a second run applies nothing, and both rows show `source`, `client`, `profile`,
  `requestedModel`, `decisionId`, `fallbackReason` (`internal/database/migrate_live_test.go`,
  `internal/database/analytics_live_test.go`)

### Requirement: Proxy analytics unchanged

The analytics aggregates (KPI summary with its top model, model usage, latency per model, latency series and latency
percentiles, each with its user-scoped variant) SHALL count only rows with source `proxy`.

#### Scenario: Mixed rows

- **WHEN** the database holds proxy rows and callout rows in the same time range
- **THEN** every aggregate equals its value with the callout rows deleted (`internal/database/analytics_live_test.go`,
  PostgreSQL)

### Requirement: Router metrics

`GET /metrics` on the operations listener SHALL expose the metrics of design D10. No label SHALL carry a client, model
or prompt value.

#### Scenario: Counters after decisions

- **WHEN** one scored and one budget-default decision are answered and one request is unauthorized
- **THEN** the output shows `outcome="scored"` 1, `outcome="default"` 1, `reason="budget"` 1, `reason="unauthorized"` 1
  and a histogram count of 2 (`router/service/tests/metrics.rs`)

### Requirement: Gateway example contract

The repository SHALL ship `docs/examples/agentgateway-callout.yaml`, also verbatim in `SETUP.md`, whose callout body
sends exactly `messages`, `requested`, `client` and `session`, which reads `model` from `callout.body.model`, sets
`failureMode.fallback`, a `requestTimeout` above the default budget, `backendAuth`, and keys its cache on
`apiKey.client` and the quoted session header expression.

#### Scenario: Example matches the contract

- **WHEN** the contract test reads the example, `SETUP.md` and the request fixture
- **THEN** the field names are equal, the required keys are present, the timeout is above `700ms`, and `SETUP.md`
  contains the file verbatim (`router/service/tests/gateway_example.rs`)

### Requirement: Locked and permissive dependencies

The router SHALL build only from a committed `Cargo.lock` with dependencies from crates.io under the licences of design
D13, and its release image SHALL be built for amd64 and arm64 and signed like the present image.

#### Scenario: Locked build

- **WHEN** `scripts/router-check.sh` runs
- **THEN** every cargo command uses `--locked`, `git diff --exit-code router/Cargo.lock` succeeds, `cargo metadata`
  shows no source other than crates.io and no other licence, and the script prints no `FAIL`

### Requirement: Proxy mode unchanged

`/chat`, `/v1/chat/completions`, `/v1/models` and the Ollama-compatible endpoints SHALL behave as before; the router
SHALL add no step to them and no setting to an existing instance.

#### Scenario: Existing tests untouched

- **WHEN** the build is complete
- **THEN** `git diff --name-only --diff-filter=MD origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/'` prints
  nothing and `go test -short ./...` passes
