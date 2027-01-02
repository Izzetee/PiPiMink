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
  `X-API-Key` header, with a `ppm_` token, and with an empty bearer value while `ROUTER_TOKEN_PREVIOUS` is unset
- **THEN** each answers `401` without reading the body and `pipimink_router_rejected_total{reason="unauthorized"}` rises
  by one per request (`router/service/tests/auth.rs`)

#### Scenario: Nothing else on the listener

- **WHEN** `GET /v1/route`, `GET /metrics`, `GET /healthz` and `POST /v1/chat/completions` are sent to the decision
  listener with the router token
- **THEN** the first answers `405`, the others `404` (`router/service/tests/auth.rs`)

### Requirement: Limits before authentication

Each listener of the router SHALL close a connection whose request headers take longer than 5 seconds or that is idle
for 60 seconds, and SHALL serve at most 256 connections at once. Rejections SHALL write at most one log line per second
and cause, with the count of the rejections since the last line.

#### Scenario: Stalled and surplus connections

- **WHEN** a client sends half a header and stops, and 256 idle connections are open while another one arrives
- **THEN** the first is closed after 5 to 6 seconds, and the further one is served only after one of the 256 has closed
  (`router/service/tests/limits.rs`)

#### Scenario: Flood of rejections

- **WHEN** 1000 unauthorized requests arrive within one second
- **THEN** each answers `401`, the counter rises by 1000 and at most 2 log lines are written
  (`router/service/tests/limits.rs`)

### Requirement: Router configuration at start

The router SHALL refuse to start, with an error that names the variable and never its value, when a required variable is
missing or a value breaks the rules of design D3. No gateway token, current or previous, may equal a sync token, current
or previous.

#### Scenario: Bad values

- **WHEN** the router starts with a 31-character `ROUTER_TOKEN`, without `ROUTER_SYNC_TOKEN`, with both tokens equal,
  with `ROUTER_TOKEN_PREVIOUS` equal to `ROUTER_SYNC_TOKEN`, with a previous token but not its current one, with
  `ROUTER_MANAGEMENT_URL` `ftp://x` or one with user information, with `ROUTER_DECISION_BUDGET` `0s`, `10s` or `abc`,
  with `ROUTER_MAX_REQUEST_SIZE` `33554433`, and with `ROUTER_SNAPSHOT_MAX_AGE` `30m`
- **THEN** each start fails with a message that contains the variable name and not the value
  (`router/service/tests/config.rs`)

### Requirement: Management configuration for the router

Management SHALL read the profiles file only when `ROUTER_SYNC_TOKEN` is set, and SHALL then refuse to start with an
error naming the variable or file, never the token, when a sync token is shorter than 32 characters or equals
`ADMIN_API_KEY`, when only the previous one is set, or when the file is missing or invalid. Without `ROUTER_SYNC_TOKEN`
it SHALL start as before.

#### Scenario: Short sync token

- **WHEN** configuration is loaded with a 31-character `ROUTER_SYNC_TOKEN`
- **THEN** loading fails with an error that contains `ROUTER_SYNC_TOKEN` and not the token
  (`internal/config/router_config_test.go`)

#### Scenario: Unsafe sync tokens

- **WHEN** configuration is loaded with `ROUTER_SYNC_TOKEN` equal to `ADMIN_API_KEY`, and with only
  `ROUTER_SYNC_TOKEN_PREVIOUS`
- **THEN** both fail with an error that names the variable and not the value (`internal/config/router_config_test.go`)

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

The body SHALL be a JSON object with `messages` (an array of objects with a string `role` and a `content` that is a
string or an array of text parts) and optional `requested`, `client`, `session` (each a string or null) and `hints` (an
object or null). Other elements, parts and top-level fields SHALL be ignored; `hints` and `session` SHALL not influence
the decision. A `requested` or `client` with more than 128 characters or with a control character SHALL be refused.

#### Scenario: Gateway-shaped request

