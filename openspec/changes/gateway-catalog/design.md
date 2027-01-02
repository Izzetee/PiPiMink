# Design: gateway-catalog (plan only)

## Context

See proposal.md for the why. This change is **plan only**: the implementation is a later, separately run autonomous
build project that works from this change alone. Decisions below are normative where marked; the builder does not
re-decide them.

**Dependency:** P1 `router-decision-api` is merged (M0 to M4) before this build starts: this change uses its profiles
file (`cfg` profiles loaded from `ROUTER_PROFILES_FILE`), its snapshot builder `internal/routersync` (the router is a
Rust service that only knows what the snapshot lists; no Rust code changes here) and its migration 3. P1 is archived
(`openspec archive router-decision-api --yes`) before this change is archived.

Current state the build starts from (after P1):

- `internal/llm/model_list.go`: `GetModelsByProvider` returns a static list or the `data[].id` values of
  `<base_url>/v1/models`, wildcard patterns included, with no size limit.
- `cmd/server/models.go`: `discoverModels` registers every listed name with `RegisterDiscoveredModel` (disabled, `{}`
  tags, `ON CONFLICT DO NOTHING`); `fetchAndTagModels` (`POST /models/update`) and `tagModels` (`POST /models/tag`)
  tag models and **delete** non-chat models; `runBenchmarks` takes `GetEnabledModels()`; `loadModelsFromDatabase`
  builds `s.modelCollection` (keyed by model name) and enriches it with scores and latencies.
- `internal/llm/chat.go`: `ChatWithModelContext` answers `"This model is currently disabled"` for a disabled model and
  dispatches by provider type; any type other than `anthropic` and the Responses API uses the OpenAI-compatible path.
- `internal/benchmark/suite.go`: `resolveJudge` falls back to `MODEL_SELECTION_PROVIDER` / `MODEL_SELECTION_MODEL`.
- `internal/config/config.go`: `MODEL_SELECTION_PROVIDER` defaults to `openai`; provider `type` values
  `openai-compatible`, `openai-responses`, `anthropic` are not validated.
- `cmd/server/handlers_test.go` defines `MockDB` (testify) for every `DatabaseInterface` method; a server method that
  calls a new database method without an `.On(...)` set-up makes existing tests panic.
- P0 spike (agentgateway v1.8.1): `/v1/models` lists `llm.models` names and lists wildcard entries as patterns; the
  callout's virtual model name (`auto`) is a name clients may request.

## Goals / Non-Goals

**Goals:** registry names = gateway names = profile names without hand-maintained lists; no lost benchmark history when
the gateway changes; a failing gateway never empties the registry; the state is visible (status API, metrics); every
behaviour has a named test; existing installs without a gateway provider behave exactly as before.

**Non-Goals:** model metadata beyond names, several gateways, a console screen, profiles in the database (see proposal,
Out of scope).

## Decisions

### D1 Plan only, two build milestones (decided)

**M1** catalog: type and validation, configuration, fetch and classification, migration 4, sync, availability,
refresher, status API, metrics. **M2** through the gateway: selection default, tagging without deletion, `POST
/models/update` and `POST /providers/{name}/test` for gateway providers, issues, console option, docs. M1 is releasable
alone; M2 depends on M1.

### D2 Provider type (decided; type versus flag is owner question Q1)

- `config.ProviderTypeAgentGateway = "agentgateway"` next to the existing constants. No new `providers.json` field.
- New `internal/config/gateway.go`: `ValidateGatewayProviders(ps []ProviderConfig) error` with the three rules of the
  spec (one enabled, no `models` / `model_configs`, `base_url` parsed by `url.Parse` with scheme `http` or `https`,
  non-empty host, empty `RawQuery`). Error text: `provider "<name>": <rule>`. `GatewayProvider(ps) (ProviderConfig,
  bool)` returns the enabled gateway provider.
