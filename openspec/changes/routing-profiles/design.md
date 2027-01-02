# Design: routing-profiles (plan only)

## Context

See proposal.md for the why. This change is **plan only**: the implementation is a later, separately run autonomous
build project that works from this change alone. Decisions below are normative where marked; the builder does not
re-decide them.

**Dependencies:** P1 `router-decision-api` and P2 `gateway-catalog` are merged before this build starts, and both are
archived before this change is archived (its MODIFIED deltas target their specs).

State the build starts from (after P1 and P2):

- `internal/config/router_profiles.go` loads the version 1 profiles file into `cfg` when `ROUTER_SYNC_TOKEN` is set and
  defines `config.ModelNamePattern`. The router (Rust, `router/`) has the decision input, the classifier (P1 D5), the
  scorer with evidence levels (P1 D6) and `POST /v1/route`; `internal/routersync` builds its snapshot (schema 1) and
  takes its decision records. **Go has no scorer and gets none here**: resolution, candidates and scoring are added to
  `router/core`, and Management asks the router for previews and proxy decisions.
- P2: the gateway provider (`config.GatewayProvider`), the refresher with the function
  field `s.catalogExclusions`, the catalog status with issues computed from the P1 file's profiles.
- Proxy: `handleOpenAIChatCompletions` forwards a known registry model directly and auto-routes otherwise through
  `DecideModelBasedOnCapabilities`; `/chat` and the Ollama chat and generate handlers always auto-route;
  `handleOpenAIModels` lists available registry models.
- `MockDB` in `cmd/server/handlers_test.go` covers `DatabaseInterface`; audit entries exist (`SaveAuditEntry`,
  `AuditEntryRow{ID, Timestamp, Actor, Action, Target, Details, Reason}`).

## Goals / Non-Goals

**Goals:** profiles editable without a restart; the router still asks nobody while it answers; the default configuration
decides exactly as P1; every answer is allowed by the resolved profile and served on that path, else an error; a
generated gateway snippet that cannot miss the spike's mandatory parts; proxy mode and gateway path decide the same way;
every behaviour has a named test; existing tests stay unchanged.

**Non-Goals:** console screens, `ROUTING_MODE`, price data, per-category weights (see proposal, Out of scope).

## Decisions

### D1 Plan only, three build milestones (decided)

**M1** (Go) store and API: migration 6, the `internal/routingdoc` package (types and validation), the database store,
reloader, profile, default, subject, cost, import and export endpoints, seed, audit, P2 exclusions and issues. **M2**
(Rust and Go) decisions: snapshot schema 2, resolution with `requested`, `user` and allowed profiles, tag and category
ordering, weighted scoring with cost, the not-allowed counter, the internal modes of `POST /v1/route`, preview. **M3**
(Go) snippet generator, proxy mode through the router, `/v1/models`, docs. Each is one PR; M2 depends on M1, M3 on M2.

### D1a Package layout (normative)