- **WHEN** the committed fixture `router/testdata/contract/callout-request.json` (the body the example gateway
  configuration produces) is posted
- **THEN** the response is `200` (`router/service/tests/route.rs`)

#### Scenario: Content parts

- **WHEN** the last user message has `content` `[{"type":"text","text":"refactor this golang
  function"},{"type":"image_url","image_url":{"url":"data:,x"}}]`
- **THEN** the decision uses category `coding` (`router/core/tests/request.rs`)

#### Scenario: Malformed body

- **WHEN** the body is not JSON, is an array, lacks `messages`, has `messages` null or a string, has `client` as a
  number, repeats `client`, nests deeper than 128 levels, or has a `client` or `requested` of 129 characters or with a
  newline
- **THEN** each answers `400 {"error":"bad_request"}` and `pipimink_router_rejected_total{reason="bad_request"}` rises
  (`router/service/tests/route.rs`)

#### Scenario: Longest identity values

- **WHEN** `client` (listed) and `requested` have exactly 128 characters, umlauts included
- **THEN** the answer is `200` and the queued record holds both unchanged (`router/service/tests/records.rs`)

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
client uses `default_profile` when set and otherwise gets `403 {"error":"unknown_client"}`, whatever it requests.
Candidates SHALL be the profile's `models` that the snapshot lists. Every answered `model`, scored or default, SHALL be
one of the profile's `models` **and** listed by the active snapshot.

#### Scenario: Better model outside the allowlist

- **WHEN** client `c1` may use `m-a` and `m-b`, and `m-c` has the highest score for the prompt's category
- **THEN** the answer is `m-a` or `m-b` (`router/core/tests/score.rs`)

#### Scenario: Never outside the allowlist

- **WHEN** 500 decisions run over generated snapshots, including forced default answers
- **THEN** every answered `model` is in the client's profile `models` and in the snapshot's `models`
  (`router/core/tests/score.rs`)

#### Scenario: Unlisted client

- **WHEN** `client` is `nobody` or missing, once with `default_profile` `std` and once without, each with `requested`
  `auto` and with the name of a profile
- **THEN** the answers with `std` come from `std`; the others are `403`, counted as `unknown_client`, and the log does
  not contain `nobody` (`router/service/tests/route.rs`)

### Requirement: No outside call while answering

While it answers, the router SHALL open no network connection and wait for none: no database, no Management, no LLM.

#### Scenario: Management stopped

- **WHEN** Management is stopped after the first snapshot and 1000 decisions are requested, with a stub that counts
  every connection of the router
- **THEN** all answers are `200`, none waits for a connection, and only background fetches and record batches reach the
  counter (`router/service/tests/offline.rs`)

### Requirement: Category detection

The router SHALL map the decision input (text of all `system` messages and of the last `user` message, joined by
newlines, cut to 16384 bytes on a UTF-8 boundary) to one benchmark category or `general`, for German and English: first
to an own category of the operator by its confirmed words (design D5), else with the classifier chosen in milestone M0. A missing or damaged model file SHALL switch it to keywords, never stop it.

#### Scenario: Classification table

- **WHEN** the keyword classifier gets the German and English inputs of design D5
- **THEN** each yields the listed category (`router/core/tests/classify.rs`)

#### Scenario: Own category

- **WHEN** the snapshot holds the categories and terms of the table in `benchmark-v2` design D10 and its inputs are
  classified
- **THEN** each yields the listed category, and the rows without one yield that of the classifier
  (`router/core/tests/classify.rs`)

#### Scenario: Room for a later way of detection

- **WHEN** a category of the snapshot holds an unknown field beside `terms`, and another is an empty object
- **THEN** the snapshot loads and every input of that table yields the same category as without the field
  (`router/core/tests/classify.rs`)

#### Scenario: Only the last user message counts

- **WHEN** an earlier user message asks for a poem and the last one asks to debug a stack trace
- **THEN** the category is `coding` (`router/core/tests/request.rs`)

