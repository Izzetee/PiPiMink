# Spec Delta: gateway-catalog

## Purpose

Defines how PiPiMink takes its model catalog from an AI gateway's `/v1/models`: which provider is the gateway, how the
list is fetched, classified and synced into the model registry, what happens to models the gateway stops listing, how
the state is reported and which calls go through the gateway.

## ADDED Requirements

### Requirement: Gateway provider type

`providers.json` and the provider API SHALL accept `type` `agentgateway`. At most one enabled provider SHALL have this
type, it SHALL have no `models` and no `model_configs`, and its `base_url` SHALL be an `http` or `https` URL without
query. A violation SHALL fail start-up with an error naming the provider, and SHALL answer `400` on `POST /providers`,
`PUT /providers/{name}` and `PATCH /providers/{name}/enable` without changing the providers file.

#### Scenario: Valid example

- **WHEN** `docs/examples/providers.agentgateway.json` is loaded as the providers file
- **THEN** loading succeeds and the provider has type `agentgateway` (`internal/config/gateway_config_test.go`)

#### Scenario: Invalid gateway providers

- **WHEN** a table test loads providers with two enabled `agentgateway` entries, with an `agentgateway` entry that has
  `models`, with one that has `model_configs`, and with one whose `base_url` is `ftp://x` or has a query
- **THEN** each fails with an error that names the provider (`internal/config/gateway_config_test.go`)

#### Scenario: Second gateway through the API

- **WHEN** an admin posts a second enabled `agentgateway` provider, or enables a disabled second one
- **THEN** the response is `400` and the providers file is byte-identical (`cmd/server/gateway_catalog_test.go`)

### Requirement: Catalog fetch and classification

A refresh SHALL `GET <base_url>/v1/models` with `Authorization: Bearer <key>` when the provider has a key, read at most
4 MiB and 5000 entries, and classify each `data[].id`: matching `^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,199}$` after removing
`*` and containing `*` → not discoverable; not matching it → invalid (counted, never stored or logged); listed in
`GATEWAY_CATALOG_EXCLUDE` → excluded; otherwise concrete. Duplicates SHALL count once.

#### Scenario: Classification fixture

- **WHEN** the stub gateway serves `cmd/server/testdata/gateway/v1-models.json` with ids `backend/model-a`,
  `backend/model-b`, `backend/model-a`, `provider/*`, `auto`, `bad name` and `x"y` and one element without `id`
- **THEN** concrete is `backend/model-a`, `backend/model-b`; not discoverable is `provider/*`; excluded is `auto`;
  invalid count is 3 (`internal/llm/gateway_catalog_test.go`)

#### Scenario: Gateway key sent

- **WHEN** the gateway provider's `api_key_env` names a variable holding `test-key`
- **THEN** the stub receives `Authorization: Bearer test-key` on `GET /v1/models`

#### Scenario: Fetch errors

- **WHEN** the stub answers `500`, answers a non-JSON body, answers a JSON array, answers more than 4 MiB, does not
  answer within the provider timeout, or the address refuses the connection
- **THEN** the error code is `http_status` (with status 500), `bad_response`, `bad_response`, `too_large`, `timeout` and
  `unreachable`, and no error message contains the response body

### Requirement: Catalog sync

A refresh with at least one concrete name SHALL, in one database transaction for the gateway provider's source,
register new names disabled with empty tags, set `removed_upstream_at` on names no longer listed, clear it on names
listed again, and touch no tag, enabled flag or benchmark result. A failed refresh or one without concrete names SHALL
leave the registry unchanged.

#### Scenario: Add, remove, restore

- **WHEN** the registry holds `m-a` (enabled, tagged, with benchmark results), `m-b` and `m-c` (removed upstream) from
  the gateway source, and the gateway lists `m-b`, `m-c` and `m-d`
- **THEN** `m-d` is added disabled, `m-a` is marked removed and keeps its tags, flag and benchmark rows, `m-c` is
  restored, and the result is added 1, removed 1, restored 1, active 3 (`internal/database/gateway_catalog_live_test.go`)

#### Scenario: Empty or failed refresh

- **WHEN** the gateway lists only `provider/*`, or answers `500`
- **THEN** no database write is made and the status shows `lastError` `empty` or `http_status`
  (`cmd/server/gateway_catalog_test.go`)

#### Scenario: Migration

- **WHEN** migrations run on a database of the previous release
- **THEN** `models.removed_upstream_at` exists, is `NULL` on every old row, and a second run applies nothing
  (`internal/database/migrate_live_test.go`, `internal/database/migrate_sqlmock_test.go`)