`internal/benchmark` imports `internal/config`, and `config` must parse routing documents. So the new leaf package
`internal/routingdoc` imports only the standard library and holds `Document`, `Profile`, `Subject`, `Weights`,
`Validate`, the version 1 mapping, `ModelNamePattern` (moved from P1's `config`, which keeps
`var ModelNamePattern = routingdoc.ModelNamePattern`), `Categories` (the seven built-in category names plus `general`; the operator's own ones are matched by name pattern, D3),
the snippet generator and `FallbackIssues` (D9). `internal/config`, `internal/database` and `internal/routersync` import
it. `internal/routingdoc/categories_test.go` (external test package) asserts that `Categories` without `general` equals
`benchmark.AllCategories()`. Check: `go list -f '{{join .Imports "\n"}}' ./internal/routingdoc | grep -c pipimink`
prints `0` and `go build ./...` passes.

Rust: `router/core/src/` gains `resolve.rs` and `candidates.rs`; the scorer gets weights. There is no second
implementation in Go.

### D2 Storage (normative)

`internal/database/migrations/sql/00006_routing_profiles.sql`:

```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS routing_profiles (
    name       TEXT PRIMARY KEY,
    definition JSONB NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS routing_profiles_one_default ON routing_profiles (is_default) WHERE is_default;
CREATE TABLE IF NOT EXISTS routing_subjects (
    kind             TEXT NOT NULL CHECK (kind IN ('client', 'user')),
    name             TEXT NOT NULL,
    default_profile  TEXT NOT NULL REFERENCES routing_profiles (name) ON DELETE RESTRICT,
    allowed_profiles JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (kind, name)
);
CREATE TABLE IF NOT EXISTS routing_model_costs (
    model_name TEXT PRIMARY KEY,
    cost_tier  SMALLINT NOT NULL CHECK (cost_tier BETWEEN 1 AND 5)
);
```

`definition` holds the profile without `name` (D3 field names). New `internal/database/routing_store.go` implements:

```go
type routingStore interface { // declared in cmd/server; *database.DB implements it
    LoadRouting() (routingdoc.Document, error)
    // UpdateRouting runs change on the current state and stores the result, in one transaction.
    UpdateRouting(change func(doc *routingdoc.Document) error) (routingdoc.Document, error)
}
```

`UpdateRouting` runs in one transaction: `SELECT pg_advisory_xact_lock(hashtext('pipimink.routing'))`, read the state,
call `change` (it applies the write and returns `routingdoc.Validate`'s error or another error, which aborts with a
rollback), then `DELETE FROM routing_subjects`, `DELETE FROM routing_profiles`, `DELETE FROM routing_model_costs`,
insert all rows (profiles first) and commit; it returns the committed document. Every write endpoint calls it with its
change, replaces the in-memory state with the returned document and writes the audit entry. Before `change` returns, the
write handler also builds the router snapshot (D5) of the new document with the current models; above 16 MiB the write
is rolled back with `400 {"error":"snapshot_too_large"}`, because no router would accept it. The state is small (≤ 100
profiles, ≤ 10000 subjects, ≤ 2000 costs), so whole replacement keeps one code path for single writes, import and seed;
the advisory lock serialises writes across replicas, so no edit is lost; readers are not blocked. The interface is
asserted from `s.db` (`s.db.(routingStore)`), so `MockDB` and existing tests stay unchanged; without it the routing
endpoints answer `503 {"error":"store_unavailable"}` and the router snapshot comes from the profiles file (P1
behaviour).

### D3 Document and validation (normative)

Package `internal/routingdoc` (D1a), files `profile.go` and `document.go`. JSON field names are snake_case as in the P1
file.

```json
{
  "version": 2,
  "default_profile": "auto",
  "profiles": {
    "auto": {
      "description": "Best answer for any request",
      "models": ["backend/model-a", "backend/model-b", "backend/safe-default"],
      "tags": [],
      "default_model": "backend/safe-default",
      "fallback_model": "",
      "reasoning_effort": "",
      "weights": {"quality": 1, "latency": 0, "cost": 0},
      "category_overrides": {}
    },
    "auto-coding": {
      "description": "Coding requests",
      "models": ["backend/model-a", "backend/model-b", "backend/safe-default"],
      "tags": ["code"],
      "default_model": "backend/model-b",
      "fallback_model": "backend/safe-default",
      "reasoning_effort": "high",
      "weights": {"quality": 1, "latency": 0, "cost": 0},
      "category_overrides": {"coding-security": {"models": ["backend/model-a"]}}
    },
    "auto-cheap": {
      "description": "Low-cost answers",
      "models": ["backend/model-b", "backend/safe-default"],
      "tags": [],
      "default_model": "backend/safe-default",
      "fallback_model": "",
      "reasoning_effort": "",
      "weights": {"quality": 0.3, "latency": 0.2, "cost": 0.5},
      "category_overrides": {}
    }
  },
  "subjects": [
    {"kind": "client", "name": "chat-ui", "default_profile": "auto", "allowed_profiles": []},
    {"kind": "client", "name": "ide-agents", "default_profile": "auto-coding", "allowed_profiles": ["auto", "auto-coding"]}
  ],
  "model_costs": {"backend/model-a": 4, "backend/model-b": 1}
}
```

This is `docs/examples/routing-profiles.example.json` (and a valid profiles file). Validation (decoder with
`DisallowUnknownFields`; first failure wins, in this order; `field` is the JSON path):

| Field path | Rule |
| --- | --- |
| `version` | `1` (P1 rules, then mapped) or `2` |
| `profiles` | 0 to 100 entries (version 1: 1 to 100); an empty store is valid (no profile, no default, no subject) |
| `profiles.<name>` | name matches `^[a-z0-9][a-z0-9_-]{0,63}$` (invalid names are reported as path `profiles`) |
| `.description` | ≤ 200 characters, no control characters |
| `.models` | 1 to 200, unique, each matches `routingdoc.ModelNamePattern`, none is a profile name |
| `.tags` | ≤ 20, unique, each matches `^[a-z0-9][a-z0-9 _-]{0,63}$` |
| `.default_model` | one of `models` |
| `.fallback_model` | `""` or matches the pattern and is no profile name |
| `.reasoning_effort` | `""`, `minimal`, `low`, `medium`, `high` |
| `.weights.quality`, `.latency`, `.cost` | finite, 0 to 1; sum > 0 (sum failure path `.weights`) |
| `.category_overrides` | keys in `routingdoc.Categories` or matching `^[a-z0-9][a-z0-9_-]{0,39}$` (else path `.category_overrides`); each value `{"models": [...]}` with 1 to 200 unique entries of `models` |
| `default_profile` | `""` or an existing profile |
| `subjects` | ≤ 10000; `(kind, name)` unique |
| `subjects[i].kind` | `client` or `user` |
| `subjects[i].name` | 1 to 128 characters, valid UTF-8, no control characters |
| `subjects[i].default_profile` | an existing profile |
| `subjects[i].allowed_profiles` | ≤ 100 unique existing profiles; when non-empty it contains the default |
| `model_costs` | ≤ 2000; keys match the pattern; values integers 1 to 5 |

**Weights**: one `quality` weight (owner decision O7). Since `benchmark-v2` (owner decision B2) it is the benchmark alone;
tags only break ties. The defaults 1/0/0 are P1's order, with the cost tier between speed and tags.

**Own categories** in `category_overrides`: `PUT` of a profile also refuses a name that is neither built-in nor a stored
own category (`400 invalid_profile`); a file or import accepts it, and a name without a category never matches.

Omitted optional fields take the defaults (`description` `""`, `tags` `[]`, `fallback_model` `""`,
`reasoning_effort` `""`, `weights` 1/0/0, `category_overrides` `{}`). The effective fallback is `fallback_model` or
else `default_model`. Version 1 maps as the spec scenario "Version 1 import" says; P1 D3 uses the same name rules and
limits, so every file P1 accepts maps to a valid version 2 document (spec scenario "Former P1 files"). Messages are
fixed texts (e.g. `must be one of models`) and never echo a value.

### D4 Admin API (decided)

New `cmd/server/routing_handlers.go`; all routes under `/admin/routing/` (admin by the existing `/admin/` rule); JSON;
request bodies limited to 64 KiB (import 4 MiB, `413 {"error":"too_large"}`). Every document, version 1 or 2, from a
file or over HTTP, is at most 4 MiB (4194304 bytes) as received, in addition to the count limits of the table above; the
same size rule applies to the P1 file, so every file P1 accepts can be imported over HTTP. `PUT` and `POST` requests
need `Content-Type: application/json` (parameters allowed), else `415 {"error":"unsupported_media_type"}` before the
body is read, so a cross-site form post cannot reach them without a CORS preflight, which PiPiMink does not grant.

| Method and path | Body | Answers |
| --- | --- | --- |
| `GET /admin/routing/profiles` | | `200 {"profiles":[<profile>...], "default_profile":"auto"}`, sorted by name |
| `GET /admin/routing/profiles/{name}` | | `200 <profile>`, `404` |
| `PUT /admin/routing/profiles/{name}` | profile fields; `name` optional and equal to the path, `is_default` and `updated_at` ignored | `201`/`200 <profile>`, `400` |
| `DELETE /admin/routing/profiles/{name}` | | `204`, `404`, `409 {"error":"in_use","references":[...]}` |
| `PUT /admin/routing/default-profile` | `{"name":"auto"}` or `{"name":""}` | `200 {"default_profile":...}`, `400` |
| `GET /admin/routing/subjects?kind=client` | | `200 {"subjects":[...]}` sorted by kind, name |
| `PUT /admin/routing/subjects` | `{"kind","name","default_profile","allowed_profiles"}` | `201`/`200 <subject>`, `400` |
| `DELETE /admin/routing/subjects?kind=&name=` | | `204`, `404` |
| `GET`/`PUT /admin/routing/model-costs` | `{"costs":{...}}` | `200 {"costs":{...}}`, `400 {"error":"invalid_costs"}` |
| `GET /admin/routing/export` | | `200` version 2 document |
| `POST /admin/routing/import?mode=replace` (or `merge`) | version 1 or 2 document | `200 {"profiles":n,"subjects":n,"costs":n}`, `400` |
| `POST /admin/routing/preview` | D8 | `200`, `400` |
| `GET /admin/routing/gateway-snippet` | query, D9 | `200`, `400` |

A `<profile>` answer is the D3 profile plus `name`, `is_default`, `updated_at` (RFC 3339). A `<subject>` answer adds
`updated_at`. `in_use` references: `{"kind":"default"}` and `{"kind":"subject","subject_kind":"client","name":"…"}`.
Errors: `invalid_profile` / `invalid_subject` / `invalid_document` with `field` and `message`; `not_found`;
`bad_request` for malformed JSON. Merge import: document profiles and subjects replace those of the same key, costs of
the same model; `default_profile` replaces the default only when non-empty. Audit (D11) after each success.

### D5 Seed and snapshot (decided)

- Config (`internal/config/router_profiles.go`): the file is read when `ROUTER_PROFILES_FILE` is set (missing → load
  error) or when `router-profiles.json` exists in the working directory; parsed into a `routingdoc.Document` (version 1
  or 2) and validated; invalid → load error. `ROUTER_SYNC_TOKEN` no longer controls reading. Management also reads
  `ROUTER_DECISION_BUDGET` (same name, default and rule as in the router; SETUP says to set both alike) for the
  snippet's timeout rule and its own call timeout, and the new `ROUTER_URL` (empty, or an `http`/`https` origin without
  user information, path or query; needs `ROUTER_SYNC_TOKEN`, else load error; `http` logs the same warning as
  `ROUTER_MANAGEMENT_URL` in P1, because prompts and the sync token then travel in clear text). Both are reserved names.
