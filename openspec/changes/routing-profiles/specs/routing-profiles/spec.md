# Spec Delta: routing-profiles

## Purpose

Defines routing profiles: what a profile, a subject and a model cost tier are, how admins manage them, how a decision
finds its profile and candidates and scores them, how operators preview decisions and generate gateway configuration,
and how proxy mode uses the same profiles.

## ADDED Requirements

### Requirement: Profile definition

A profile SHALL have a name matching `^[a-z0-9][a-z0-9_-]{0,63}$`, 1 to 200 unique `models` matching the model name
pattern of `gateway-catalog`, a `default_model` among them, and optional `description` (≤ 200 characters), `tags`
(≤ 20), `fallback_model`, `reasoning_effort`, `weights` and `category_overrides`, validated as design D3 lists. Defaults:
weights `quality` 0.9, `latency` 0.1, `cost` 0; fallback = default model.

#### Scenario: Valid example document

- **WHEN** `docs/examples/routing-profiles.example.json` is imported
- **THEN** the import succeeds with 3 profiles, 2 subjects and 2 cost tiers (`internal/routingdoc/document_test.go`)

#### Scenario: Invalid profiles

- **WHEN** the validation table of design D3 is applied (bad name, no models, duplicate model, model with a space,
  default outside models, a profile name as model or fallback, weight 1.5, all weights 0, unknown category override,
  override model outside models, 21 tags, `reasoning_effort` `max`, unknown field)
- **THEN** each answers `400` with `{"error":"invalid_profile","field":<path>,"message":<text>}` and the listed field
  path (`internal/routingdoc/profile_test.go`, `cmd/server/routing_handlers_test.go`)

### Requirement: Profile API

Admins SHALL list, read, create or replace (`PUT`, `201` new, `200` replaced) and delete profiles under
`/admin/routing/profiles`; a missing profile SHALL answer `404 {"error":"not_found"}`; deleting a profile still
referenced as the default or by a subject SHALL answer `409 {"error":"in_use","references":[...]}`; the last profile
MAY be deleted. Non-admin callers and the router token SHALL get `401` or `403`; a `PUT` or `POST` without
`Content-Type: application/json` SHALL get `415`.

#### Scenario: Create, replace, delete

- **WHEN** an admin puts profile `auto`, puts it again with another description, reads it, then deletes it
- **THEN** the answers are `201`, `200`, `200` with the new description and `updated_at`, and `204`, and the profile
  list is then empty (`cmd/server/routing_handlers_test.go`)

#### Scenario: Delete in use

- **WHEN** an admin deletes profile `auto` while client `chat-ui` has it as default profile
- **THEN** the answer is `409` with `references` `[{"kind":"subject","subject_kind":"client","name":"chat-ui"}]` and the
  profile still exists

#### Scenario: Not admin

- **WHEN** `GET /admin/routing/profiles` is called with a non-admin `ppm_` token, without credentials and with the router
  token
- **THEN** none answers `200`

#### Scenario: Wrong content type

- **WHEN** an admin puts a valid profile with `Content-Type: text/plain`
- **THEN** the answer is `415 {"error":"unsupported_media_type"}` and nothing is stored

### Requirement: Default profile

`PUT /admin/routing/default-profile` with `{"name":"<profile>"}` SHALL make that profile the only default, and with
`{"name":""}` SHALL clear it; an unknown name SHALL answer `400`. `GET /admin/routing/profiles` SHALL report it as
`default_profile`.

#### Scenario: Switch default

- **WHEN** an admin sets the default to `auto`, then to `auto-coding`, then clears it
- **THEN** the list reports `auto`, `auto-coding`, then `""`, and at no time do two profiles have `is_default` true
  (`internal/database/routing_store_live_test.go`)

### Requirement: Subjects

A subject SHALL have `kind` `client` or `user`, a `name` of 1 to 128 characters without control characters, an
existing `default_profile` and optional `allowed_profiles` (existing profiles; when non-empty it SHALL contain the
default). Admins SHALL list (`GET`, optional `kind` filter), put (`PUT /admin/routing/subjects`) and delete
(`DELETE /admin/routing/subjects?kind=&name=`) subjects.