#### Scenario: Local model unavailable

- **WHEN** the router starts with `ROUTER_CLASSIFIER=auto` and the model file is missing or has another checksum
- **THEN** it starts, logs one line, answers with the keyword category, and
  `pipimink_router_classifier_info{kind="keywords"}` is 1 (`router/service/tests/route.rs`; only when M0 ended with go)

#### Scenario: No variant may ship

- **WHEN** the decision rule gets keywords with 79 % and b1 with 82 %, both with every category and language above 65 %,
  and nothing else; and, separately, b2 with 93 % without the delivery in M0 beside keywords with 79 % (the delivery in
  M0: the owner named place and digest, `router/model.json` pins them, and the files used for the measurement match that
  pin)
- **THEN** both results are "stop and ask", and no variant is named as the choice (`router/eval/tests/report.rs`)

#### Scenario: Ready-made model may win before the CI fetch

- **WHEN** the decision rule gets keywords with 84 % and the floor met, and b2 with 93 % with all of step 2 met: a valid
  pin, local files that match it, and no CI fetch yet
- **THEN** the result is b2 (`router/eval/tests/report.rs`)

#### Scenario: Model check without the model

- **WHEN** the chosen classifier needs model files, fetched or from the sandbox image, and
  `scripts/router-check.sh --eval` runs without them, once plain and once with `--without-model`
- **THEN** the first prints `FAIL`, and the second prints `note: model not checked`
  (`router/eval/tests/report.rs` with a pin of a synthetic file)

#### Scenario: Measured choice

- **WHEN** `router-eval report --final` runs at the commit that `RESULT.md` names
- **THEN** it reproduces `router/eval/RESULT.md` except times and memory: for every measured variant the
  correct-category share overall, per category and per language, the quality lost, the difference to keywords with its
  95 % interval, latency and memory, the variants not measured with their reason, and the decision by the rule of design
  D17 (`router/eval/tests/report.rs` for the rule and the interval, the named command for the numbers)

### Requirement: Evaluation sets

The repository SHALL hold synthetic prompts with expected category in German and English in three separate parts:
training, tuning (at least 10 per label and language) and final test (at least 20 per label and language). The final
test part SHALL not be used for tuning. None SHALL be a real user prompt.

#### Scenario: Sets are balanced and separate

- **WHEN** the set test reads `train.jsonl`, `tune.jsonl` and `prompts.jsonl`
- **THEN** it counts 160 tuning prompts (10 per label and language) and 320 test prompts (20 per label and language),
  none longer than 600 characters, and no normalised text in two files (`router/core/tests/evalset.rs`)

#### Scenario: Test part is frozen

- **WHEN** `router-eval` runs without `--final`, and the report is checked after a test prompt was changed
- **THEN** the first does not open `prompts.jsonl`, and the second fails because its SHA-256 is not the one in
  `RESULT.md` (`router/eval/tests/report.rs`)

### Requirement: Deterministic scoring

The answer SHALL be a pure function of decision input, snapshot and time, by design D6. Evidence level ranks first, then
the benchmark score; among models equal to the best within the interval of D6 speed SHALL decide, then tags, then name;
before tags every model SHALL be out that is clearly worse than any other one left after speed. A candidate without
evidence SHALL never win a scored decision. The `reason` SHALL show level, score, margin, latency and what decided.

#### Scenario: Scoring table

- **WHEN** the cases of design D6 are ranked
- **THEN** each yields the listed winner and `decided` word (`router/core/tests/score.rs`)

#### Scenario: Chain of near-equal scores

- **WHEN** all chains of design D6 are ranked in every input order
- **THEN** the rank is the listed one each time (`router/core/tests/score.rs`)

#### Scenario: Tags never beat a clearly better benchmark