- `Load()` calls the validation after the providers file is read; a failure is a load error.
- `handleAddProvider`, `handleUpdateProvider` and `handleToggleProvider` validate the provider list they would save,
  before saving; failure → `writeJSONError(w, err.Error(), 400)` and no write.
- Chat, tagging, judge and selection code needs no type branch: the existing `default` branches already use the
  OpenAI-compatible path at `ChatCompletionsURL()` (`chat_path` override allowed).
- Console: `ProviderType` in `web/console/src/types/provider-management.ts` gains `'agentgateway'`;
  `ProviderModal.tsx` gains `<option value="agentgateway">agentgateway</option>` after the existing three. This adds a
  value to an existing native select and changes no layout, colour or component, so no `design-iteration` is needed;
  the catalog screen is designed in P4 `console-2`.

### D3 Configuration (decided)

| Variable | `Config` field | Default | Rule |
| --- | --- | --- | --- |
| `GATEWAY_CATALOG_REFRESH_INTERVAL` | `GatewayCatalogRefreshInterval time.Duration` | `5m` | strict `time.ParseDuration`; `0` or `30s ≤ d ≤ 24h`, else load error |
| `GATEWAY_CATALOG_EXCLUDE` | `GatewayCatalogExclude []string` | `["auto"]` | split on `,`, trim, drop empty items; each must match the model name pattern (D4), else load error |

Both are parsed whether or not a gateway provider exists (a typo fails early). Both go into `reservedNames`. Neither
goes into the settings registry. Selection default: after providers are loaded and validated, when `GatewayProvider`
returns a provider and `os.LookupEnv("MODEL_SELECTION_PROVIDER")` is absent or empty (the `.env` file is already applied
to the environment by then), `cfg.ModelSelectionProvider` is set to the gateway provider's name.
`BENCHMARK_JUDGE_PROVIDER` keeps its fallback to the selection provider, so the judge follows until a panel is saved
(`benchmark-v2` D5). Start-up logs one line from a helper `gatewayCatalogStatusLine(cfg)`: `Gateway catalog:
provider=<name> refresh=<d> exclude=<n>` or `Gateway catalog: no agentgateway provider configured`. When an enabled
gateway provider exists and `REQUIRE_AUTH_FOR_CHAT` is false, start-up also logs `Gateway catalog: warning:
REQUIRE_AUTH_FOR_CHAT=false lets anonymous chat requests reach gateway models with PiPiMink's gateway key` (helper
`gatewayCatalogWarnings(cfg)`, checked by the config test). The proxy chat endpoints stay open in every routing mode
(`release-2-0`), so SETUP recommends `REQUIRE_AUTH_FOR_CHAT=true` with a gateway provider. No status flag: `GET
/admin/status` is public and would advertise the open path.

### D4 Fetch and classification (normative)

New `internal/llm/gateway_catalog.go`:

```go
type GatewayCatalog struct {
    Concrete        []string // sorted, unique
    NotDiscoverable []string // sorted, unique, all entries
    Excluded        []string // sorted, unique
    InvalidCount    int
}
type GatewayCatalogError struct{ Code string; StatusCode int } // Code: unreachable, timeout, http_status, bad_response, too_large
func (c *Client) FetchGatewayCatalog(ctx context.Context, p config.ProviderConfig, exclude []string) (GatewayCatalog, error)
```

- URL `p.BaseURL + "/v1/models"` (as `GetModelsByProvider`), `GET`, `Accept: application/json`,
  `Authorization: Bearer <p.APIKey>` only when the key is non-empty, `http.NewRequestWithContext`, client timeout
  `p.Timeout`; the provider's rate limiter applies as in `GetModelsByProvider`.