#### Scenario: Subject lifecycle

- **WHEN** an admin puts client `chat-ui` with default `auto` and allowed `auto`, `auto-coding`, lists clients, then
  deletes it
- **THEN** the answers are `201`, `200` with that subject, and `204` (`cmd/server/routing_handlers_test.go`)

#### Scenario: Invalid subjects

- **WHEN** an admin puts a subject of kind `team`, an empty name, a name with a newline, an unknown default profile, or
  allowed profiles without the default
- **THEN** each answers `400` with `{"error":"invalid_subject","field":<path>}`

### Requirement: Model cost tiers

`GET /admin/routing/model-costs` SHALL return `{"costs":{<model>:<tier>}}` and `PUT` SHALL replace all tiers; a tier
SHALL be an integer 1 (cheapest) to 5, a key SHALL match the model name pattern, at most 2000 entries. Tiers SHALL be
keyed by model name and kept when a model is deleted.

#### Scenario: Replace tiers

- **WHEN** an admin puts `{"costs":{"backend/model-a":1,"backend/model-b":5}}`, then `{"costs":{"backend/model-a":2}}`
- **THEN** a read returns only `backend/model-a` with tier 2 (`cmd/server/routing_handlers_test.go`)

#### Scenario: Invalid tiers

- **WHEN** an admin puts tier 0, tier 6, tier 2.5 or a key `a b`
- **THEN** each answers `400 {"error":"invalid_costs"}` and the stored tiers are unchanged

### Requirement: Import and export

`GET /admin/routing/export` SHALL return a version 2 document (profiles, default profile, subjects, cost tiers).
`POST /admin/routing/import?mode=replace|merge` (default `replace`) SHALL accept version 1 (the P1 file) and version 2,
validate the resulting state as a whole and apply it in one transaction, or change nothing and answer `400`.

#### Scenario: Round trip

- **WHEN** an admin exports, imports the export with `mode=replace` into an empty store, and exports again
- **THEN** both exports are equal except `updated_at` values (`internal/database/routing_store_live_test.go`)

#### Scenario: Version 1 import

- **WHEN** `router-profiles.example.json` from P1 is imported
- **THEN** each profile has weights 0.9/0.1/0, no tags, fallback equal to its default, and each client becomes a client
  subject without allowed profiles (`internal/routingdoc/document_test.go`)

#### Scenario: Former P1 files

- **WHEN** each file that P1's `internal/config/router_profiles_test.go` loads successfully, and a version 1 file at
  the P1 count limits that stays within 4 MiB, is imported
- **THEN** each import succeeds (`internal/routingdoc/document_test.go`)

#### Scenario: Import at the size limit over HTTP

- **WHEN** a valid version 1 document and a valid version 2 document of exactly 4194304 bytes are sent to the import
  endpoint, and a body of 4194305 bytes is sent
- **THEN** both documents are imported and round-trip unchanged through export, and the oversized body gets `413`
  `{"error":"too_large"}` (`cmd/server/routing_profiles_handlers_test.go`)

#### Scenario: Atomic failure

- **WHEN** a merge import names a subject whose default profile exists neither in the store nor in the document
- **THEN** the answer is `400` with the field path and the store is unchanged

### Requirement: Seed from the profiles file

At start, when the store has no profile and the profiles file exists, the service SHALL import it with `replace` and
log the counts; when the store has profiles, it SHALL ignore the file and log that it did. An invalid file SHALL fail
the start.

#### Scenario: Seed once

- **WHEN** the server starts twice with an empty store and the example file, changing a profile through the API between
  the starts
- **THEN** the first start seeds 3 profiles, the second keeps the changed profile and logs that the file was ignored
  (`cmd/server/routing_seed_test.go`)

### Requirement: Profile resolution