- **WHEN** 500 random snapshots are decided once as they are and once with random tags
- **THEN** in both the winner's score is at most 0.10 below the best one of its level, and no model left after speed is
  clearly better than the winner by step 4 of design D6 (`router/core/tests/score.rs`)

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

### Requirement: Budget and default answers

After parsing, the router SHALL answer within `ROUTER_DECISION_BUDGET` (default `700ms`). When the decision is not
ready, no candidate has evidence, or it fails internally, it SHALL answer `200` with the profile's `default_model`,
reason `default=<cause>` (`budget`, `no_evidence`, `error`) and count the cause. When the snapshot does not list that
model, it SHALL answer `503 {"error":"no_safe_default"}` at once instead.

#### Scenario: Causes

- **WHEN** no candidate has evidence, and the decision step panics
- **THEN** the answers are `200` with the `default_model` and the reasons `default=no_evidence` and `default=error`, and
  the router keeps serving (`router/service/tests/route.rs`; the panic case also with the `dist` profile in CI)

#### Scenario: No safe default

- **WHEN** the snapshot does not list the `default_model`, once with no listed profile model at all, once without
  evidence, once with a blocked decision step (budget `100ms`)
- **THEN** each answers `503 {"error":"no_safe_default"}`, the last within `300ms`, no answer names the model, and the
  counter rises; activating that snapshot wrote one warning with the profile (`router/service/tests/route.rs`)

#### Scenario: Blocked classifier under load

- **WHEN** the classification step is blocked and 1000 requests arrive
- **THEN** at most 32 jobs exist at any time, the others answer `503 {"error":"busy"}`, and after the release jobs whose
  budget has passed return without classifying and new requests get scored answers (`router/service/tests/limits.rs`)

#### Scenario: Budget exhausted

- **WHEN** the decision step is blocked by a test hook and the budget is `100ms`
- **THEN** the answer is `200` with reason `default=budget` after at least `100ms` and at most `300ms`
  (`router/service/tests/route.rs`)

### Requirement: Latency and memory targets

The release build SHALL meet the gates of design D8: the 95th percentile with 20 candidates and prompts up to 16 KiB
below 5 ms with keywords only and below 30 ms with a local model, below 300 ms for a 1 MiB body, and less than 512 MiB
memory at the supported load, or the measured value and the owner's decision about it SHALL be recorded in
`router/eval/RESULT.md`.

#### Scenario: Measured in process

- **WHEN** `router-eval latency` and `router-eval memory` run the M0 rows of design D8 (2000 sequential decisions each
  with 2 KiB and 16 KiB)
- **THEN** p50, p95, maximum and peak memory are printed and compared with the limits (`scripts/router-check.sh --eval`)

#### Scenario: Measured over HTTP

- **WHEN** the M1 rows run against the release build over loopback: 2000 sequential requests each of 2 KiB and 16 KiB,
  200 of 1 MiB, and 10 rounds of 32 parallel bodies of 10 MiB with escaped text in `system` and `user` beside a 16 MiB
  snapshot
- **THEN** the same values are printed and compared, and every parallel answer is `200` or `503 busy`
  (`scripts/router-check.sh --http`)

#### Scenario: Memory with everything at once

- **WHEN** after M3 the release build gets the 32 parallel bodies again while a new 16 MiB snapshot arrives every 5
  seconds, running decisions hold the old one and the record queue is full with a batch waiting for its retry
- **THEN** peak memory is below 512 MiB, every answer is `200` or `503 busy`, and the count of each is printed
  (`scripts/router-check.sh --http`)

### Requirement: Snapshot endpoint

`GET /router/snapshot` of Management SHALL answer the schema 1 document of design D14 with a strong `ETag`, `304` for a
matching `If-None-Match` and `503` when the database fails or the document breaks the limits of D14. It and `POST
/router/decisions` SHALL accept only `Bearer` with `ROUTER_SYNC_TOKEN` or a set `ROUTER_SYNC_TOKEN_PREVIOUS`, compared
as digests in constant time; that token SHALL open no other path.

