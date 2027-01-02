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
weights `quality` 1, `latency` 0, `cost` 0; fallback = default model.

#### Scenario: Valid example document

- **WHEN** `docs/examples/routing-profiles.example.json` is imported
- **THEN** the import succeeds with 3 profiles, 2 subjects and 2 cost tiers (`internal/routingdoc/document_test.go`)

#### Scenario: Invalid profiles

- **WHEN** the validation table of design D3 is applied (bad name, no models, duplicate model, model with a space,
  default outside models, a profile name as model or fallback, weight 1.5, all weights 0, malformed category override name,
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

- **WHEN** `GET /admin/routing/profiles` is called with a non-admin `ppm_` token, without credentials and with the
  router token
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
- **THEN** each profile has weights 1/0/0, no tags, fallback equal to its default, and each client becomes a client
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

### Requirement: Profiles in the entries document

The entries document of `dev-seed` SHALL carry profiles, clients and cost tiers, with placeholders for models in example
files. Applying it SHALL add or, on request, overwrite them and SHALL never delete one or touch a user subject.

#### Scenario: Placeholders are bound

- **WHEN** a document with two placeholders whose first match is the same model is bound to a catalog, also in another
  order of the catalog
- **THEN** each gets a different model, the same each time, and profiles, overrides and cost tiers name only real models
  (`internal/entries/routing_test.go`)

#### Scenario: Example profiles arrive later

- **WHEN** a development instance starts with no model, and matching models are loaded later
- **THEN** both example profiles, their client and the cost tiers are skipped with `no_model` or `no_profile` at start and
  stored after the reload, without a default profile (`cmd/server/entries_routing_test.go`)

#### Scenario: Default profile arrives later

- **WHEN** a private file has a profile over a placeholder and names it as the default profile, the start finds no
  match, and a matching model is loaded later
- **THEN** at start the profile is skipped with `no_model` and the default with `no_profile`, both without the profile's
  name in the log, and all other entries are added; after the reload both are stored
  (`cmd/server/entries_routing_test.go`)

#### Scenario: Example profiles stay as a person left them

- **WHEN** an example profile was edited, the example client deleted and the seed runs again
- **THEN** the profile is unchanged and the client is absent; with `--again` the client returns and the profile is still
  unchanged (`cmd/server/entries_routing_live_test.go`)

#### Scenario: Add and overwrite

- **WHEN** a store with profiles `a` and `b`, a client, a user subject and a default profile gets a document with other
  values for `a` and the client, a new profile `c` and no default, first with `mode=add`, then with `mode=overwrite`
- **THEN** the first adds only `c`, the second also replaces `a` and the client, and after both `b`, the user subject and
  the default profile are unchanged (`cmd/server/entries_routing_test.go`)

#### Scenario: Move without user subjects

- **WHEN** an instance with profiles, clients, tiers, a default profile and a user subject is exported with
  `GET /admin/entries/export` and imported into an empty second one
- **THEN** the export of the second equals the first, and neither export has the user subject or `routing_models`
  (`cmd/server/entries_routing_live_test.go`)

#### Scenario: Refused as a whole

- **WHEN** a document has a new task and a user subject, or a new task and profiles that the target's state makes invalid
- **THEN** the answer is `400` and neither the task nor a profile is stored (`cmd/server/entries_routing_test.go`)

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

The subject SHALL be that of `user` (when non-empty and a user subject exists), else of `client`. Without a subject and
a default profile a gateway request (`403`) or preview SHALL be rejected as `unknown_client` whatever it requests; only
mode `proxy` takes the profile in `requested` directly. A requested profile SHALL be used, or, when the subject's
allowed profiles lack it, the subject's default, counted in `pipimink_router_not_allowed_total`; otherwise the
subject's, else the global default.

#### Scenario: Resolution table

- **WHEN** the table test of design D6 resolves its cases (requested profile, requested non-profile `gpt-x`, allowed
  list hit and miss, user subject over client subject, unknown user, no subject with and without default, each with a
  profile and a non-profile name)
- **THEN** each yields the listed profile or rejection (`router/core/tests/resolve.rs`)

#### Scenario: Requested profile not allowed

- **WHEN** client `c1` may use only `auto` (its default) and posts `requested` `auto-premium` to `POST /v1/route`
- **THEN** the answer is `200` with a candidate or the default model of `auto`, never a model only `auto-premium`
  allows, the row has profile `auto` and requested name `auto-premium`, `pipimink_router_not_allowed_total` rises by
  one and `pipimink_router_rejected_total` is unchanged (`router/service/tests/profiles.rs`)

#### Scenario: Restricted client deleted

- **WHEN** there is no default profile, client `c1` with allowed `auto` is deleted, and `c1` then requests
  `auto-premium`
- **THEN** the answer is `403 {"error":"unknown_client"}`, as for `auto` (`router/service/tests/profiles.rs`)

### Requirement: Weighted scoring

Candidates SHALL rank by P1's evidence level first, whatever tags and weights say, then by the score `wq·B + wl·L +
wc·C` of design D7 with weights normalised to sum 1 and `C = (5 − tier)/4`, or 0.5 without a tier. Among candidates
equal to the best remaining one by D7, speed SHALL decide, then the cost tier, the profile's tags, P1's tags and the
name. Before tags, under any weights, every model SHALL be out whose benchmark is clearly worse than that of any other
one left.

#### Scenario: Default weights

- **WHEN** the effective weights of a profile with default weights are read for quality, latency and cost
- **THEN** they are 1, 0 and 0 (`router/core/tests/score.rs`)

#### Scenario: P1 equivalence

- **WHEN** 500 generated snapshots without cost tiers are ranked once by P1's rule and once with default weights and no
  profile tags
- **THEN** every rank list is the same (`router/core/tests/score.rs`)

#### Scenario: Cost after speed

- **WHEN** with default weights `m-a` (tier 4, 1000 ms) has 0.80 and `m-b` (tier 1, 1100 ms) 0.77, margins 0.04, and then
  `m-b` needs 2000 ms
- **THEN** the answers are `m-b` with `decided=cost` and `m-a` with `decided=latency` (`router/core/tests/score.rs`)

#### Scenario: Cost weight decides

- **WHEN** profile `auto-cheap` has weights quality 0.2, latency 0, cost 0.8, and `m-a` (tier 5) has better benchmarks
  than `m-b` (tier 1), both measured for the category
- **THEN** the answer is `m-b` with `decided=cost` (`router/core/tests/score.rs`)

#### Scenario: Tags under own weights

- **WHEN** the example of design D7 is decided, then P1's fourth chain with equal cost tiers and the weights 1 / 0 / 0
  and 1 / 0.3 / 0, each with the strength once as P1 tag and once as profile tag, and 500 random snapshots with random
  weights are decided with and without tags
- **THEN** the first two give `m-a` with `decided=benchmark`, and never is a model left after speed and cost clearly
  better in its benchmark than the winner by P1's rule (`router/core/tests/score.rs`)

#### Scenario: Unknown latency never helps

- **WHEN** with weights quality 0, latency 1, cost 0 `m-a` has 3000 ms, `m-b` 1000 ms and `m-c` no known latency
- **THEN** `m-b` wins and `m-c` gets the latency part 0 (`router/core/tests/score.rs`)

#### Scenario: Evidence before cost

- **WHEN** the same profile decides and `m-b` has no benchmark result at all
- **THEN** the answer is `m-a` with `decided=evidence` (`router/core/tests/score.rs`)

#### Scenario: Quality weight zero

- **WHEN** a profile has weights quality 0, latency 0, cost 1, `m-a` (tier 5) and `m-b` (tier 1) are measured for the
  category and `m-0` (tier 1) has no result
- **THEN** the answer is `m-b`, and with `m-b` removed it is `m-a`, never `m-0` (`router/core/tests/score.rs`)

### Requirement: Candidate rules

Candidates SHALL be the available models among the profile's `models` (for a gateway request only those marked
`callout`), restricted to the override models when `category_overrides` has the classified category. This restriction
SHALL hold also when none of them is available or measured; the default model then answers. A profile tag in a model's
lower-cased strengths SHALL only break a tie that benchmark, speed and cost leave. A model outside `models`
SHALL never be a candidate.

#### Scenario: Tags on both paths

- **WHEN** profile `auto-coding` lists `m-a`, `m-g` (both gateway source) and `m-d` (direct source) with tag `code`, all
  measured for the category with equal scores, latency and tiers, `m-g` and `m-d` have strength `code-generation`, `m-a`
  has none, and a gateway provider is enabled
- **THEN** a gateway request gets `m-g` with `decided=profile_tags`, and the proxy gets `m-g` or `m-d`, never `m-a`
  (`router/core/tests/candidates.rs`)

#### Scenario: Benchmark before profile tags

- **WHEN** in the same profile `m-a` has 0.9 and `m-g` and `m-d` 0.7, margins 0.04
- **THEN** both paths with `m-a` available get `m-a` with `decided=benchmark` (`router/core/tests/candidates.rs`)

#### Scenario: Override for an own category

- **WHEN** the override for the own category `tax-letters` names `m-b`, a prompt matches its terms, and then the category
  is deleted
- **THEN** the answer is `m-b`, and afterwards all candidates compete; a `PUT` of a profile with that override is then
  `400 invalid_profile` (`router/core/tests/candidates.rs`, `cmd/server/routing_handlers_test.go`)

#### Scenario: Evidence before tags

- **WHEN** the profile has tag `code`, `m-a` is measured for `coding` without that strength, and `m-b` has the strength
  but only results in four other categories
- **THEN** the answer is `m-a` with `decided=evidence`; with an override for `coding` that names only `m-b` it is `m-b`
  (`router/core/tests/candidates.rs`)

#### Scenario: Evidence inside an override

- **WHEN** the override for `coding` names `m-b` (measured) and `m-c` (no result, strength `code-generation`), and `m-a`
  outside the override has the best benchmarks
- **THEN** the answer is `m-b` (`router/core/tests/candidates.rs`)

#### Scenario: Tags never add a model

- **WHEN** available model `m-x` has strength `code-generation` and is not in the profile's `models`
- **THEN** `m-x` is no candidate on either path (`router/core/tests/candidates.rs`)

#### Scenario: No tag match

- **WHEN** no model of the profile has a strength matching its tags
- **THEN** the order is the same as without tags (`router/core/tests/candidates.rs`)

#### Scenario: Category pin

- **WHEN** the override for `coding` lists `m-b` (measured), and a coding prompt is decided
- **THEN** the answer is `m-b`; for a `factual-qa` prompt all candidates compete (`router/core/tests/candidates.rs`)

#### Scenario: Pin unavailable

- **WHEN** the override's only model is removed upstream
- **THEN** the answer is the `default_model` with reason `default=no_evidence` (`router/core/tests/candidates.rs`)

### Requirement: Internal modes of the decision endpoint

`POST /v1/route` SHALL read the body field `mode` (`proxy` or `preview`; another value or none → `400`) only for a
caller with `ROUTER_SYNC_TOKEN`. Mode `proxy` SHALL use the profile that `requested` names, without a client, and admit
candidates from any source; mode `preview` SHALL add the
`detail` object of design D7a. Neither SHALL create a decision record or change a decision metric.

#### Scenario: Modes need the sync token

- **WHEN** the same body with `mode` `preview` is posted with `ROUTER_TOKEN` and with the sync token, and `mode` `x`
  and no `mode` with the sync token
- **THEN** the first answer has no `detail`, the second has it, the others are `400`
  (`router/service/tests/profiles.rs`)

#### Scenario: Proxy without a default profile

- **WHEN** there is no default profile and a body without `client` and with `requested` `auto-coding` is posted once in
  mode `proxy` and once with `ROUTER_TOKEN`
- **THEN** the first is decided with `auto-coding`, the second is `403 {"error":"unknown_client"}`
  (`router/service/tests/profiles.rs`)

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
  each candidate with `evidence`, `score`, `benchmark`, `margin`, `tags`, `latency`, `cost`, `results`, `lastRunAt`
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
with one callout entry per selected profile as design D9 defines: always `backendAuth` and a `requestTimeout` above
`ROUTER_DECISION_BUDGET`, `failureMode.fallback` unless `fallback=false`, and, unless the cache is off, a cache key that
separates clients (and users when `user=true`). Invalid parameters SHALL answer `400` naming the parameter.

#### Scenario: Matches the P1 example

- **WHEN** the generator runs with default parameters for profile `auto` (default `backend/safe-default`)
- **THEN** the parsed `llm.virtualModels` of its YAML equals the parsed `llm.virtualModels` of
  `docs/examples/agentgateway-callout.yaml`, and every model the example profile and its fallback name is an entry of
  the example's `llm.models` (`internal/routingdoc/snippet_test.go`)

#### Scenario: Options

- **WHEN** it runs for a profile with `reasoning_effort` `high`, with `user=true`, with `cacheTtl=0`, with
  `fallback=false` and with a model name containing `:`
- **THEN** the entry has the `reasoning_effort` transformation; with `user=true` the guarded `user` body field and the
  cache key `apiKey.client`, `apiKey.user`, session header in this order; with `cacheTtl=0` no `cache` block;
  with `fallback=false` no `failureMode` block; the single-quoted model name; and each YAML parses with
  `go.yaml.in/yaml/v3`

#### Scenario: Invalid parameters

- **WHEN** it runs with `profile=nope`, `host=ftp://x`, `host=http://a b`, `timeout=500ms` (budget `700ms`),
  `timeout=11s`, `cacheTtl=25h`, `fallback=x` or `sessionHeader=X_Bad`
- **THEN** each answers `400` with `{"error":"invalid_parameter","parameter":<name>}`

#### Scenario: Catalog warning

- **WHEN** the gateway catalog is known and a profile's fallback model is not in it
- **THEN** `warnings` contains `{"kind":"fallback_not_in_catalog","profile":<p>,"model":<m>}`

#### Scenario: Fallback outside a caller's allowlist

- **WHEN** profile `auto` lists `m-a`, `m-b` with fallback `m-p`, profile `auto-premium` lists `m-p`, and client `c1`
  may use only `auto`
- **THEN** `warnings` contains `{"kind":"fallback_not_allowed","profile":"auto","model":"m-p","subject":"client:c1"}`
  (`internal/routingdoc/snippet_test.go`)

#### Scenario: Fallback reachable by a denied caller

- **WHEN** in the same document the fallback of `auto-premium` is `m-p`, which client `c1` may not use and whose profile
  `c1` may not use either
- **THEN** `warnings` contains `{"kind":"fallback_reachable_by_denied","profile":"auto-premium","model":"m-p",
  "subjects":1}`; with `fallback=false` no `fallback_` warning is listed (`internal/routingdoc/snippet_test.go`)

### Requirement: Proxy mode uses profiles

With `ROUTER_URL` set, a chat request whose `model` is a profile name, or an auto-routed one while a default profile is
set, SHALL be decided by the router in mode `proxy` and recorded as a `proxy` row. When the router fails or answers a
model outside the profile, the profile's `default_model` SHALL be used if available, else the answer SHALL be `503`.
Otherwise the existing selector SHALL run unchanged. With `ROUTER_URL`, `GET /v1/models` SHALL also list profile names.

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
  `pipimink_router_proxy_fallback_total` rises by one each; with the `default_model` disabled each answers `503` and no
  model gets the request (`cmd/server/proxy_profiles_test.go`)

### Requirement: Changes take effect without a restart

A successful write SHALL be used by every running router within 15 seconds while no fetch fails or takes over 5 seconds
(`router-decision-api` D14), and by the lists and the proxy of other Management instances within 30 seconds. Writes
SHALL be serialised across instances, so no write is lost. A write whose snapshot would pass 16 MiB SHALL be refused.

#### Scenario: Change reaches the router

- **WHEN** the snapshot source changes client `c1`'s default profile
- **THEN** a decision for `c1` within 15 seconds uses the new profile (`router/service/tests/profiles.rs`)

#### Scenario: Snapshot follows a write

- **WHEN** an admin puts a profile and `GET /router/snapshot` is read more than 5 seconds later
- **THEN** it has a new `ETag` and the profile (`cmd/server/routing_handlers_test.go`)

#### Scenario: Snapshot too large

- **WHEN** an import is valid on its own, but its snapshot with the stored models has more than 16 MiB
- **THEN** the answer is `400 {"error":"snapshot_too_large"}`, the store is unchanged and the served snapshot keeps its
  `ETag` (`cmd/server/routing_handlers_test.go`)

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