- Start (`Run`, after migrations and `loadModelsFromDatabase`, before the listener accepts requests): with a store and a
  file document, `UpdateRouting` with a change that applies the file document only when the state read inside the
  transaction has no profile (so replicas starting together seed once), and logs
  `Routing profiles: seeded from <path>: profiles=<n> subjects=<n>` or
  `Routing profiles: database holds <n> profiles; <path> ignored`. Without a store, the state is the file document.
- In-memory state: the `routingdoc.Document` behind `atomic.Pointer` on the server, for the profile list, exclusions,
  issues, snippet and proxy; replaced after each write and every 30 seconds by a goroutine started in `Run` (constant
  `routingReloadInterval = 30 * time.Second`, stops with the shutdown context). A failed reload keeps the old state and
  logs `Routing profiles: reload failed`.
- **Router snapshot, schema 2** (`internal/routersync`): the builder reads the store itself (`LoadRouting`, reused for 5
  seconds as in P1), not the in-memory state, so all replicas give the same bytes. Fields: `schema` 2,
  `default_profile`; `profiles` with `models`, `default_model`, `reasoning_effort`, `tags`, `weights`,
  `category_overrides`; `subjects` (kind, name, default_profile, allowed_profiles) instead of `clients`; `costs`;
  `categories` and `models` as in schema 1 plus `callout` (boolean: the source rule of P2, so the model may be answered to the gateway).
  Direct models are now listed, with `callout` false, because proxy requests may use them. The size limit stays 16 MiB;
  no profile (empty store) is valid. User subjects bring user names into the snapshot and its file: the same operator,
  mode `0600`, never in a log line, a metric or a record, deleted when the file is too old (P1 D14); SETUP says that the
  router's volume then holds names that are often email addresses. The router reads schema 1 and 2 (1 maps as a version
  1 file; every model has `callout` true); contract files `snapshot-v1.json` (kept) and `snapshot-v2.json`. A write
  reaches every router within 15 seconds under the two conditions of P1 D14 (no failed fetch, at most 5 s for building,
  sending and activating).
- The start-up line of P1 reports profile and subject counts of the state.
- P2 integration: `s.catalogExclusions` returns `cfg.GatewayCatalogExclude` plus every profile name of the state; issues
  (P2 D9) read its profiles and add `fallback_model_not_in_catalog` for an explicit `fallback_model` and
  `fallback_not_allowed` (D9).

### D6 Resolution (normative)

`resolve(snapshot, requested, client, user) -> Result<(profile, resolved_by), Rejection>` in `router/core`:

1. Subject: `user != ""` and a `user` subject named `user` exists → it (`resolvedBy` suffix `user`); else `client != ""`
   and a `client` subject exists → it (`client`); else none.