#### Scenario: Contract file

- **WHEN** the document is built twice from the seeded data of the test
- **THEN** both are byte-equal to `router/testdata/contract/snapshot-v1.json`, which the Rust loader accepts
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

### Requirement: Snapshot refresh

The router SHALL fetch the snapshot at start and every 5 seconds, activate a valid change as a whole, and keep the last
good snapshot when the fetch fails or the document is invalid, does not match its `ETag` or has an unsupported schema.
It SHALL ignore proxy variables of the environment.

#### Scenario: Change arrives

- **WHEN** a client is moved to another profile in the stub Management, which answers each fetch in less than a second
- **THEN** a decision within 15 seconds uses the new profile (`router/service/tests/snapshot_sync.rs`)

#### Scenario: Bad answers

- **WHEN** the stub answers `401`, `500`, a redirect, an invalid document, a document with another `ETag`, a list of 65
  strengths, schema 99, more than 16 MiB, or `304` to a request without `If-None-Match`
- **THEN** decisions go on with the last good snapshot and the matching `pipimink_router_snapshot_fetch_total` result
  rises (`router/service/tests/snapshot_sync.rs`)

#### Scenario: Environment proxy

- **WHEN** the router starts with `HTTP_PROXY` and `HTTPS_PROXY` naming a second stub
- **THEN** the second stub gets no connection (`router/service/tests/snapshot_sync.rs`)

### Requirement: Last good snapshot

The router SHALL keep the last good snapshot in `ROUTER_SNAPSHOT_FILE` as design D14 describes (mode `0600`, atomic,
HMAC) and SHALL start and decide from it without Management; a broken file is ignored. Only an activated `200` and a
`304` for the `ETag` of the active snapshot SHALL confirm it. Without a confirmation for `ROUTER_SNAPSHOT_MAX_AGE` the
router SHALL answer `503 {"error":"no_snapshot"}` and delete the file.

#### Scenario: Start without Management

- **WHEN** the router is stopped, Management is stopped, and the router starts again
- **THEN** `/readyz` is `200` and a decision is answered from the file (`router/service/tests/snapshot_file.rs`)

#### Scenario: Tampered or broken file

- **WHEN** one byte of the file is changed, it is cut, it is a symbolic link, or it was written with another sync token
- **THEN** it is ignored with one log line naming the cause, `/v1/route` answers `503` and a later fetch recovers;
  with the old token in `ROUTER_SYNC_TOKEN_PREVIOUS` the file loads (`router/service/tests/snapshot_file.rs`)

#### Scenario: Too old

- **WHEN** the test clock moves past the maximum age without a confirmation
- **THEN** answers change from `200` to `503`, `/readyz` is `503`, the file is gone, and all three recover after a `304`
  for the active `ETag`; a file that is already too old at start is ignored and gone as well
  (`router/service/tests/snapshot_file.rs`)

#### Scenario: Rejected answers do not confirm

- **WHEN** after a good snapshot the stub answers only `200` with schema 99, then only `200` with an invalid document,
  until the test clock is past the maximum age
- **THEN** every request still carries the `ETag` of the good snapshot, the file keeps its bytes until then, and the
  answer becomes `503 {"error":"no_snapshot"}` (`router/service/tests/snapshot_sync.rs`,
  `router/service/tests/snapshot_file.rs`)

#### Scenario: Directory not writable

- **WHEN** the snapshot directory cannot be written
- **THEN** decisions work and `pipimink_router_snapshot_store_errors_total` rises
  (`router/service/tests/snapshot_file.rs`)

### Requirement: Decision records

The router SHALL send a record of every `200` answer to a gateway request to `POST /router/decisions` in the background,
from a bounded queue, and SHALL never delay, change or fail an answer because of it. Management SHALL check every
record, store valid ones once per `decision_id`, set source `gateway-callout` itself, and answer the accepted and
rejected counts. The endpoint SHALL accept only the sync token, like `GET /router/snapshot`.

