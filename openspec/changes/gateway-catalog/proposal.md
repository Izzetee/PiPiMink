# Proposal: gateway-catalog (plan only)

## Why

Phase P2 of issue #152. With P1 (`router-decision-api`) the gateway asks PiPiMink's router which model answers a virtual
model such as `auto`, but PiPiMink still learns its models from its own provider list, so profile names, registry names
and gateway names can drift apart, and tagging and benchmarks bypass the gateway the traffic really takes. The P0 spike
showed that the gateway's `/v1/models` lists the concrete models it serves and lists wildcard entries (`provider/*`) as
patterns. This change plans the gateway as PiPiMink's default model catalog: one list of names for the registry, the
profiles and the gateway, refreshed periodically, with models that disappear upstream kept (with their benchmark
history) but no longer routable, and with tagging, benchmarks and the judge running through the gateway on PiPiMink's
own client key. Implementation is a later, separately run autonomous build project from this specification.

## What Changes

- **Provider type `agentgateway`** (a new value of the existing `type` field in `providers.json`): at most one enabled
  per instance, no static `models` or `model_configs`; chat, tagging, judge and selection calls use the existing
  OpenAI-compatible path; its `api_key_env` names PiPiMink's own client key at the gateway.
- **Catalog refresh**: `GET <base_url>/v1/models` at start, every `GATEWAY_CATALOG_REFRESH_INTERVAL` (default `5m`) and
  on `POST /models/discover` / `POST /models/update`. Entries are classified as concrete, not discoverable (wildcard
  patterns), excluded (`GATEWAY_CATALOG_EXCLUDE`, default `auto`, so the callout's own virtual model is never a
  candidate) or invalid (names outside a strict pattern, dropped and counted).
- **Sync in one transaction**: new concrete names are registered (disabled, untagged, as discovery does today); names
  missing upstream get `removed_upstream_at`; names that return lose it. A failed or empty refresh changes nothing.
- **Removed models are not routable**: proxy routing, the router's candidates (through the snapshot), benchmarks and
  tagging skip them; their enabled flag, tags and benchmark history stay; they become available again when the gateway
  lists them again. With a gateway provider the callout answers only models of the gateway source.
- **Status API** `GET /admin/gateway/catalog` (admin): connection state with a fixed error code, counts, the
  not-discoverable and excluded entries, and **issues**: profile models, profile defaults, the selection model and the
  judge model that are not in the catalog (profile validation against the catalog).
- **Through the gateway**: when a gateway provider exists and `MODEL_SELECTION_PROVIDER` is unset, the selection model
  and, through the existing fallback, the benchmark judge use the gateway provider; tagging of gateway models never
  deletes a model (non-chat models are stored disabled instead, so the next refresh does not re-add them).
- **Metrics**: refresh results, catalog sizes by state, issue count, last success time.
- **Docs**: `SETUP.md` section "Model catalog from the gateway", `docs/examples/providers.agentgateway.json`,
  `.env.example` names, Swagger, `CHANGELOG.md`.

## Capabilities

### New Capabilities

- `gateway-catalog`: the gateway's model list as PiPiMink's model catalog: provider type, refresh and classification,
  sync with removed-upstream state, availability of removed models, status and issues API, calls through the gateway,
  metrics and configuration names.

### Modified Capabilities

- `router-decision-api` (from P1, archived before this change): the snapshot lists only available models and,
  while an `agentgateway` provider is enabled, only models of its source.

## Impact

- This change: planning artifacts only.
- Later build: `internal/config/config.go` (type constant, two `Config` fields, selection default),
  new `internal/config/gateway.go` (validation), `internal/config/readonly.go` (reserved names),
  new `internal/llm/gateway_catalog.go`, `internal/llm/chat.go` (availability check), `internal/models/models.go`
  (`RemovedUpstreamAt`, `Available()`), `internal/database/database.go` (`GetAllModels` column) and new
  `internal/database/gateway_catalog.go`, migration `internal/database/migrations/sql/00005_models_removed_upstream.sql`,
  new `cmd/server/gateway_catalog.go` and `cmd/server/gateway_catalog_handlers.go`, `cmd/server/models.go`
  (discover, update, tag), `cmd/server/providers.go` (validation, test endpoint), `cmd/server/handlers.go`
  (`GET /models` fields), `cmd/server/server.go` (route, refresher start), the model filter of the P1
  snapshot builder in `internal/routersync/snapshot.go`, console `web/console/src/types/provider-management.ts` and
  `web/console/src/components/provider-management/ProviderModal.tsx` (one select option), `SETUP.md`, `.env.example`,
  `docs/examples/providers.agentgateway.json`, `docs/` (Swagger), `CHANGELOG.md`, tests next to each.
- Database schema: additive migration 5 adds the nullable column `models.removed_upstream_at` (`TIMESTAMPTZ`, no
  default). Existing rows stay `NULL` (= available). The previous release ignores the column. With
  `DATABASE_MIGRATE_ON_START=false` run `pipimink migrate` before starting the new image.
- HTTP API: new `GET /admin/gateway/catalog`; `GET /models` items gain `removedUpstream` and `removedUpstreamAt`;
  `POST /providers/{name}/test` answers gain `not_discoverable` for gateway providers; `POST /providers`,
  `PUT /providers/{name}` and `PATCH /providers/{name}/enable` answer `400` for an invalid gateway provider (all
  additive for existing clients).
- Environment variable names (new, reserved): `GATEWAY_CATALOG_REFRESH_INTERVAL`, `GATEWAY_CATALOG_EXCLUDE`. Changed
  default: `MODEL_SELECTION_PROVIDER` defaults to the gateway provider's name when one is configured and the variable is
  unset (unchanged `openai` otherwise).
- `providers.json` fields: none new; the existing `type` field accepts the new value `agentgateway`.
- Docker image: none.
- Console: one new option `agentgateway` in the existing provider type select; no layout or look change (the catalog
  status screen is P4 `console-2`).

## Out of scope

- Reading `preferred_endpoints`, context window, token limits or modalities from `/v1/models` (no decision uses them
  yet; their field shapes were not verified by the spike).
- More than one gateway provider; automatic deletion of removed models; automatic tagging of new models (owner
  question Q3).
- Routing profiles in the database, profile names as exclusions, the snippet generator (P3 `routing-profiles`).
- Any console screen for the catalog (P4 `console-2`), `ROUTING_MODE` (P5 `release-2-0`), gateway telemetry.
- Writing or deploying gateway configuration.