2. No subject and no default profile → rejection `unknown_client`, **whatever `requested` names** (owner decision O8).
   So deleting a client never widens what it gets. With a default profile an unlisted client may still name any profile;
   SETUP and the API text of the delete say: delete the gateway key first. Mode `proxy` (D7a) skips steps 1 and 2: it
   has no gateway client, and Management has already chosen the profile (D10).
3. `requested` names a profile → if the subject has a non-empty `allowed_profiles` without it → the subject's
   `default_profile`, `resolvedBy` `denied:client` or `denied:user`; else that profile, `resolvedBy` `requested`. A
   denied request is answered inside the caller's own allowlist instead of being rejected: a `403` would make the
   gateway serve the requested virtual model's `failureMode.fallback` to the caller (spike T7, T8), a model that may be
   outside its allowlist. With the router down the gateway does serve that fallback; D9 warns about it.
4. Subject exists → its `default_profile`, `resolvedBy` `subject:client` or `subject:user`.
5. The default profile, `resolvedBy` `default`.

Allowed-profile names that no longer exist are ignored. Table test (`router/core/tests/resolve.rs`), snapshot:
profiles `auto`, `auto-coding`, `auto-premium`; client `c1` default `auto` allowed `[auto, auto-coding]`; client `c2`
default `auto-coding`; user `u1` default `auto-premium`.

| requested | client | user | default | Result |
| --- | --- | --- | --- | --- |
| `auto-coding` | `c1` | | | `auto-coding`, `requested` |
| `auto-premium` | `c1` | | | `auto`, `denied:client` |
| `auto-premium` | `c2` | | | `auto-premium`, `requested` |
| `gpt-x` | `c2` | | | `auto-coding`, `subject:client` |
| `gpt-x` | `c1` | `u1` | | `auto-premium`, `subject:user` |
| `gpt-x` | `c1` | `u9` | | `auto`, `subject:client` |
| `gpt-x` | `nobody` | | `auto` | `auto`, `default` |
| `gpt-x` | `nobody` | | `""` | rejection `unknown_client` |
| `auto-coding` | `nobody` | | `""` | rejection `unknown_client` |
| `auto-coding` | `nobody` | | `auto` | `auto-coding`, `requested` |
| `auto-premium` | `c1`, deleted before | | `""` | rejection `unknown_client` |

`POST /v1/route` maps `unknown_client` to `403 {"error":"unknown_client"}` and the P1 rejection counter. A `denied:*`
resolution is a normal decision with the subject's default profile (row `profile` = that profile, `requested_model` =
the requested name) and increments `pipimink_router_not_allowed_total` (router metric, counter, no labels,
pre-initialised at 0; also in the heartbeat counters of P1 D16 as `not_allowed`). The request's `user` field (string or
null, else `400`; the 128-character and control-character rule of P1 D4) is read only for step 1; it is never logged,
stored or put into a metric label.

### D7 Candidates and scoring (normative)

`candidates(profile, category, snapshot, callout: bool)` in `router/core`, in this order:

1. **Base** (hard): names in the profile's `models` that the snapshot lists and, when `callout` is true, whose `callout`
   is true.
2. **Category override** (hard): when the profile has one for the category, only its models. It is the operator's
   explicit restriction, like the allowlist, and is not lifted when none of its models is available or measured: then
   the answer is the `default_model` with cause `no_evidence`.
3. **Evidence level** (P1 D6): a higher level ranks before a lower one, whatever tags and weights say.
4. **Score** within the same level, with P1's rounds.

A model outside `models` is never a candidate, whatever its self-assessed tags say. `default_model` need not be in an
override.

Score: `B`, `h` and the latency exactly as P1 D6; `L = 1 − (l − min) / (max − min)` over the candidates of the level
with a known latency, `0` when unknown, so a missing value never helps, and `0.5` for the known ones when `max == min`;
`C = (5 − tier) / 4` for a model with a tier, else `0.5`; weights `w = weights / (quality + latency + cost)`;
`S = wq·B + wl·L + wc·C`. The rounds of P1 D6 run with `S` for `B`, and **equal to the best** is
`S(best) − S(m) ≤ wq · min(0.10, sqrt(h(best)² + h(m)²)) + 1e-9`. Inside a round, in this order: speed (1.2 times the
fastest), **cost** (the highest `C`), **benchmark again** (P1 step 4, with `B`, not `S`; its fixed set is what speed and
cost left), **profile tags** (when any is left whose lower-cased `strengths` contain one of the profile's tags as a
substring, only those), P1's tags, name.

- **Profile tags** come from the self interview. So they order only models that benchmark, speed and cost leave equal.
  Under **any** weights neither they nor P1's tags lift a model over *any* one left after speed and cost whose benchmark
  is better by P1's rule (`benchmark-v2` B2). Speed and cost may, when the operator gives them weight: that is his
  explicit wish. Example: weights 1 / 0.3 / 0, `m-a` 0.90 and 1100 ms, `m-b` 0.60, 1000 ms and the tag, margins 0.04:
  `S` is 0.692 for both, and `m-a` wins by `benchmark`. P1's fourth chain gives the same rank with these weights and
  with its tag as profile tag.
- **`quality` 0** is legal. Then latency and cost order the models of one evidence level, and the benchmark decides only
  where they leave a tie; it still decides which level a model has, so an unmeasured model still does not win.
- **The cost signal** (approved as Q1) orders models of one level: always as tie-break after speed, and as part of `S`
  only with a cost weight.

When no candidate has evidence the answer is the `default_model` (`no_evidence`). Every default answer keeps P1's
invariant: when the `default_model` is not listed, or for the gateway has `callout` false, the answer is
`503 no_safe_default`. `score` in the reason is `S`; `b=<B>`, `l=<L>` and `c=<C>` follow `ms=` only when the latency or cost weight is above 0.
`decided` gains `cost` and `profile_tags` for these steps; when the runner-up was not equal to the best, it is the part
with the largest weighted lead (`benchmark`, `latency`, `cost`; equal leads in this order). Default answers use the
resolved profile's `reasoning_effort`. With default weights and no cost tier and no profile tags the rank equals P1's
(spec "P1 equivalence").

