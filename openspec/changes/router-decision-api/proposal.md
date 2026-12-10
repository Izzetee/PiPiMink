# Proposal: router-decision-api (plan only)

## Why

Issue #152 makes an AI gateway (agentgateway, reference v1.8.1) the default data plane for LLM traffic and PiPiMink the
model-selection brain behind it. The P0 spike verified the gateway's virtual-model callout: for a virtual model such as
`auto` the gateway posts the request messages and the gateway-verified client to an HTTP service, reads the chosen model
from the JSON answer and forwards the request itself. PiPiMink has no endpoint for that yet. Its only selector is an LLM
call that can take seconds, while the callout must answer well below the gateway's timeout, and the spike showed that the
gateway checks a key's model allowlist only against the requested name (`auto`), never against the model the callout
returns, and that callout failures fall back silently. This change plans phase P1: a fast, authenticated decision
endpoint that enforces a per-client model allowlist, never blocks traffic and makes fallbacks visible. Implementation is
a later, separately run autonomous build project from this specification.

## What Changes

- **Decision endpoint** `POST /v1/route` for the gateway callout. Request: `messages`, `requested` (the virtual model
  name), `client` (gateway-verified key metadata), optional `session` and `hints`. Response: `model`, optional
  `reasoning_effort`, `reason` (fixed words and numbers only, never prompt text) and `decision_id` (a UUID).
- **Router service token** `ROUTER_TOKEN`: the only credential the endpoint accepts (`Authorization: Bearer`, compared
  as SHA-256 digests in constant time); `X-API-Key`, personal `ppm_` tokens and sessions get `401`, and the router token
  opens no other endpoint. Without `ROUTER_TOKEN` the endpoint answers `401` to everyone.
- **Per-client candidate set**: a read-only JSON profiles file (`ROUTER_PROFILES_FILE`, default
  `router-profiles.json`) maps each gateway client to a profile with an allowlist of models, a default model and an
  optional `reasoning_effort`. The endpoint never answers a model outside the caller's profile. An unmapped client uses
  `default_profile` when the file sets one, else gets `403` (owner decision Q1).
- **Deterministic scoring**: a keyword classifier maps the decision input (system messages plus the last user message,
  at most 16 KiB) to one benchmark category or `general`; each allowed, enabled candidate is scored from its benchmark
  scores, capability tags and average latency; the best score wins. The existing LLM selector is an optional
  tie-breaker (`ROUTER_LLM_TIEBREAK`, default off) that reuses the existing decision cache. For the gateway path this
  change replaces LLM-based routing by measured evidence; proxy mode keeps its LLM selector unchanged. No cost signal.
- **Budget**: the answer comes within `ROUTER_DECISION_BUDGET` (default `700ms`, below the documented gateway
  `requestTimeout: 1s`); on budget exhaustion, no candidate or an internal error the endpoint answers `200` with the
  profile's default model and counts the cause. A test asserts the p95 decision time of the deterministic path below
  `300ms` (the issue's target) and SETUP documents the measured values.
- **Observability**: Prometheus counters for decisions served (the signal that reveals a silently failing callout),
  default answers by cause, rejections by cause, tie-breaker cache hits, and a decision-time histogram. Each answer adds
  a row to the routing decision log with source `gateway-callout`, client, profile, requested name, decision id and
  fallback reason, without any prompt text.
- **Privacy**: no message text, session value or hint value reaches a log line or the database; the body is limited by
  `MAX_REQUEST_SIZE`.
- **Docs**: a `SETUP.md` section for the gateway callout with a generic example configuration
  (`docs/examples/agentgateway-callout.yaml`, checked by a contract test), `router-profiles.example.json`, the new names
  in `.env.example`, regenerated Swagger, a `CHANGELOG.md` entry.
- **Proxy mode unchanged**: `/chat`, `/v1/chat/completions`, `/v1/models` and the Ollama API behave as before and their
  existing tests pass without modification; analytics aggregates keep counting proxy decisions only.

## Capabilities

### New Capabilities

- `router-decision-api`: the gateway decision endpoint: authentication, request and response contract, per-client
  candidate enforcement, deterministic scoring with optional tie-breaker, budget and default answers, decision log rows,
  metrics and router configuration.

### Modified Capabilities

- `log-privacy`: adds a requirement that the decision input of a callout reaches neither the log nor the database.

## Impact

- This change: planning artifacts only.
- Later build: `cmd/server/auth_middleware.go` (exact-path rule for `/v1/route`), new `cmd/server/router_handlers.go`
  and `cmd/server/router_metrics.go`, `cmd/server/server.go` (route, start-up log), new package `internal/routing`
  (classifier, scoring), `internal/config/config.go` and new `internal/config/router_profiles.go`,
  `internal/config/readonly.go` (reserved names), `internal/llm/model_selection.go` (context-aware variant of the
  selector), new `internal/models/router.go`, `internal/database/database.go` (row fields, insert, list and aggregate
  queries), new migration `internal/database/migrations/sql/00002_routing_decision_source.sql`, `SETUP.md`,
  `.env.example`, `router-profiles.example.json`, `docs/examples/agentgateway-callout.yaml`, `docs/` (Swagger),
  `CHANGELOG.md`, tests next to each.
- Database schema: additive migration 2 adds six columns with defaults to `routing_decisions` (`source` default
  `proxy`, `client`, `profile`, `requested_model`, `decision_id`, `fallback_reason`, default `''`); existing rows become
  `proxy` rows; the previous release keeps working on the migrated schema. With `DATABASE_MIGRATE_ON_START=false` run
  `pipimink migrate` before starting the new image.
- HTTP API: new `POST /v1/route`; `GET /admin/analytics/routing-decisions` rows gain the fields `source`, `client`,
  `profile`, `requestedModel`, `decisionId`, `fallbackReason` (additive). Analytics aggregates exclude callout rows.
- Environment variable names (new): `ROUTER_TOKEN`, `ROUTER_PROFILES_FILE`, `ROUTER_DECISION_BUDGET`,
  `ROUTER_LLM_TIEBREAK`; all four become reserved names for the API key vault and `api_key_env`. Existing
  `MAX_REQUEST_SIZE` now limits the decision request body.
- `providers.json` fields: none. New optional file: the router profiles file (no secret values).
- Docker image: none (no new file is baked in; the profiles file is mounted like the providers file).
- Console: none (no look or behaviour change; callout rows appear in the existing routing log with empty prompt fields).

## Out of scope

- Routing profiles beyond the P1 allowlist: weights, tag rules, per-user profiles, mapping several virtual models
  (`auto-*`) to profiles, a profiles API or console section, the gateway snippet generator (P3).
- Discovering the catalog from the gateway, removed-model handling, benchmarks and tagging through the gateway (P2).
- Console 2.0, gateway KPIs in the console, a `ROUTING_MODE` switch (P4, P5).
- Using `hints` or `session` in the decision (accepted and ignored in P1), a small-model classifier, cost signals,
  telemetry feedback from the gateway, ExtProc.
- Reloading the profiles file without a restart.
- Any gateway deployment or configuration outside the generic example in this repository.