For a decision the service SHALL take the subject of `user` (when non-empty and a user subject exists) else of `client`;
if `requested` names a profile it SHALL use it, unless the subject lists allowed profiles without it: then it SHALL
decide with the subject's default profile, answer `200` and count `pipimink_router_not_allowed_total`. Otherwise it
SHALL use the subject's default, else the global default, else answer `403 unknown_client`.

#### Scenario: Resolution table

- **WHEN** the table test of design D6 resolves its cases (requested profile, requested non-profile `gpt-x`, allowed
  list hit and miss, user subject over client subject, unknown user, no subject with and without default)
- **THEN** each yields the listed profile or rejection (`router/core/tests/resolve.rs`)

#### Scenario: Requested profile not allowed

- **WHEN** client `c1` may use only `auto` (its default) and posts `requested` `auto-premium` to `POST /v1/route`
- **THEN** the answer is `200` with a candidate or the default model of `auto`, never a model only `auto-premium`
  allows, the row has profile `auto` and requested name `auto-premium`, `pipimink_router_not_allowed_total` rises by
  one and `pipimink_router_rejected_total` is unchanged (`router/service/tests/profiles.rs`)

### Requirement: Weighted scoring

Candidates SHALL rank by P1's evidence level first, whatever the weights, then by the score `wq·Q + wl·L + wc·C` with
weights normalised to sum 1, `Q = (2·B + T)/3` and `B`, `T`, `L` as P1 defines them, and `C = (5 − tier)/4`, or 0.5
without a tier. With the default weights the score SHALL equal P1's score
for every input.

#### Scenario: P1 equivalence

- **WHEN** 500 generated snapshots are scored once with P1's formula and once with default weights
- **THEN** every score differs by less than 1e-9 and every winner is the same (`router/core/tests/score.rs`)

#### Scenario: Cost weight decides

- **WHEN** profile `auto-cheap` has weights quality 0.2, latency 0, cost 0.8, and `m-a` (tier 5) has better benchmarks
  than `m-b` (tier 1), both measured for the category
- **THEN** the answer is `m-b` with `decided=cost` (`router/core/tests/score.rs`)

#### Scenario: Evidence before cost

- **WHEN** the same profile decides and `m-b` has no benchmark result at all
- **THEN** the answer is `m-a` with `decided=evidence` (`router/core/tests/score.rs`)

### Requirement: Candidate rules

Candidates SHALL be the available models among the profile's `models` (for `POST /v1/route` with an enabled gateway
provider only those of its source), narrowed to those whose lower-cased strengths contain a tag when `tags` are set,
then to the override models of the classified category when `category_overrides` has it. A narrowing that leaves none
SHALL be skipped. A model outside `models` SHALL never be a candidate.

#### Scenario: Tags narrow on both paths

- **WHEN** profile `auto-coding` lists `m-a`, `m-g` (both gateway source) and `m-d` (direct source) with tag `code`,
  `m-g` and `m-d` have strength `code-generation`, `m-a` has none, and a gateway provider is enabled
- **THEN** callout candidates are `m-g` and proxy candidates are `m-d`, `m-g` (`router/core/tests/candidates.rs`)

#### Scenario: Tags never add a model

- **WHEN** available model `m-x` has strength `code-generation` and is not in the profile's `models`
- **THEN** `m-x` is no candidate on either path

#### Scenario: No tag match

- **WHEN** no model of the profile has a strength matching its tags
- **THEN** all available models of the profile compete

#### Scenario: Category pin

- **WHEN** the override for `coding` lists `m-b`, and a coding prompt is decided
- **THEN** the answer is `m-b`; for a `factual-qa` prompt all candidates compete

#### Scenario: Pin unavailable

- **WHEN** the override's only model is removed upstream
- **THEN** all candidates compete as without the override (`router/core/tests/candidates.rs`)

### Requirement: Internal modes of the decision endpoint

`POST /v1/route` SHALL read the body field `mode` (`proxy` or `preview`, else `400`) only for a caller with
`ROUTER_SYNC_TOKEN`. Mode `proxy` SHALL admit candidates from any source; mode `preview` SHALL add the `detail` object
of design D7a. Neither SHALL create a decision record or change a decision metric.