### D7a Internal modes of `POST /v1/route` (normative)

Management may call the router with `ROUTER_SYNC_TOKEN` as bearer token (current or previous). Only then the body field
`mode` is read: `proxy` or `preview`; anything else, a missing `mode` included, is `400`. With `ROUTER_TOKEN` the field
is ignored like any unknown field, so a gateway can never reach an internal mode.

| `mode` | `callout` | Record and decision metrics | Answer |
| --- | --- | --- | --- |
| `proxy` | false | none (Management writes its own proxy row) | as for the gateway |
| `preview` | body field `callout` (boolean, default true) | none | plus `detail` |

`detail`: `snapshot_etag`, `profile`, `resolved_by`, `category`, `outcome` (`scored`, `default`, `rejected`),
`rejection`, `default_cause` and `candidates` with `model`, `evidence`, `score`, `benchmark` (or `null`), `margin`,
`tags`, `latency`, `cost`, `results`, `last_run_at`, sorted by rank. In `preview` an unknown client is a `200` with
outcome `rejected`. No new path and no new token: the sync token already opens the whole snapshot, so this adds only
computation. In mode `proxy` the profile is the one `requested` names, also without a default profile; a name that is
no profile in the router's snapshot is `403 unknown_client`, and Management then goes on as for any failure (D10).
Management calls with a timeout of `ROUTER_DECISION_BUDGET` + 300 ms, follows no redirect, ignores proxy
variables of the environment, reads at most 1 MiB and, on a `401`, tries once with `ROUTER_SYNC_TOKEN_PREVIOUS` when set
(rotation).

### D8 Preview (decided)

`POST /admin/routing/preview`, body `{"prompt": "...", "system": "", "requested": "", "client": "", "user": ""}`;
`prompt` 1 to 16384 bytes (else `400 {"error":"bad_request"}`), others optional strings ≤ 16384 bytes. Management sends
it as a system and a user message in mode `preview` (`callout` true when a gateway provider exists). Answer:

```json
{
  "profile": "auto",
  "resolvedBy": "subject:client",
  "category": "coding",
  "outcome": "scored",
  "rejection": "",
  "defaultCause": "",
  "model": "backend/model-b",
  "reasoningEffort": "",
  "reason": "category=coding evidence=category candidates=3 score=0.80 margin=0.04 ms=840 decided=benchmark",
  "snapshotCurrent": true,
  "candidates": [
    {"model": "backend/model-b", "evidence": "category", "score": 0.8, "benchmark": 0.8, "margin": 0.04, "tags": 1,
     "latency": 0.8, "cost": 0.5, "results": 20, "lastRunAt": "2026-12-01T08:00:00Z"}
  ]
}
```

`snapshotCurrent` is false while the router has not fetched the latest state (`snapshot_etag` differs from Management's
own). Without `ROUTER_URL` the answer is `503 {"error":"router_not_configured"}`, when the router does not answer
`503 {"error":"router_unavailable"}`. A preview writes no row, metric or log line beyond the request line.

### D9 Gateway snippet generator (normative)

`GET /admin/routing/gateway-snippet` query parameters (each invalid value → `400 {"error":"invalid_parameter",
"parameter":"<name>"}`):

| Parameter | Default | Rule |
| --- | --- | --- |
| `profile` (repeatable) | all profiles, sorted | each an existing profile; with no profile in the store → invalid |
| `host` | `http://pipimink-router:8090` | `^https?://[A-Za-z0-9][A-Za-z0-9.-]{0,252}(:[0-9]{1,5})?$` |
| `timeout` | `1s` | Go duration, whole milliseconds, `> ROUTER_DECISION_BUDGET` and `≤ 10s` |
| `cacheTtl` | `10m` | Go duration, whole seconds, `0` (no cache block) or `1s` to `24h` |
| `sessionHeader` | `x-session-id` | `^[a-z0-9][a-z0-9-]{0,63}$` |
| `user` | `false` | `true` or `false` |
| `fallback` | `true` | `true`, or `false` (no `failureMode` block: the gateway refuses the request when the router refuses or fails) |

Durations are written as the largest whole unit: `<n>h`, `<n>m`, `<n>s`, else `<n>ms` (`10m`, `1s`, `1500ms`). A model
name is written plain when it matches `^[A-Za-z0-9][A-Za-z0-9._/-]*$`, else in single quotes (the name pattern excludes
`'`). Output, built with `strings.Builder` (no YAML library, so the quoting stays exact), `<h>` = `sessionHeader`:

```text
# Generated by PiPiMink for agentgateway v1.8.1. Review before use.
# Every gateway API key that may request these models needs the metadata field "client".
# A fallback answers every key that can request its model whenever the router refuses or fails. Check it for all of them.
# The cache keeps a decision for its ttl, also after a change in PiPiMink. Use cacheTtl=0 when changes must act at once.
llm:
  virtualModels:
    - name: <profile>
      routing:
        callout:
          host: <host>/v1/route
          policies:
            http:
              requestTimeout: <timeout>
            backendAuth:
              key: $PIPIMINK_ROUTER_TOKEN
          body: '{"messages": llmRequest.messages, "requested": llmRequest.model, "client": apiKey.client, "session": ("<h>" in request.headers ? request.headers["<h>"] : "")<user>}'
          transformation:
            model: callout.body.model
            reasoning_effort: callout.body.reasoning_effort      <- only when the profile sets reasoning_effort
          failureMode:                                            <- block only when fallback=true
            fallback: <effective fallback>
          cache:                                                  <- block only when cacheTtl > 0
            key:
              - apiKey.client
              - apiKey.user                                       <- only when user=true
              - 'request.headers["<h>"]'
            ttl: <cacheTtl>
```