- Transport error → `unreachable`, or `timeout` when `errors.Is(err, context.DeadlineExceeded)` or the error is a
  `net.Error` with `Timeout()`; status outside 2xx → `http_status` with the code; body read through
  `io.LimitReader(body, 4<<20+1)`, more than 4 MiB → `too_large`; not a JSON object or `data` not an array →
  `bad_response`; more than 5000 elements in `data` → `too_large`. The error string is
  `gateway catalog: <code>`, for `http_status` followed by a space and the status code; it never contains the body.
- Each element that is not an object or has no string `id` → `InvalidCount++`. For each `id`, in this order:
  contains `*` → not discoverable when the id with every `*` removed matches the name pattern, else invalid;
  does not match `^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,199}$` → invalid; in `exclude` (exact match) → excluded;
  otherwise concrete. Duplicates count once per class.
- The name pattern is P1's `config.ModelNamePattern` (`internal/config/router_profiles.go`), reused by D3 and P3, so
  registry, catalog and profile names follow one rule that keeps quotes, spaces, newlines, `#`, `{`, `}`, `[`, `]`,
  `,`, `*`, `&`, `!`, `|`, `>`, `'`, `"`, `%` and `` ` `` out of every registered name (safe in YAML, JSON, CEL strings
  and the console).

`GetModelsByProvider` stays unchanged; callers branch on the type (D7).

### D5 Migration and sync (normative)

`internal/database/migrations/sql/00004_models_removed_upstream.sql`:

```sql
-- +goose Up
ALTER TABLE models ADD COLUMN IF NOT EXISTS removed_upstream_at TIMESTAMPTZ;
```

No Down section; no default (metadata-only change). `GetAllModels` selects the column and stores it in each map under
`removed_upstream_at` as an RFC 3339 string or `""` (the existing sqlmock tests of `GetAllModels` in
`internal/database/database_sqlmock_test.go` are updated for the extra column; this is the only existing test file
this change modifies, plus `migrate_sqlmock_test.go` for latest version 4).

New `internal/database/gateway_catalog.go`:

```go
type CatalogSyncResult struct{ Added, Removed, Restored, Active int }
func (db *DB) SyncGatewayCatalog(source string, names []string) (CatalogSyncResult, error)
```

One transaction (`BeginTx`, deferred `Rollback`, `Commit`), `pq.Array(names)`:

1. `INSERT INTO models (name, source, tags, enabled, has_reasoning, updated_at) SELECT n, $1, '{}', false, false, NOW() FROM unnest($2::text[]) AS n ON CONFLICT (name, source) DO NOTHING` → `Added` = rows affected.
2. `UPDATE models SET removed_upstream_at = NOW() WHERE source = $1 AND removed_upstream_at IS NULL AND NOT (name = ANY($2))` → `Removed`.
3. `UPDATE models SET removed_upstream_at = NULL WHERE source = $1 AND removed_upstream_at IS NOT NULL AND name = ANY($2)` → `Restored`.
4. `SELECT COUNT(*) FROM models WHERE source = $1 AND removed_upstream_at IS NULL` → `Active`.

Called only with at least one name. `updated_at`, `tags`, `enabled` and `benchmark_results` are never written by steps
2 and 3.

The server reaches it through an optional interface, so `MockDB` and every existing test stay unchanged:

```go
type gatewayCatalogStore interface {
    SyncGatewayCatalog(source string, names []string) (database.CatalogSyncResult, error)
}
```

`s.db.(gatewayCatalogStore)` is asserted where needed; when it fails (a test mock without the method) the refresh
records `lastError` `store_unavailable` and writes nothing. New tests use a mock type in a new file that embeds
`*MockDB` and adds the method.

### D6 Availability (normative; owner question Q2)

- `models.ModelInfo` gains `RemovedUpstreamAt string` (JSON `removed_upstream_at,omitempty`) and
  `func (m ModelInfo) Available() bool { return m.Enabled && m.RemovedUpstreamAt == "" }`; `FromDatabaseMap` reads the
  `removed_upstream_at` key (absent key → `""`, so maps from existing mocks behave as before).
- `GetEnabledModels`, `GetReasoningModels`, `GetNonReasoningModels` use `Available()`.
- `ChatWithModelContext` uses `!modelInfo.Available()` for the existing disabled answer.
- `handleOpenAIModels` (`GET /v1/models` of the proxy) lists only `Available()` models instead of `info.Enabled`.
- P1's snapshot builder (`internal/routersync/snapshot.go`) lists a model only when it is `Available()` (it may read
  `Enabled` directly today; the build changes that condition) and, when `GatewayProvider` returns an enabled provider,
  only when `Source ==` its name, so the router never answers a model the gateway does not serve; without a gateway
  provider the source is not checked (P1 behaviour). The schema number stays 1 and a change reaches the router with its
  next fetch. The same list decides about default answers (P1 D8): a `default_model` that is removed or comes from
  another source is not listed, so the router answers `503 no_safe_default` instead of a name the gateway cannot
  forward, and Management reports the issue `default_model_not_in_catalog` (D9).
- `tagModels` skips a target whose registry entry is removed: log `tag: skipping <name> (<source>): removed upstream`,
  counted in `FailedModels`. `runBenchmarks` already takes `GetEnabledModels()`.
- `handleListModels` adds `"removedUpstream": info.RemovedUpstreamAt != ""` and `"removedUpstreamAt":
  info.RemovedUpstreamAt`. `enabled` stays the stored flag; `PATCH /models/{name}/enable`, reset and delete are
  unchanged.

### D7 Refresher and triggers (decided)

New `cmd/server/gateway_catalog.go`:

- `s.catalogMu sync.Mutex` serialises refreshes; `s.catalogStatus` (guarded by `s.catalogStatusMu sync.RWMutex`) keeps
  the last status (D8).
- `func (s *Server) refreshGatewayCatalog(ctx context.Context) gatewayRefreshResult`: lock `catalogMu`; find the
  gateway provider under `providerMutex.RLock` (none → status `configured:false`, return); exclusion =
  `cfg.GatewayCatalogExclude` (P3 adds profile names through a function field `s.catalogExclusions func() []string`,
  default returns the config list); fetch with the provider timeout; on error record it, count `error`, log
  `Gateway catalog refresh failed: code=<code> status=<n>`; with no concrete name record `empty`, count `empty`; else
  sync, `loadModelsFromDatabase()`, record the success and counts, set the gauges, count `ok`, log
  `Gateway catalog refresh: active=<n> added=<n> removed=<n> restored=<n> not_discoverable=<n> excluded=<n> invalid=<n>`
  (counts only, no names).
- `runGatewayCatalogRefresher(ctx)`: started by `Run` in a goroutine after the initial `loadModelsFromDatabase`, after
  the listener is up; runs one refresh immediately, then on a `time.Ticker` of the interval (none when `0`); returns on
  `ctx.Done()` (the shutdown context of `graceful-shutdown`). The ticker is created only when a gateway provider is
  configured at start; enabling a gateway provider later takes effect on the next `POST /models/discover` or restart.
- `discoverModels`: for the gateway provider call `refreshGatewayCatalog` instead of the list-and-register loop; on
  success `providers++` and `discovered += Added`. Other providers unchanged.
- `fetchAndTagModels`: for the gateway provider run `refreshGatewayCatalog`, then tag each concrete name of that
  refresh with the existing tagging code; non-chat → `SaveModel(name, source, "{}", false, hasReasoning)` instead of
  `DeleteModel`. `tagModels` does the same for gateway-source targets. Switching a model off for missing
  tags goes through the one function of `benchmark-v2` D9, so a measured model keeps its state.
- `handleTestProvider`: for a gateway provider call `FetchGatewayCatalog` (no database write); `models_found` =
  concrete count; adds `not_discoverable` = its count; errors use the fixed code text.

### D8 Status API (decided)

New `cmd/server/gateway_catalog_handlers.go`, route `GET /admin/gateway/catalog` in `setupRoutes` (admin through the
existing `/admin/` rule). Response (Swagger type `gatewayCatalogStatusResponse`):

```json
{
  "configured": true,
  "provider": "gateway",
  "refreshInterval": "5m0s",
  "lastAttemptAt": "2026-01-01T10:00:00Z",
  "lastSuccessAt": "2026-01-01T10:00:00Z",
  "lastError": "",
  "lastStatusCode": 0,
  "catalogKnown": true,
  "counts": {"active": 2, "removedUpstream": 1, "notDiscoverable": 1, "excluded": 1, "invalid": 2,
             "lastAdded": 0, "lastRemoved": 1, "lastRestored": 0},
  "notDiscoverable": ["provider/*"],
  "excluded": ["auto"],
  "issues": [{"kind": "profile_model_not_in_catalog", "profile": "standard", "model": "backend/old"}]
}
```

- Times RFC 3339 UTC or `""`; `lastError` one of `unreachable`, `timeout`, `http_status`, `bad_response`,
  `too_large`, `empty`, `store_unavailable` or `""`; `lastStatusCode` only for `http_status`, else `0`.
- `active` and `removedUpstream` are computed from the current model collection for the gateway source (not stored);
  `notDiscoverable`, `excluded`, `invalid` and the `last*` deltas come from the last successful refresh.
  `notDiscoverable` lists at most 100 entries (sorted); its count is the full number.
- `catalogKnown` is true after the first successful refresh of this process. `issues` is `[]` while it is false.

### D9 Issues (normative)

Computed on each status request and after each successful refresh (for the gauge). A name is **in the catalog** when
the model collection lists it with the gateway provider as `Source` and `RemovedUpstreamAt == ""` (a disabled or
untagged model is in the catalog; a removed or absent one is not).

- For each P1 profile (sorted by name) and each of its `models` not in the catalog: kind
  `default_model_not_in_catalog` when it is the profile's `default_model`, else `profile_model_not_in_catalog`;
  fields `profile`, `model`.
- When `cfg.ModelSelectionProvider` is the gateway provider and `cfg.ModelSelectionModel` is not in the catalog:
  `selection_model_not_in_catalog` with `model`.
- For each judge of the effective panel (`benchmark-v2` D5; without a saved panel the one of `resolveJudge`) whose
  provider is the gateway provider and whose model is not in the catalog: `judge_model_not_in_catalog` with `model`.
- Sorted by kind, then profile, then model (byte order). Without router profiles (no `ROUTER_SYNC_TOKEN`) the profile
  kinds are absent. Issues never fail a request or the start.

### D10 Metrics (decided)

In `cmd/server/gateway_catalog.go` with the existing `registerOrGet*` helpers (a gauge helper is added if missing):

| Name | Type | Labels |
| --- | --- | --- |
| `pipimink_gateway_catalog_refresh_total` | counter | `result`: `ok`, `error`, `empty` |
| `pipimink_gateway_catalog_models` | gauge | `state`: `active`, `removed_upstream`, `not_discoverable` |
| `pipimink_gateway_catalog_issues` | gauge | none |
| `pipimink_gateway_catalog_last_success_timestamp_seconds` | gauge | none (Unix seconds, 0 before the first success) |

### D11 Docs (decided)

- `docs/examples/providers.agentgateway.json` (names and placeholders only):

  ```json
  [
    {
      "name": "gateway",
      "type": "agentgateway",
      "base_url": "http://agentgateway:4000",
      "api_key_env": "PIPIMINK_GATEWAY_KEY",
      "timeout": "2m",
      "rate_limit_seconds": 0,
      "models": [],
      "enabled": true
    }
  ]
  ```

- `SETUP.md` section "Model catalog from the gateway" after the P1 section: the example; PiPiMink's own gateway key
  (`PIPIMINK_GATEWAY_KEY`, from the operator's secret store) is a gateway `apiKey` entry whose `allowedModels` cover
  every model PiPiMink tags, benchmarks or uses as selection and judge model and **not** the callout virtual models;
  the gateway must list concrete names (explicit `llm.models` entries; wildcard entries appear as not discoverable);
  `GATEWAY_CATALOG_EXCLUDE` must name every virtual model that calls PiPiMink; new models arrive disabled and untagged
  (tag them in the console or with `POST /models/tag`); removed models stay with their history and return
  automatically; the status endpoint, its error codes and issues; the metrics and an example staleness alert in words;
  the model registry is keyed by name, so a direct provider must not expose a model with the same name as a gateway
  model; with a gateway provider set `REQUIRE_AUTH_FOR_CHAT=true`, because the proxy chat endpoints otherwise let
  anonymous callers use gateway models with PiPiMink's own key.
- `.env.example`: commented block with the two names and defaults. Configuration reference rows. Swagger annotations on
  the status handler, regenerated `docs/`. `CHANGELOG.md` under `[Unreleased]`.

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `internal/config/gateway_config_test.go` (new) | example file loads, invalid-provider table, interval and exclude values, selection default both ways, reserved names, status line, anonymous chat warning |
| `internal/llm/gateway_catalog_test.go` (new) | classification fixture, key header, error codes incl. 4 MiB and 5000 limits, error strings without body |
| `internal/models/available_test.go` (new) | `Available()`, the three collection filters, `FromDatabaseMap` with and without the key |
| `internal/database/gateway_catalog_sqlmock_test.go` (new) | the four statements in one transaction, rollback on error |
| `internal/database/gateway_catalog_live_test.go` (new, PostgreSQL) | add, remove, restore counts; tags, flags and benchmark rows untouched |
| `internal/database/database_sqlmock_test.go`, `migrate_sqlmock_test.go`, `migrate_live_test.go` (updated) | new column in `GetAllModels`, latest version 4, column on old rows |
| `cmd/server/gateway_catalog_test.go` (new; mock type embedding `*MockDB`) | provider API validation, refresh flow, empty and failed refresh, status API, admin-only, serialised refreshes, discover, update and tag without deletion, provider test endpoint, issues, metrics, tagging, benchmark and judge path against a stub gateway |
| `internal/routersync/gateway_source_test.go` (new) | the snapshot omits a removed model and, with a gateway provider, a direct-source model |
| `web/console/src/components/provider-management/ProviderModal.test.tsx` (new) | the type select offers `agentgateway` and submits it |

Fixture `cmd/server/testdata/gateway/v1-models.json`:

```json
{"object":"list","data":[
  {"id":"backend/model-a","object":"model","owned_by":"agentgateway"},
  {"id":"backend/model-b","object":"model","owned_by":"agentgateway"},
  {"id":"backend/model-a","object":"model","owned_by":"agentgateway"},
  {"id":"provider/*","object":"model","owned_by":"agentgateway"},
  {"id":"auto","object":"model","owned_by":"agentgateway"},
  {"id":"bad name","object":"model","owned_by":"agentgateway"},
  {"id":"x\"y","object":"model","owned_by":"agentgateway"},
  {"object":"model"}
]}
```

The element without `id` is invalid as well, so the invalid count of this fixture is 3.

## Owner decisions (plan gate)

The specs are written for the recommended option of each.

- **Q1 Catalog source form**: (A, recommended) provider type `agentgateway` (no new field; one select option in the
  console); (B) a flag `"catalog": "gateway"` on `openai-compatible` (new `providers.json` field the console form must
  carry through on save).
- **Q2 Removed models**: (A, recommended) keep the enabled flag, set `removed_upstream_at`, unavailable while removed,
  available again automatically when listed again; (B) set `enabled=false` on removal, an admin re-enables by hand.
- **Q3 New models from a refresh**: (A, recommended) registered disabled and untagged until an admin tags them (today's
  discovery behaviour; no unplanned model calls); (B) tag new models automatically after each refresh.
- **Q4 Refresh interval default**: (A, recommended) `5m`; (B) `1m`; (C) `0` (start and manual only).

## Risks / Trade-offs

- [The exact `/v1/models` shape of agentgateway is assumed OpenAI-like (`data[].id`)] → the fixture states the
  assumption; owner check against a real gateway in Handoff; unknown fields are ignored.
- [The gateway lists the callout virtual model] → excluded by default (`auto`); P3 adds every profile name; SETUP
  explains that a missed exclusion would let PiPiMink choose its own virtual model (a loop the gateway breaks with its
  fallback).
- [A partial gateway list marks many models removed] → nothing is deleted or re-flagged; models return automatically
  with the next full list; an empty list changes nothing.
- [Registry keyed by name] → a direct provider model with a gateway model's name collides (existing limit); SETUP
  warns; gateway mode is meant to run with the gateway as the only provider.
- [`MODEL_SELECTION_PROVIDER` default changes when a gateway provider is added] → only for configurations that set the
  new type; logged at start; explicit values win.
- [Console shows a removed model as enabled until P4] → `GET /models` carries the state; P4 shows it.
- [Anonymous proxy chat with a gateway provider uses PiPiMink's broad gateway key, bypassing the gateway's per-client
  keys] → start-up warning, SETUP recommends `REQUIRE_AUTH_FOR_CHAT=true`.

## Approval

- Plan gate: Q1 A (provider type `agentgateway`), Q2 A (removed models return automatically), Q3 A (new models
  untagged), Q4 A (`5m`): orchestrator recommendation, confirmed by the owner 2026-12-10T12:24Z.
- Plan review round 1 folded in: callout candidates limited to the gateway source and default answers outside the
  catalog (D6), catalog membership independent of the enabled flag (spec "Catalog issues"), anonymous chat warning
  (D3), model name pattern from P1 (D4).
- Re-plan for the Rust router (`router-decision-api`): the candidate rule moved from a Go handler into the snapshot
  builder (D6, tasks 3.2); the answers Q1 to Q4 are unchanged.
- Plan review round 2 folded in: a default model the gateway does not serve is never answered (D6).

## Migration Plan

Deploy the new image: migration 4 runs at start (or `pipimink migrate` first when `DATABASE_MIGRATE_ON_START=false`).
Nothing changes until an `agentgateway` provider is configured. Rollback: previous image; the column stays and is
ignored; removed models then count as enabled again in the old image.

## PR text

```markdown
Title: docs(openspec): plan gateway-catalog (plan only)