#### Scenario: Modes need the sync token

- **WHEN** the same body with `mode` `preview` is posted with `ROUTER_TOKEN` and with the sync token, and `mode` `x`
  with the sync token
- **THEN** the first answer has no `detail`, the second has it, the third is `400` (`router/service/tests/profiles.rs`)

#### Scenario: No trace of a mode

- **WHEN** ten requests in each mode are answered
- **THEN** the next batch holds no record of them and the decision counters are unchanged
  (`router/service/tests/profiles.rs`)

#### Scenario: Same decision on both paths

- **WHEN** the same `messages` (a system message, an earlier user message about poetry, a last user message asking to
  debug a stack trace) are sent for profile `auto` by the gateway and in mode `proxy`, every candidate being a gateway
  model
- **THEN** both answers have the same `model` and `reason` (`router/service/tests/profiles.rs`)

### Requirement: Decision preview

`POST /admin/routing/preview` (admin) with `prompt` (1 to 16384 bytes) and optional `system`, `requested`, `client`,
`user` SHALL answer `200` with the resolved profile, how it was resolved, the category, the outcome (`scored`,
`default`, `rejected`), the model and every candidate's evidence and score parts as the router computes them,
without an LLM call, a decision log row or a metric change. Without a reachable router it SHALL answer `503`.

#### Scenario: Preview a coding prompt

- **WHEN** an admin previews "Refactor this golang function" for client `chat-ui` with default profile `auto`
- **THEN** the answer names profile `auto`, `resolvedBy` `subject:client`, category `coding`, outcome `scored` and lists
  each candidate with `evidence`, `score`, `quality`, `benchmark`, `tags`, `latency`, `cost`, `results`, `lastRunAt`
  (`cmd/server/routing_handlers_test.go`, stub router)

#### Scenario: Preview has no side effects

- **WHEN** a preview runs
- **THEN** the selection provider stub gets no request and no decision row is written
  (`cmd/server/routing_handlers_test.go`)

#### Scenario: Preview without a router

- **WHEN** `ROUTER_URL` is empty, and when it names a closed port
- **THEN** the answers are `503 {"error":"router_not_configured"}` and `503 {"error":"router_unavailable"}`
  (`cmd/server/routing_handlers_test.go`)

#### Scenario: Preview rejection

- **WHEN** an admin previews for client `nobody` with no default profile
- **THEN** the answer is `200` with outcome `rejected` and `rejection` `unknown_client`

### Requirement: Gateway snippet generator

`GET /admin/routing/gateway-snippet` (admin) SHALL answer `{"agentgateway":"v1.8.1","yaml":<text>,"warnings":[...]}`
with one callout entry per selected profile in the format of design D9, always with `failureMode.fallback`,
`backendAuth`, a `requestTimeout` above `ROUTER_DECISION_BUDGET` and, unless the cache is off, a cache key of
`apiKey.client`, `apiKey.user` when `user=true`, and the quoted session header. Invalid parameters SHALL answer `400`
naming the parameter.

#### Scenario: Matches the P1 example

- **WHEN** the generator runs with default parameters for profile `auto` (default `backend/safe-default`)
- **THEN** its YAML from `llm:` on equals the `llm:` line plus the `virtualModels` block of
  `docs/examples/agentgateway-callout.yaml` byte for byte (`internal/routingdoc/snippet_test.go`)

#### Scenario: Options

- **WHEN** it runs for a profile with `reasoning_effort` `high`, with `user=true`, with `cacheTtl=0` and with a model
  name containing `:`
- **THEN** the entry has the `reasoning_effort` transformation; with `user=true` the guarded `user` body field and the
  cache key `apiKey.client`, `apiKey.user`, session header in this order; with `cacheTtl=0` no `cache` block; the
  single-quoted model name; and each YAML parses with `gopkg.in/yaml.v3`