#### Scenario: Management down and queue full

- **WHEN** Management is down and 10050 decisions are answered (the batch waiting for its retry counts toward the 10000)
- **THEN** all are `200`, 50 records are counted as `queue_full`, and the others arrive after Management returns
  (`router/service/tests/records.rs`)

#### Scenario: Batch size

- **WHEN** 2000 records with the longest allowed values wait
- **THEN** every batch has at most 500 records and 1000000 bytes, and all records arrive
  (`router/service/tests/records.rs`)

#### Scenario: Records credentials

- **WHEN** `POST /router/decisions` is called with the credentials of scenario "Snapshot credentials"
- **THEN** each answers `401` and nothing is stored (`cmd/server/router_sync_test.go`)

#### Scenario: Heartbeat envelope

- **WHEN** heartbeats arrive with `snapshot` `null`, with an unknown `rejected` reason and with an unknown field, then
  ones with a bad `instance`, a `version` with a space, `counters.served` -1, 501 records and schema 99; then valid ones
  from 33 instances
- **THEN** the first three answer `200` and the store holds only known fields, each of the others `400` and stores
  nothing, and after the 33rd instance the one heard longest ago is gone (`cmd/server/router_sync_test.go`)

#### Scenario: Stored row

- **WHEN** the contract file `router/testdata/contract/decisions-v1.json` is posted
- **THEN** the row holds the value that design D9 names for every column of `routing_decisions`
  (`internal/database/analytics_live_test.go`, PostgreSQL)

#### Scenario: Repeated batch

- **WHEN** the same batch is posted twice
- **THEN** both answers are `200` with the same counts and each decision has one row
  (`internal/database/analytics_live_test.go`, PostgreSQL)

#### Scenario: Bad records

- **WHEN** a batch holds a valid record and ones with a bad UUID, a time 8 days old, a 201-character reason, a reason
  with `…`, and a `source` field `proxy`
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
sends exactly `messages`, `requested`, `client` and `session`, reads `model` from `callout.body.model`, sets
`failureMode.fallback`, a `requestTimeout` above the default budget, `backendAuth`, and keys its cache on
`apiKey.client` and the quoted session header. Its fallback and the models of `router-profiles.example.json` SHALL be
entries of its `llm.models`.

#### Scenario: Example matches the contract

- **WHEN** the contract test parses the example, `router-profiles.example.json`, `SETUP.md` and the request fixture
- **THEN** the field names are equal, every profile model, `default_model` and the fallback is a name in `llm.models`,
  the required keys are present, the timeout is above `700ms`, and `SETUP.md` contains the file verbatim
  (`router/service/tests/gateway_example.rs`)

### Requirement: Locked and permissive dependencies

The router SHALL build only from a committed `Cargo.lock` with dependencies from crates.io under the licences of design
D13, checked against `router/deny.toml` before the first merge into `main` and on every later pull request. Its release
image SHALL be built for amd64 and arm64 and signed like the present image, with an SBOM that names its crates.

#### Scenario: Locked build

- **WHEN** `scripts/router-check.sh` runs
- **THEN** every cargo command that resolves dependencies uses `--locked`, `git diff --exit-code router/Cargo.lock`
  succeeds, `cargo metadata` shows no source other than crates.io, every licence expression is satisfied by the list of
  D13, and the script prints no `FAIL`; a test copy of the metadata with a crate under `GPL-3.0-only` makes the licence
  step print `FAIL`

### Requirement: Proxy mode unchanged

`/chat`, `/v1/chat/completions`, `/v1/models` and the Ollama-compatible endpoints SHALL behave as before; the router
SHALL add no step to them and no setting to an existing instance.

#### Scenario: Existing tests untouched

- **WHEN** the build is complete
- **THEN** `git diff --name-only --diff-filter=MD origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/'` prints
  nothing and `go test -short ./...` passes