## Description

Plan-only OpenSpec change `gateway-catalog`, phase P2 of #152: the AI gateway's `/v1/models` becomes PiPiMink's model
catalog through a new provider type `agentgateway`. Periodic and manual refresh with strict name rules, wildcard
entries reported as not discoverable, the callout's virtual model excluded, models missing upstream marked
`removed_upstream_at` (not routable, history kept, automatic return), a failed or empty refresh changes nothing, a
status API with issues for profile, selection and judge models outside the catalog, metrics, and tagging, benchmarks
and the judge running through the gateway on PiPiMink's own key. Depends on `router-decision-api`. Implementation is a
later, separately run autonomous build. No code.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none in this PR (planned: additive migration 4, nullable column models.removed_upstream_at)
- HTTP API: none in this PR (planned: GET /admin/gateway/catalog; new fields in GET /models and the provider test)
- Environment variable names: none in this PR (planned: GATEWAY_CATALOG_REFRESH_INTERVAL, GATEWAY_CATALOG_EXCLUDE;
  MODEL_SELECTION_PROVIDER defaults to the gateway provider when unset)
- providers.json fields: none (planned: new type value agentgateway)
- Docker image: none

## How Was This Tested?

openspec validate --all --strict; markdownlint; public text check and secret grep print 0.
```