`<user>` is `, "user": (has(apiKey.user) ? apiKey.user : "")` when `user=true`, else empty. With `user=true` the
unguarded `apiKey.user` keys the cache per gateway-verified user, so users who share one `client` never share a
decision; a key without `user` metadata is then not cached (like a request without the session header). The marked lines
are written without the `<-` notes. Entries follow each other under `virtualModels:` in profile order; the text ends
with one newline. With defaults and a single profile `auto` whose effective fallback is `backend/safe-default`, the
parsed value of `llm.virtualModels` equals that of P1's `docs/examples/agentgateway-callout.yaml` (parsed with
`go.yaml.in/yaml/v3`, so comments, indentation and the blocks between do not matter). Warnings (sorted by kind, profile,
model, subject): `fallback_not_in_catalog` (profile, model) when the catalog is known (P2) and the effective fallback is
not in it; `fallback_not_allowed` (profile, model, subject); `fallback_reachable_by_denied` (profile, model, subjects);
`catalog_unknown` when a gateway provider exists but no refresh succeeded; `no_gateway_provider`;
`user_metadata_required` when `user=true`. With `fallback=false` the three `fallback_` warnings are left out.

The gateway serves the fallback `F` of profile `p` to **every key that can request `p`** whenever the router refuses or
does not answer. Which keys can, only the gateway knows (`allowedModels`). `routingdoc.FallbackIssues(doc)` (also
catalog issues, D5) therefore reports both groups. A model is allowed for a subject when it is in `models` of a profile
the subject may use (its `allowed_profiles`, or every profile when that list is empty).

- `fallback_not_allowed`: when `F` is in no profile's `models`, one issue with `subject` `""`; otherwise one per subject
  whose non-empty `allowed_profiles` contains `p` and for which `F` is not allowed, with `subject` `<kind>:<name>`.
- `fallback_reachable_by_denied`: one per profile, with the number of `subjects` whose non-empty `allowed_profiles`
  lacks `p` and for which `F` is not allowed. They get `F` when their gateway key can request `p` and the router refuses
  or does not answer.

PiPiMink cannot see keys of unlisted clients, so the operator still has to check those (SETUP, P1 D12).

### D10 Proxy mode (decided; owner question Q5)

Proxy mode asks the same router (P1 D20, owner decision O3). New helper
`s.proxyProfile(requestedModel string, explicit bool) (routingdoc.Profile, bool)`; it returns no profile when
`ROUTER_URL` is empty, so **without a router every proxy endpoint keeps the present LLM selector**:

- `/v1/chat/completions`: a `model` that is a registry model keeps today's direct path; a `model` that is a profile
  name → that profile; otherwise (today's auto-route) → the default profile when set, else the legacy selector.
- `/chat`, `/api/chat`, `/api/generate`: the default profile when set, else the legacy selector.
- With a profile: Management posts to the router in mode `proxy` with `requested` = the profile name, `client` and
  `user` empty, and `messages` from the request (`/chat`: its `messages` or else its `message` as one user message;
  `/api/generate`: `system` and `prompt` as a system and a user message). The router builds the decision input, so the
  same messages with the same candidates get the same model on both paths.
- Management checks that the answered model is in the profile's `models` (or is its `default_model`) and available. On a
  timeout, a connection error, a status other than `200` or an answer outside the profile it uses `default_model` when
  that model is available, else it answers `503` in the error form of the endpoint. Both log one line with the cause and
  count `pipimink_router_proxy_fallback_total` (no labels). It never falls back to the LLM selector or to a model
  outside the profile.
- The chosen model is forwarded exactly as a legacy decision would be; the row has source `proxy`, `profile`, evaluator
  `router` and the existing prompt fields of proxy rows.
- `handleOpenAIModels` appends each profile name (sorted) as `{"id":<name>,"object":"model","created":<as today>,
  "owned_by":"pipimink"}` after the models when `ROUTER_URL` is set; with no profiles or no router the output is
  unchanged.

### D11 Audit (decided)

After each successful write: `SaveAuditEntry` with a new UUID, `Actor` = the caller's user id (`admin:api-key` for the
admin key), `Action` one of `routing.profile.put`, `routing.profile.delete`, `routing.default.put`,
`routing.subject.put`, `routing.subject.delete`, `routing.costs.put`, `routing.import`, `Target` the profile name, the
subject as `<kind>:<name>`, `costs`, or `replace` / `merge`, `Details` counts only. An audit failure is logged and does
not fail the write. The seed at start writes no audit entry.

### D12 Docs (decided)