### Requirement: Removed models are not routable

A model with `removed_upstream_at` set SHALL count as unavailable: proxy routing, the router's snapshot,
benchmarks and tagging SHALL skip it, and a chat call to it SHALL get the existing disabled-model answer, while its
enabled flag, tags and benchmark history stay. `GET /models` SHALL report `removedUpstream` and `removedUpstreamAt`.

#### Scenario: Collection filters

- **WHEN** a collection holds an enabled removed model and an enabled available model
- **THEN** `GetEnabledModels`, `GetReasoningModels` and `GetNonReasoningModels` return only the available one
  (`internal/models/available_test.go`)

#### Scenario: Model list fields

- **WHEN** an admin calls `GET /models` with one removed and one available model
- **THEN** the removed item has `removedUpstream` true and an RFC 3339 `removedUpstreamAt`, the other `false` and `""`,
  and both keep their stored `enabled` value

### Requirement: Refresh schedule

With an enabled gateway provider the service SHALL refresh at start without delaying readiness, then every
`GATEWAY_CATALOG_REFRESH_INTERVAL` (`0` = start only) until shutdown, and on `POST /models/discover` and
`POST /models/update`. Refreshes SHALL run one at a time. Without a gateway provider no refresh SHALL run and
discovery SHALL behave as before.

#### Scenario: Discover triggers a refresh

- **WHEN** an admin calls `POST /models/discover` with a gateway provider and one direct provider configured
- **THEN** the gateway catalog is synced, the direct provider is discovered as before, and the answer counts both
  providers (`cmd/server/gateway_catalog_test.go`)

#### Scenario: Serialised refreshes

- **WHEN** two refreshes start while the stub gateway blocks the first
- **THEN** the stub receives the second request only after the first has finished

#### Scenario: No gateway provider

- **WHEN** no `agentgateway` provider is configured
- **THEN** no request reaches any `/v1/models` at start beyond today's behaviour, and existing discover tests pass
  unchanged

### Requirement: Catalog status API

`GET /admin/gateway/catalog` (admin only) SHALL answer the gateway provider name, refresh interval, last attempt and
success times, a fixed `lastError` code (`unreachable`, `timeout`, `http_status`, `bad_response`, `too_large`, `empty`
or empty) with the HTTP status, counts by state, at most 100 not-discoverable entries, the excluded names and the
issues. It SHALL never contain a response body or a key.

#### Scenario: Status after a refresh

- **WHEN** the classification fixture has been synced
- **THEN** the status has `configured` true, `catalogKnown` true, `counts.active` 2, `counts.notDiscoverable` 1,
  `counts.excluded` 1, `counts.invalid` 3, `notDiscoverable` `["provider/*"]` and `excluded` `["auto"]`
  (`cmd/server/gateway_catalog_test.go`)

#### Scenario: Not configured

- **WHEN** no gateway provider exists
- **THEN** the status is `200` with `configured` false, `catalogKnown` false and empty lists

#### Scenario: Admin only

- **WHEN** the status is requested without credentials, with a `ppm_` token of a non-admin user, or with the router
  token
- **THEN** each answers `401` or `403`, never `200`

### Requirement: Catalog issues

