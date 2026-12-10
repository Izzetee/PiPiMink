# Proposal: routing-profiles (plan only)

## Why

Phase P3 of issue #152. P1 (`router-decision-api`) answers the gateway callout from a read-only file that maps each
gateway client to an allowlist of models, scores candidates with fixed weights and ignores which virtual model the
client asked for. Operators want several virtual models with different intents (`auto`, `auto-coding`, `auto-cheap`),
weights between quality, latency and cost, candidates chosen by capability tags, per-category pins, per-client and
optionally per-user defaults, and a way to edit all of this without a restart. They also need the matching gateway
configuration, which is easy to get subtly wrong (spike findings: mandatory `failureMode.fallback`, quoted CEL, cache
key per client). And proxy mode should decide the same way as the gateway path. This change plans routing profiles in
the database with an admin API, a decision preview, a gateway snippet generator and their use in both modes.
Implementation is a later, separately run autonomous build project from this specification.

## What Changes

- **Profiles** (database, admin API): name = the gateway virtual model name, description, allowed `models`, optional
  capability `tags`, `default_model`, optional `fallback_model` (the gateway-side `failureMode.fallback`),
  `reasoning_effort`, `weights` (`quality`, `latency`, `cost`) and `category_overrides` (per benchmark category, a
  subset of the models). A global default profile.
- **Subjects**: per gateway client and, optionally, per gateway-verified user (`kind` `client` or `user`): a default
  profile and an optional list of allowed profiles.
- **Model cost tiers** 1 (cheapest) to 5 per model name, set by an admin; the only cost signal (owner question Q1). The
  default weights (`quality` 0.9, `latency` 0.1, `cost` 0) reproduce P1's scores exactly, so routing stays
  quality-first unless a profile asks otherwise; cost weighting exists because issue #152 explicitly asks for it.
- **Resolution** for `POST /v1/route`: a `requested` name that is a profile wins (the gateway has already checked that
  the key may request it), subject to the subject's allowed profiles; otherwise the user's or client's default profile;
  otherwise the global default; otherwise `403 unknown_client` as in P1. A requested profile outside the subject's
  allowed profiles is answered from the subject's default profile and counted, never rejected (a rejection would make
  the gateway serve that virtual model's fallback). The request accepts an optional `user` field, used only when user
  subjects exist.
- **Candidates**: the available models among the profile's `models` (on the callout with a gateway provider only those
  of the gateway source), narrowed by `tags` and by a category override; never a model outside `models`.
- **Storage moves to the database**: migration 4 adds `routing_profiles`, `routing_subjects`, `routing_model_costs`.
  The P1 file (`ROUTER_PROFILES_FILE`, version 1, or the new version 2) seeds an empty store once and stays the
  import format; import and export over the API (replace or merge, atomic); writes are serialised across replicas by a
  database lock. Decisions read an in-memory snapshot, refreshed on every write and every 30 seconds (other replicas).
- **Preview** `POST /admin/routing/preview`: "what would be chosen" for a sample prompt, with per-candidate scores; no
  LLM call, no log row, prompt never logged.
- **Gateway snippet generator** `GET /admin/routing/gateway-snippet`: generic agentgateway v1.8.1 YAML for
  `llm.virtualModels`, one callout entry per profile with `failureMode.fallback`, `backendAuth`, `requestTimeout`
  above the decision budget, quoted CEL, a cache key of `apiKey.client` (plus `apiKey.user` with per-user subjects) and
  the unguarded session header, optional `reasoning_effort` and `user` lines, and warnings (fallback outside the
  catalog or outside a caller's allowed profiles); byte-identical to P1's example for the example profile.
- **Proxy mode uses the same profiles**: `/v1/chat/completions` with a profile name as `model`, and auto-routed
  requests of `/chat`, `/v1/chat/completions` and the Ollama API when a default profile is set, decide with the same
  engine and the same decision input as the callout; without profiles the existing LLM selector stays unchanged. `GET /v1/models` lists profile names.
- **Catalog integration (P2)**: every profile name is excluded from the catalog; catalog issues come from the stored
  profiles and include fallback models.
- Audit log entries for every profile, subject, cost and import change.

## Capabilities

### New Capabilities

- `routing-profiles`: profile, subject and cost storage with their admin API, import, export and seed, profile
  resolution, weighted scoring, candidate rules, preview, gateway snippet generator, proxy-mode use and audit.

### Modified Capabilities

- `router-decision-api` (from P1 and P2, archived before this change): router configuration (budget validated without
  the token), profiles file rules, decision request (`user`), per-client candidate set (resolution order), deterministic
  scoring (weights), router metrics (not-allowed counter), proxy mode unchanged (only without profiles).
- `gateway-catalog` (from P2, archived before this change): exclusions include profile names; issues read stored
  profiles and fallback models.
- `log-privacy`: preview prompts and the `user` value stay transient.

## Impact

- This change: planning artifacts only.
- Later build: new leaf package `internal/routingdoc` (`profile.go`, `document.go`: types, validation, version 1
  mapping, the model name pattern), new `internal/routing/resolve.go`, `candidates.go`, `snippet.go` (resolution,
  candidates, generator), `internal/routing/score.go` (weights, cost), new `internal/database/routing_store.go`,
  migration `internal/database/migrations/sql/00004_routing_profiles.sql`, new `cmd/server/routing_handlers.go`,
  `cmd/server/routing_snapshot.go`, `cmd/server/router_handlers.go` (resolution, `user`), `cmd/server/handlers.go` and
  `ollama_handlers.go` (proxy profiles, `/v1/models`), `cmd/server/gateway_catalog.go` (exclusions, issues),
  `internal/config/router_profiles.go` (file rules, version 2), `cmd/server/server.go` (routes, snapshot reloader),
  `docs/examples/routing-profiles.example.json`, `SETUP.md`, `docs/` (Swagger), `CHANGELOG.md`, tests next to each.
- Database schema: additive migration 4 creates three tables (no change to existing tables); the previous release
  ignores them. With `DATABASE_MIGRATE_ON_START=false` run `pipimink migrate` before starting the new image.
- HTTP API: new admin endpoints under `/admin/routing/` (profiles, default profile, subjects, model costs, import,
  export, preview, gateway snippet; `PUT` and `POST` need `Content-Type: application/json`); `POST /v1/route` accepts
  `user` and answers a not-allowed requested profile from the subject's default profile (new metric
  `pipimink_router_not_allowed_total`); `GET /v1/models` of the proxy also lists profile names; catalog issues gain
  `fallback_model_not_in_catalog` and `fallback_not_allowed`.
- Environment variable names: none new. `ROUTER_PROFILES_FILE` changes meaning: seed and import file (version 1 or 2),
  read whenever present (also without `ROUTER_TOKEN`); a missing default file is no error, a missing explicitly set
  file still is. `ROUTER_DECISION_BUDGET` is validated whenever set, also without `ROUTER_TOKEN`.
- `providers.json` fields: none.
- Docker image: none.
- Console: none in this change (the profiles screens are P4 `console-2`).

## Out of scope

- Console screens (P4), `ROUTING_MODE` (P5), per-user identity from anything but gateway key metadata, per-PiPiMink-user
  profiles in proxy mode, renaming a profile (delete and create), weights per category override, price data from
  providers or the gateway, a small-model classifier, writing gateway configuration anywhere (the snippet is text the
  operator applies), the gateway's `llm.models` and API key sections in the snippet.