#### Scenario: Invalid parameters

- **WHEN** it runs with `profile=nope`, `host=ftp://x`, `host=http://a b`, `timeout=500ms` (budget `700ms`),
  `timeout=11s`, `cacheTtl=25h` or `sessionHeader=X_Bad`
- **THEN** each answers `400` with `{"error":"invalid_parameter","parameter":<name>}`

#### Scenario: Catalog warning

- **WHEN** the gateway catalog is known and a profile's fallback model is not in it
- **THEN** `warnings` contains `{"kind":"fallback_not_in_catalog","profile":<p>,"model":<m>}`

#### Scenario: Fallback outside a caller's allowlist

- **WHEN** profile `auto` lists `m-a`, `m-b` with fallback `m-p`, profile `auto-premium` lists `m-p`, and client `c1`
  may use only `auto`
- **THEN** `warnings` contains `{"kind":"fallback_not_allowed","profile":"auto","model":"m-p","subject":"client:c1"}`
  (`internal/routingdoc/snippet_test.go`)

### Requirement: Proxy mode uses profiles

With `ROUTER_URL` set, a chat request whose `model` is a profile name, or an auto-routed one while a default profile is
set, SHALL be decided by the router in mode `proxy` with that profile and recorded as a `proxy` row. When the router
fails or answers a model outside the profile, the profile's `default_model` SHALL be used. In every other case the
existing selector SHALL run unchanged. With `ROUTER_URL` set, `GET /v1/models` SHALL also list profile names.

#### Scenario: Profile as model name

- **WHEN** a client posts `model` `auto-coding` with a coding prompt to `/v1/chat/completions`
- **THEN** the request is forwarded to the model the stub router answers, the LLM selector is not called, and the
  decision row has source `proxy` and profile `auto-coding` (`cmd/server/proxy_profiles_test.go`)

#### Scenario: No profiles

- **WHEN** no profile exists
- **THEN** existing proxy tests pass unchanged and `GET /v1/models` lists no profile name

#### Scenario: No router

- **WHEN** profiles and a default profile exist and `ROUTER_URL` is empty
- **THEN** `/chat` uses the LLM selector as before and `GET /v1/models` lists no profile name
  (`cmd/server/proxy_profiles_test.go`)

#### Scenario: Router fails

- **WHEN** the stub router refuses the connection, answers `503`, answers after the timeout, or answers a model outside
  the profile
- **THEN** each request is forwarded to the profile's `default_model`, the LLM selector is not called and
  `pipimink_router_proxy_fallback_total` rises by one each (`cmd/server/proxy_profiles_test.go`)

### Requirement: Changes take effect without a restart

A successful write SHALL be used by every running router within 10 seconds and by the lists and the proxy of other
Management instances within 30 seconds. Writes SHALL be serialised across instances, so no write is lost.

#### Scenario: Change reaches the router

- **WHEN** the snapshot source changes client `c1`'s default profile
- **THEN** a decision for `c1` at most 10 seconds later uses the new profile (`router/service/tests/profiles.rs`)

#### Scenario: Snapshot follows a write

- **WHEN** an admin puts a profile and `GET /router/snapshot` is read more than 5 seconds later
- **THEN** it has a new `ETag` and the profile (`cmd/server/routing_handlers_test.go`)

#### Scenario: Concurrent writes

- **WHEN** two store connections put profiles `p1` and `p2` at the same time on a store holding `auto`
- **THEN** afterwards the store holds `auto`, `p1` and `p2` (`internal/database/routing_store_live_test.go`)

### Requirement: Audit of routing changes

Every successful profile, default, subject, cost or import write SHALL add one audit log entry with the actor, an
action `routing.<object>.<verb>` and the target name, and never a prompt.

#### Scenario: Audit entry

- **WHEN** an admin with the `X-API-Key` puts profile `auto`
- **THEN** one audit entry has actor `admin:api-key`, action `routing.profile.put`, target `auto`
  (`cmd/server/routing_handlers_test.go`)