After a successful refresh the status SHALL list, sorted by kind, profile and model: each router profile model not in
the catalog (`profile_model_not_in_catalog`, or `default_model_not_in_catalog` for the profile's default), and the
selection model and each effective judge on the gateway when not in the catalog
(`selection_model_not_in_catalog`, `judge_model_not_in_catalog`). A name is in the catalog when listed from the gateway
source and not removed upstream, enabled or not.

#### Scenario: Profile validation

- **WHEN** the P1 profiles file allows `backend/model-a`, `backend/old` and default `backend/gone`, and the catalog holds
  `backend/model-a` (enabled, tagged) and `backend/model-b` (newly discovered: disabled, untagged)
- **THEN** issues are `default_model_not_in_catalog` for `backend/gone` and `profile_model_not_in_catalog` for
  `backend/old`, and `pipimink_gateway_catalog_issues` is 2 (`cmd/server/gateway_catalog_test.go`)

#### Scenario: Disabled model is in the catalog

- **WHEN** a profile lists `backend/model-b`, which the gateway lists and which is disabled and untagged
- **THEN** no issue names `backend/model-b`

#### Scenario: Judge and selection model

- **WHEN** the gateway is the selection provider and `MODEL_SELECTION_MODEL` is not in the catalog
- **THEN** the issues contain `selection_model_not_in_catalog` and `judge_model_not_in_catalog` with that model name

#### Scenario: Judges of a panel

- **WHEN** a panel of three gateway judges is saved and two of them are not in the catalog
- **THEN** the issues contain `judge_model_not_in_catalog` once for each of the two
  (`cmd/server/gateway_catalog_test.go`)

### Requirement: Calls through the gateway

When an enabled gateway provider exists and `MODEL_SELECTION_PROVIDER` is unset, it SHALL be the selection provider and,
without a saved panel, the judge provider. Tagging, benchmarks and chat
calls for gateway models SHALL go to the gateway's chat endpoint with PiPiMink's gateway key. Tagging a gateway model
SHALL never delete it; a non-chat model SHALL be stored disabled. With `REQUIRE_AUTH_FOR_CHAT` false the start SHALL log
a warning about anonymous chat.

#### Scenario: Selection default

- **WHEN** configuration loads with a gateway provider named `gateway` and no `MODEL_SELECTION_PROVIDER`, then with
  `MODEL_SELECTION_PROVIDER=openai`
- **THEN** the selection provider is `gateway`, then `openai` (`internal/config/gateway_config_test.go`)

#### Scenario: Benchmark and tagging path

- **WHEN** tagging and a benchmark of one judged task, with one gateway judge of another family, run for a gateway model
  against the stub gateway
- **THEN** the stub receives `POST /v1/chat/completions` with the model's gateway name and PiPiMink's key for the
  tagging call, the benchmark calls and the judge calls; for a model of the judge's own family there is no judge call
  (`cmd/server/gateway_catalog_test.go`)

#### Scenario: Measured model without tags

- **WHEN** an enabled gateway model with a complete benchmark result gets empty tags in a refresh
- **THEN** it stays enabled; one without a result is stored disabled (`cmd/server/gateway_catalog_test.go`)

#### Scenario: Non-chat model kept

- **WHEN** tagging reports a gateway model as not chat-compatible
- **THEN** the model stays in the registry, disabled with empty tags, and the next refresh adds nothing

#### Scenario: Anonymous chat warning

- **WHEN** configuration loads with an enabled gateway provider, once with `REQUIRE_AUTH_FOR_CHAT=false` and once with
  `true`
- **THEN** `gatewayCatalogWarnings` returns the anonymous chat warning the first time and nothing the second time
  (`internal/config/gateway_config_test.go`)

### Requirement: Catalog metrics

`GET /metrics` SHALL expose `pipimink_gateway_catalog_refresh_total{result}` (`ok`, `error`, `empty`, pre-initialised
at 0), `pipimink_gateway_catalog_models{state}` (`active`, `removed_upstream`, `not_discoverable`),
`pipimink_gateway_catalog_issues` and `pipimink_gateway_catalog_last_success_timestamp_seconds`. No label SHALL carry a
model or provider name.

#### Scenario: Metrics after refreshes

- **WHEN** one successful, one failed and one empty refresh run
- **THEN** each `result` counter is 1 and the `active` gauge equals the status count
  (`cmd/server/gateway_catalog_test.go`)

### Requirement: Catalog configuration

`GATEWAY_CATALOG_REFRESH_INTERVAL` SHALL be a Go duration that is `0` or between `30s` and `24h` (default `5m`);
`GATEWAY_CATALOG_EXCLUDE` SHALL be a comma-separated list of names matching the model name pattern (default `auto`).
Other values SHALL fail start-up naming the variable. Both names SHALL be reserved for the API key vault and
`api_key_env`.

#### Scenario: Bad values

- **WHEN** configuration loads with an interval of `10s`, `25h` or `abc`, or an exclude list containing `a b`
- **THEN** loading fails with an error naming the variable (`internal/config/gateway_config_test.go`)

#### Scenario: Reserved names

- **WHEN** an admin sends `PUT /admin/api-keys/GATEWAY_CATALOG_EXCLUDE`
- **THEN** the response is `400`

### Requirement: Existing behaviour without a gateway

Without an `agentgateway` provider, discovery, tagging, benchmarks, proxy routing and the router's snapshot SHALL behave
as before this change, and no model SHALL be marked removed.

#### Scenario: Existing tests untouched

- **WHEN** the build is complete
- **THEN** `git diff --name-only --diff-filter=MD origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/*_test.go'`
  prints nothing and `go test -short ./...` passes
