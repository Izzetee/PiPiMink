# Proposal: router-decision-api (plan only, re-planned for Rust)

## Why

Issue #152 makes an AI gateway (agentgateway, reference v1.8.1) the default data plane for LLM traffic and PiPiMink the
model-selection brain behind it. For a virtual model such as `auto` the gateway posts the request messages and the
verified client to an HTTP service, reads the chosen model from the answer and forwards the request itself. PiPiMink has
no endpoint for that, and its only selector is an LLM call that can take seconds. Users want the right model first and
then the shortest wait. So the decision becomes a small Rust service of its own that holds everything it needs in
memory and asks nobody while it answers. The spike also showed that the gateway checks a key's model allowlist only
against the requested name and that callout failures fall back silently; the router therefore enforces a per-client
allowlist and makes fallbacks visible. Implementation is a later, separately run build from this specification.

## What Changes

- **New part: the router** (`router/`, Rust). Three parts from now on: router (answers the gateway callout only),
  Management (the present Go service), console (React, talks to Management only). No gateway fork, plugin or ExtProc.
- **Decision endpoint** `POST /v1/route` of the router: `messages`, `requested`, `client`, optional `session` and
  `hints`; answer `model`, optional `reasoning_effort`, `reason`, `decision_id`.
- **No questions while answering**: no database, no Go service, no LLM. The LLM tie-breaker of the first plan is gone.
- **Evidence decides**: PiPiMink's own benchmark score for the category; only among models that are equal within its
  margin (`benchmark-v2`) speed decides, then capability tags. A model without results for the category never beats one
  that has them; old results count less; when nobody is measured the operator's default model answers. The `reason` shows
  the numbers and what decided.
- **Category detection by measurement**: a spike compares keywords in English and German, a small self-trained model, a
  ready-made multilingual model (after an owner gate; no candidate is verified yet) and the combinations. Settings are
  chosen on a tuning set, the decision falls on 320 separate synthetic prompts, with a go/no-go before the main work.
- **Snapshot**: the router fetches a versioned snapshot (profiles, clients, models, scores with age, tags, latency) from
  Management every 5 seconds and keeps the last good one in a protected file, so it starts and decides without
  Management.
- **Decision records** go to Management in the background, without prompt text; losing one never delays an answer.
  Management stores them in the routing decision log with source `gateway-callout`.
- **Two tokens with least privilege**: `ROUTER_TOKEN` (gateway to router) and `ROUTER_SYNC_TOKEN` (router to
  Management); neither is the admin key; both rotate without a gap.
- **Budget**: default `700ms`; on exhaustion, no evidence or an internal error the answer is `200` with the profile's
  default model and a counted cause. Every answered model is allowed by the profile and available; if the default model
  is not, the answer is an error (`503`), and the gateway then uses its own fallback.
- **Own signed image** for amd64 and arm64, docs and a generic gateway example checked by a contract test.
- **Proxy mode unchanged**: `/chat`, `/v1/chat/completions`, `/v1/models` and the Ollama API keep their LLM selector.

## Capabilities

### New Capabilities

- `router-decision-api`: the gateway decision endpoint of the router: authentication, contract, candidate enforcement,
  category detection, scoring, budget, snapshot, decision records, metrics and configuration.

### Modified Capabilities

- `log-privacy`: adds a requirement that the decision input of a callout reaches neither log, record nor database.

## Impact

- This change: planning artifacts only. The owner answered the open decisions O1 to O8 on 2027-01-01 (design "Owner
  decisions").
- Later build, Rust: new workspace `router/` (`core`, `service`, `eval`, `fuzz`, `testdata`, `Dockerfile`),
  `scripts/router-check.sh`, `docker-compose.router.yml`.
- Later build, Go: new `internal/routersync` and `cmd/server/router_sync_handlers.go`, `cmd/server/auth_middleware.go`
  (two exact paths), `cmd/server/server.go`, `internal/config/config.go`, new `internal/config/router_profiles.go`,
  `internal/config/readonly.go`, `internal/database/database.go` (evidence query, row fields, aggregates).
  `internal/llm` is not touched.
- Docs: `SETUP.md`, `.env.example`, `router-profiles.example.json`, `docs/examples/agentgateway-callout.yaml`, `docs/`
  (Swagger), `CHANGELOG.md`.
- Database schema: additive migration 3: six columns with defaults on `routing_decisions` and a partial unique index on
  `decision_id`. The previous release keeps working on the migrated schema.
- HTTP API: router: new `POST /v1/route`. Management: new `GET /router/snapshot` and `POST /router/decisions` (sync
  token only); `GET /admin/analytics/routing-decisions` rows gain six fields. Aggregates exclude callout rows.
- Environment variable names: Management: `ROUTER_SYNC_TOKEN`, `ROUTER_SYNC_TOKEN_PREVIOUS`, `ROUTER_PROFILES_FILE`.
  Router: the table of design D3. All are reserved names for the API key vault and `api_key_env`.
- `providers.json` fields: none. New optional file: the router profiles file (no secret).
- Docker image: new image `pipimink-router`; the present image does not change.
- Console: none (callout rows appear in the existing log with empty prompt fields).

## Out of scope

- Weights per profile, tag rules, user subjects, several virtual models, profiles in the database, the snippet
  generator, proxy mode asking the router (`routing-profiles`); catalog from the gateway (`gateway-catalog`); router
  health in the console (`console-2`); `ROUTING_MODE` (`release-2-0`).
- Benchmarks, judge, tagging, provider adapters or a database connection in Rust.
- Using `hints` or `session` in the decision, cost signals, feedback from gateway telemetry, ExtProc, any LLM call in
  the decision, high availability beyond running several routers.
- Normalising scores between judge models; a window or decay other than latest result and age factor.
- Any gateway deployment outside the generic example in this repository.