`SETUP.md` section "Routing profiles" after the P2 section: profile fields and defaults, weights and the cost tier
meaning (quality-first by default), the order override, evidence, tags, score (D7), resolution order, gateway keys'
`allowedModels` as the authority over which virtual model, and so which `failureMode.fallback`, a key reaches;
`allowed_profiles` limits the profile PiPiMink decides with (a request for another profile is answered from the
subject's default profile), so keep both aligned and heed the two `fallback_` warnings; per-user subjects only with
gateway key metadata `user` (the snippet then keys the cache per user), the API table and its JSON content type, import
and export, the seed rule, the 30-second propagation and the database lock that serialises writes across replicas, the
15 seconds until a healthy router has a change and the gateway cache that comes on top, deleting a client (gateway key
first), the names in the router's snapshot file, preview, the snippet generator and its parameters, `ROUTER_URL` and
proxy mode behaviour with and without a router; `allowed_profiles` does not apply in proxy mode, where every caller who
may chat can name any profile, as he can name any registry model today. `docs/examples/routing-profiles.example.json`
(D3). Swagger annotations on every new handler, regenerated `docs/`. `CHANGELOG.md` under `[Unreleased]`.

### D13 Profiles in the entries document (M1; `dev-seed` D2)

The entries document of `dev-seed` gets two optional sections. `routing` is the version 2 document of D3, unchanged, with
subjects of kind `client` only; a `user` subject makes the document invalid. `routing_models` names placeholders:

```json
{ "routing_models": { "example-strong": {"any_of": ["opus", "gpt"]}, "example-small": {"any_of": ["haiku", "mini"]} },
  "routing": { "version": 2, "default_profile": "", "profiles": {}, "subjects": [], "model_costs": {} } }
```

- **Binding.** A name of `routing_models` may stand wherever `routing` names a model: `models`, `default_model`,
  `fallback_model`, the models of `category_overrides` and the keys of `model_costs`. It follows the model name pattern
  and the `any_of` rules of `dev-seed` D2. Names are bound in alphabetical order to enabled models; a later one skips a
  model an earlier one has, so a profile never lists a model twice. The document is checked by D3 before and after
  binding. Names outside `routing_models` are real model names and are not compared with the catalog, as in D4.
- **Without a match** each profile and cost tier that uses the placeholder is skipped (`no_model`); a client whose
  default or allowed profile is then neither stored nor in the document's applied part is skipped (`no_profile`).
  Profiles are bound and applied first; a named default profile that is then neither stored nor applied is skipped the
  same way, and the rest applies. The seed tries them again after the next reload of the models or when a model is
  switched on. Nothing half-bound is stored.
- **Keys**: profile name, client name, model name of a cost tier, and one key for the default profile. The position of a
  private profile in a report (`dev-seed` D7) is its place in the alphabetical order of the keys. The seed remembers
  them in `seeded_entries` like all entries, a cost tier under its placeholder name, so a later and better match does
  not add a second tier.
- **`add`**: only missing profiles, clients and tiers; `default_profile` only when none is set. **`overwrite`**: also those
  of the same key; `default_profile` only when the document names one. Neither deletes: profiles, clients, tiers and
  all user subjects that the document does not name stay. The result must pass D3 and the snapshot limit (D2) as a whole,
  else `400 invalid_document` or `snapshot_too_large` and nothing of the import is written.
- **Export** writes `routing` from the store with real names, without user subjects and without `routing_models`.
- The Swagger text of the import says that it can set the default profile, which opens the router to clients nobody
  listed.
- `GET /admin/routing/export` and `POST /admin/routing/import` stay as in D4, with user subjects and with `replace`.
- The store gets `UpdateRoutingTx`, the body of `UpdateRouting` on a given transaction, so import and seed stay one
  transaction. After the commit the in-memory state is replaced as after every write.
- Order at start: the profiles file (D5), then the examples. An instance whose store holds only examples ignores a profiles
  file that is added later, as the log line of D5 says.
- **Examples**: profiles `example-balanced` and `example-fast` over both placeholders, client `example-app` (default
  `example-balanced`, both allowed), one cost tier per placeholder. They set no default profile, because it would open the
  router to clients nobody listed.

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `internal/routingdoc/profile_test.go`, `document_test.go` (new) | D3 table, defaults, example document, version 1 mapping, former P1 files, empty document |
| `internal/routingdoc/categories_test.go` (new) | `Categories` equals the benchmark categories plus `general` |
| `internal/routingdoc/snippet_test.go` (new) | parsed comparison with the P1 example, options incl. the `apiKey.user` cache key and `fallback=false`, duration and quoting rules, YAML parse, both fallback issues |
| `router/core/tests/resolve.rs` (new) | D6 table |
| `router/core/tests/candidates.rs` (new) | `callout` rule, tag order on both paths, tags never add a model, benchmark and evidence before tags, own category, overrides and the unavailable pin |
| `router/core/tests/score.rs` (extended) | P1 equivalence over 500 snapshots, default weights 1/0/0, quality 0, cost weight, evidence before cost, allowlist property with tags and overrides |
| `router/core/tests/snapshot.rs`, `internal/routersync/snapshot_test.go` (extended) | schema 2 contract file on both sides, schema 1 still loads |
| `router/service/tests/profiles.rs` (new) | `user`, denied profile, deleted client, default model not served, change within 15 s, allowlist property, modes and their tokens, no record in a mode |
| `internal/config/router_profiles_test.go`, `router_config_test.go` (extended) | version 2 file, missing default file, explicit missing file, bad budget and bad `ROUTER_URL` |
| `internal/database/routing_store_sqlmock_test.go` (new), `routing_store_live_test.go` (new, PostgreSQL), `migrate_*` (updated, latest version 6) | advisory lock, read and replace in one transaction, rollback on a failing change, one default, round trip, two concurrent updates both kept, migration |
| `cmd/server/routing_handlers_test.go` (new; mock embedding `*MockDB` with `routingStore`) | every endpoint and error code incl. `415`, in-use, last profile deleted, audit, preview |
| `cmd/server/routing_seed_test.go` (new) | seed once, ignore later, invalid file |
| `internal/entries/routing_test.go`, `cmd/server/entries_routing_test.go`, `cmd/server/entries_routing_live_test.go` (new) | D13: binding, deferred seed, add and overwrite, move between two databases |
| `cmd/server/proxy_profiles_test.go` (new) | stub router: profile as model name, default profile on `/chat` and Ollama, router down with and without an available default, answer outside the profile, no `ROUTER_URL`, `/v1/models` |
| `cmd/server/routing_privacy_test.go` (new) | log-privacy delta |
| `cmd/server/gateway_catalog_test.go` (extended) | profile names excluded, issues from stored profiles |

## Owner decisions (plan gate)

The specs are written for the recommended option of each. Q1 to Q5 are answered (Approval); O7 and O8 came with the
re-plan, the table is in `router-decision-api`.

- **Q1 Cost signal**: (A, recommended) an admin-set cost tier 1 to 5 per model name, cost weight 0 by default; (B) no
  cost term in 2.0 (`auto-cheap` only by its allowlist); (C) prices per million tokens entered per model.
- **Q2 Per-user profiles**: (A, recommended) user subjects from the gateway key metadata field `user`, opt-in in the
  snippet, client otherwise; (B) clients only in 2.0.
- **Q3 Resolution order**: (A, recommended) a requested profile name wins (the gateway already checked the key may
  request it), limited by `allowed_profiles`; (B) the subject's default always wins and `requested` only picks among
  `allowed_profiles`.
- **Q4 File and database**: (A, recommended) the file seeds an empty store once and stays the import format; (B) the
  file wins at every start ("configuration as code") and the write API answers `409` while a file is configured.
- **Q5 Proxy mode**: (A, recommended) profiles apply when the request names a profile or a default profile is set,
  else the legacy LLM selector; (B) proxy mode always uses profiles and the legacy selector is removed in 2.0. Since the
  re-plan the first part needs a configured router; that refinement is O3 of `router-decision-api`.
- **O7 Weights** (owner, 2027-01-01): one quality weight per profile (D3, D7). Its ratio of benchmarks to tags was 2:1;
  `benchmark-v2` B2 replaces that part.
- **O8 Unlisted client** (owner, 2027-01-01): without a default profile it is always refused, whatever it requests (D6).
  It applies to gateway clients only: in mode `proxy` the profile named by the request applies, also without a default
  profile (D7a; confirmed by the owner on 2027-01-01).
  This narrows Q3, which still holds for subjects and when a default profile is set.

## Risks / Trade-offs

- [Cost weighting against the project's quality-first rule] → cost weight is 0 by default and requested explicitly by
  issue #152; SETUP says so.
- [`has(apiKey.user)` and the `user` metadata path were not verified by the spike] → `user=false` by default, warning
  `user_metadata_required`, owner check in Handoff.
- [Tags as a selection signal from self-assessed LLM output] → tags only break ties among the admin-chosen `models` and
  never outrank benchmark evidence; on the
  callout only gateway catalog models (`callout` true); the preview shows the candidates; profiles without tags behave
  as P1.
- [The gateway serves a virtual model's fallback to every caller whenever the router does not answer] → denied requests
  are answered from the caller's default profile instead of a `403`; two warnings name fallbacks that leave a caller's
  allowlist, denied callers included; `fallback=false` fails closed; the gateway checks only the requested name.
- [30-second propagation to other replicas] → admin edits are rare; writes are serialised by a database lock, so
  none is lost; documented.
- [Proxy and preview depend on a second process] → the proxy answers with the profile's default model and counts it;
  without `ROUTER_URL` nothing changes.
- [Whole-state replacement per write] → bounded state size; one transaction; the state is replaced only after commit.
- [Proxy behaviour changes once a default profile is set] → deliberate (both modes decide the same way); without
  profiles nothing changes; owner question Q5.
- [Gateway cache scope per virtual model and the `apiKey.user` key were not verified by the spike] → mandatory owner
  check before the release (Handoff); until it passes, SETUP recommends `cacheTtl=0` with more than one virtual model.

## Approval

- Plan gate: Q1 A (cost tier 1 to 5), Q2 A (per-user subjects only from gateway-verified key metadata `user`), Q3 A
  (a requested profile wins), Q4 A (the file seeds an empty store only), Q5 A (proxy uses profiles when named or a
  default is set): orchestrator recommendation, confirmed by the owner 2026-12-10T12:24Z.
- Plan review round 1 folded in: `internal/routingdoc` against an import cycle (D1a), writes under a database lock
  (D2), empty store (D3), P1 files stay valid (D3), JSON content type (D4), budget validated without the token (D5), a
  denied requested profile answered from the caller's default profile (D6), tags only narrow and callout candidates
  stay in the gateway source (D7), per-user cache key and `fallback_not_allowed` (D9), one decision input on both paths
  (D10), deltas for `Router configuration at start` and `Proxy mode unchanged`.
- Re-plan for the Rust router: the answers Q1 to Q5 stay. Replaced: the Go package `internal/routing` with its scorer,
  the in-process proxy decision, the tie-breaker and the immediate effect of a write on the callout (now within 15
  seconds), the byte comparison of the snippet, tags and overrides before evidence (now D7). The owner answered O3, O7
  and O8 on 2027-01-01; his merge of the planning pull request is the approval.

## Migration Plan

Deploy the new router image first (it reads snapshot schema 1 and 2), then Management: migration 6 runs at start (or
`pipimink migrate` first when `DATABASE_MIGRATE_ON_START=false`). An existing P1 profiles file seeds the empty store at
the first start, so callout decisions continue unchanged (default weights keep P1's order). Rollback: previous Management
image first, then the router; Management ignores the new tables and reads the profiles file again (a file that was
converted to version 2 must be replaced by a version 1 file or an export converted back by hand; SETUP notes it).

## PR text

```markdown
Title: docs(openspec): plan routing-profiles (plan only)

## Description

Plan-only OpenSpec change `routing-profiles`, phase P3 of #152: routing profiles named after gateway virtual models
(`auto`, `auto-coding`, `auto-cheap`) with allowed models and tags, quality/latency/cost weights (quality-first by
default, keeping P1's order), default and fallback model and category overrides; per-client and optional per-user
defaults from gateway-verified identity; storage in the database with an admin API, import and export, the P1 file as
seed; a side-effect-free decision preview; a gateway snippet generator for agentgateway v1.8.1 with the mandatory
fallback, auth, timeout, quoted CEL and per-client cache key; proxy mode deciding with the same profiles. Depends on
`router-decision-api` and `gateway-catalog`. Implementation is a later, separately run autonomous build. No code.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none in this PR (planned: additive migration 6, three new tables)
- HTTP API: none in this PR (planned: /admin/routing/* endpoints; `user` on POST /v1/route, a not-allowed profile
  answered from the caller's default profile; profile names in GET /v1/models)
- Environment variable names: none (planned: ROUTER_URL; ROUTER_PROFILES_FILE becomes a seed and import file)
- providers.json fields: none
- Docker image: none

## How Was This Tested?

openspec validate --all --strict; markdownlint; public text check and secret grep print 0.
```
