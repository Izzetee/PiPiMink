# Design: routing-profiles (plan only)

## Context

See proposal.md for the why. This change is **plan only**: the implementation is a later, separately run autonomous
build project that works from this change alone. Decisions below are normative where marked; the builder does not
re-decide them.

**Dependencies:** P1 `router-decision-api` and P2 `gateway-catalog` are merged before this build starts, and both are
archived before this change is archived (its MODIFIED deltas target their specs).

State the build starts from (after P1 and P2):

- `internal/config/router_profiles.go` loads the version 1 profiles file into `cfg` when `ROUTER_TOKEN` is set;
  `internal/routing` has the decision input, the classifier (P1 D5) and the scorer (P1 D6:
  `S = 0.6·B + 0.3·T + 0.1·L`); `cmd/server/router_handlers.go` resolves the profile by `client`, filters candidates
  (`Available()` from P2), runs the budgeted decision through `s.routeDecide`, the optional tie-breaker (P1 D7) and
  writes callout rows (`source`, `client`, `profile`, …).
- P2: the gateway provider (`config.GatewayProvider`), `config.ModelNamePattern`, the refresher with the function
  field `s.catalogExclusions`, the catalog status with issues computed from the P1 file's profiles.
- Proxy: `handleOpenAIChatCompletions` forwards a known registry model directly and auto-routes otherwise through
  `DecideModelBasedOnCapabilities`; `/chat` and the Ollama chat and generate handlers always auto-route;
  `handleOpenAIModels` lists available registry models.
- `MockDB` in `cmd/server/handlers_test.go` covers `DatabaseInterface`; audit entries exist (`SaveAuditEntry`,
  `AuditEntryRow{ID, Timestamp, Actor, Action, Target, Details, Reason}`).

## Goals / Non-Goals

**Goals:** profiles editable without a restart and without a database read per decision; the default configuration
decides exactly as P1; the answer never leaves the resolved profile's candidates; a generated gateway snippet that
cannot miss the spike's mandatory parts; proxy mode and gateway path decide the same way; every behaviour has a named
test; existing tests stay unchanged.

**Non-Goals:** console screens, `ROUTING_MODE`, price data, per-category weights (see proposal, Out of scope).

## Decisions

### D1 Plan only, three build milestones (decided)

**M1** store and API: migration 4, types and validation, the database store, snapshot and reloader, profile, default,
subject, cost, import and export endpoints, seed, audit, P2 exclusions and issues. **M2** decisions: resolution with
`requested`, `user` and allowed profiles, weighted scoring with cost, tag candidates and category overrides in
`POST /v1/route`, the new rejection, preview. **M3** snippet generator, proxy mode, `/v1/models`, docs. Each is one PR;
M2 depends on M1, M3 on M2.

### D2 Storage (normative)

`internal/database/migrations/sql/00004_routing_profiles.sql`:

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
    LoadRouting() (routing.Document, error)
    ApplyRouting(doc routing.Document) error // replaces the whole state in one transaction
}
```

Every write endpoint does: lock `s.routingWriteMu`; `LoadRouting`; apply the change to the loaded document in memory;
`routing.ValidateDocument`; `ApplyRouting`; rebuild the snapshot; write the audit entry; unlock. `ApplyRouting` runs in
one transaction: `DELETE FROM routing_subjects`, `DELETE FROM routing_profiles`, `DELETE FROM routing_model_costs`,
then inserts all rows (profiles first). The state is small (≤ 100 profiles, ≤ 10000 subjects, ≤ 2000 costs), so whole
replacement keeps one code path for single writes, import and seed. Across replicas the last writer wins (admin edits
are rare; noted in SETUP). The interface is asserted from `s.db` (`s.db.(routingStore)`), so `MockDB` and existing
tests stay unchanged; without it the routing endpoints answer `503 {"error":"store_unavailable"}` and the snapshot
comes from the profiles file (P1 behaviour).

### D3 Document and validation (normative)

Package `internal/routing`, file `profile.go` and `document.go`. JSON field names are snake_case as in the P1 file.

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
      "weights": {"quality": 0.9, "latency": 0.1, "cost": 0},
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
| `profiles` | 1 to 100 entries |
| `profiles.<name>` | name matches `^[a-z0-9][a-z0-9_-]{0,63}$` (invalid names are reported as path `profiles`) |
| `.description` | ≤ 200 characters, no control characters |
| `.models` | 1 to 200, unique, each matches `config.ModelNamePattern`, none is a profile name |
| `.tags` | ≤ 20, unique, each matches `^[a-z0-9][a-z0-9 _-]{0,63}$` |
| `.default_model` | one of `models` |
| `.fallback_model` | `""` or matches the pattern and is no profile name |
| `.reasoning_effort` | `""`, `minimal`, `low`, `medium`, `high` |
| `.weights.quality`, `.latency`, `.cost` | finite, 0 to 1; sum > 0 (sum failure path `.weights`) |
| `.category_overrides` | keys are benchmark categories or `general` (else path `.category_overrides`); each value `{"models": [...]}` with 1 to 200 unique entries of `models` |
| `default_profile` | `""` or an existing profile |
| `subjects` | ≤ 10000; `(kind, name)` unique |
| `subjects[i].kind` | `client` or `user` |
| `subjects[i].name` | 1 to 128 characters, valid UTF-8, no control characters |
| `subjects[i].default_profile` | an existing profile |
| `subjects[i].allowed_profiles` | ≤ 100 unique existing profiles; when non-empty it contains the default |
| `model_costs` | ≤ 2000; keys match the pattern; values integers 1 to 5 |

Omitted optional fields take the defaults (`description` `""`, `tags` `[]`, `fallback_model` `""`,
`reasoning_effort` `""`, `weights` 0.9/0.1/0, `category_overrides` `{}`). The effective fallback is `fallback_model` or
else `default_model`. Version 1 maps as the spec scenario "Version 1 import" says. Messages are fixed texts (e.g.
`must be one of models`) and never echo a value.

### D4 Admin API (decided)

New `cmd/server/routing_handlers.go`; all routes under `/admin/routing/` (admin by the existing `/admin/` rule); JSON;
request bodies limited to 64 KiB (import 1 MiB, `413 {"error":"too_large"}`).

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
  error) or when `router-profiles.json` exists in the working directory; parsed into a `routing.Document` (version 1 or
  2) and validated; invalid → load error. `ROUTER_TOKEN` no longer controls reading.
- Start (`Run`, after migrations and `loadModelsFromDatabase`, before the listener accepts requests): with a store,
  `LoadRouting`; when it has no profile and a file document exists, `ApplyRouting(file)` and log
  `Routing profiles: seeded from <path>: profiles=<n> subjects=<n>`; when both exist, log
  `Routing profiles: database holds <n> profiles; <path> ignored`. Without a store, the snapshot is the file document.
- Snapshot `routing.Snapshot` (profiles by name, default name, subjects by `kind+"\x00"+name`, costs by model) behind
  `atomic.Pointer` on the server; built from the document; rebuilt after each write and every 30 seconds by a goroutine
  started in `Run` (constant `routingSnapshotReloadInterval = 30 * time.Second`, stops with the shutdown context). A
  failed reload keeps the old snapshot and logs `Routing profiles: reload failed`.
- `routerStatusLine` reports profile and subject counts of the snapshot.
- P2 integration: `s.catalogExclusions` returns `cfg.GatewayCatalogExclude` plus every snapshot profile name; issues
  (P2 D9) read the snapshot's profiles and add `fallback_model_not_in_catalog` for an explicit `fallback_model`.

### D6 Resolution (normative)

`routing.Resolve(snap, requested, client, user string) (profileName, resolvedBy string, rejection string)`:

1. Subject: `user != ""` and a `user` subject named `user` exists → it (`resolvedBy` suffix `user`); else `client != ""`
   and a `client` subject exists → it (`client`); else none.
2. `requested` names a profile → if the subject has a non-empty `allowed_profiles` without it → rejection
   `profile_not_allowed`; else that profile, `resolvedBy` `requested`.
3. Subject exists → its `default_profile`, `resolvedBy` `subject:client` or `subject:user`.
4. `snap.Default != ""` → it, `resolvedBy` `default`.
5. Rejection `unknown_client`.

Allowed-profile names that no longer exist are ignored. Table test (`internal/routing/resolve_test.go`), snapshot:
profiles `auto`, `auto-coding`, `auto-premium`; client `c1` default `auto` allowed `[auto, auto-coding]`; client `c2`
default `auto-coding`; user `u1` default `auto-premium`.

| requested | client | user | default | Result |
| --- | --- | --- | --- | --- |
| `auto-coding` | `c1` | | | `auto-coding`, `requested` |
| `auto-premium` | `c1` | | | rejection `profile_not_allowed` |
| `auto-premium` | `c2` | | | `auto-premium`, `requested` |
| `gpt-x` | `c2` | | | `auto-coding`, `subject:client` |
| `gpt-x` | `c1` | `u1` | | `auto-premium`, `subject:user` |
| `gpt-x` | `c1` | `u9` | | `auto`, `subject:client` |
| `gpt-x` | `nobody` | | `auto` | `auto`, `default` |
| `gpt-x` | `nobody` | | `""` | rejection `unknown_client` |
| `auto-coding` | `nobody` | | `""` | `auto-coding`, `requested` |

`POST /v1/route` maps `profile_not_allowed` and
`unknown_client` to `403 {"error":"<reason>"}` and the P1 rejection counter. The request's `user` field (string or
null, else `400`) is read only for step 1; it is never logged, stored or put into a metric label.

### D7 Candidates and scoring (normative)

`routing.Candidates(p Profile, category string, models map[string]models.ModelInfo, gatewaySource string, callout bool, profileNames map[string]bool) []string`:

- explicit = names in `p.Models` that exist in `models`, are `Available()` and whose `Tags` parse as a JSON object;
- tagged (only when `p.Tags` is non-empty) = names in `models` that are available, have object tags, are no profile
  name, and whose lower-cased `strengths` strings contain any tag as a substring; when `callout` is true only names
  whose `Source == gatewaySource` (no gateway provider → no tagged candidates on the callout);
- union, sorted by name; when `p.CategoryOverrides[category]` exists and its intersection with the union is non-empty,
  the result is that intersection.

Scoring in `internal/routing/score.go`: `B`, `T`, `L` exactly as P1 D6; `Q = (2·B + T) / 3`;
`C = (5 − tier) / 4` for a tier in `snap.Costs`, else `0.5`; weights `w = p.Weights / (quality + latency + cost)`;
`S = wq·Q + wl·L + wc·C`. Ranking, the `1e-9` tie rule, the reason text and the tie-breaker (P1 D7, close set within
`0.02`) stay as in P1. Default answers (P1 D8) use the resolved profile's `default_model` and `reasoning_effort`. The
P1 scorer becomes the special case: a test compares the old formula with default weights (spec "P1 equivalence").

### D8 Preview (decided)

`POST /admin/routing/preview`, body `{"prompt": "...", "system": "", "requested": "", "client": "", "user": ""}`;
`prompt` 1 to 16384 bytes (else `400 {"error":"bad_request"}`), others optional strings ≤ 16384 bytes. The decision
input is `system + "\n" + prompt` (only `prompt` when `system` is empty), cut as P1 D4. It runs resolution, candidates
(`callout` true when a gateway provider exists, else false) and scoring without the tie-breaker, budget, row, metric or
log line beyond the request line. Answer:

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
  "reason": "category=coding candidates=3 score=0.81",
  "candidates": [
    {"model": "backend/model-b", "score": 0.81, "quality": 0.85, "benchmark": 0.9, "tags": 1, "latency": 0.5, "cost": 0.5}
  ]
}
```

`outcome` `rejected` carries `rejection` and empty model fields; `default` carries `defaultCause` `no_candidates`.
Candidates are sorted by rank.

### D9 Gateway snippet generator (normative)

`GET /admin/routing/gateway-snippet` query parameters (each invalid value → `400 {"error":"invalid_parameter",
"parameter":"<name>"}`):

| Parameter | Default | Rule |
| --- | --- | --- |
| `profile` (repeatable) | all profiles, sorted | each an existing profile |
| `host` | `http://pipimink:8080` | `^https?://[A-Za-z0-9][A-Za-z0-9.-]{0,252}(:[0-9]{1,5})?$` |
| `timeout` | `1s` | Go duration, whole milliseconds, `> ROUTER_DECISION_BUDGET` and `≤ 10s` |
| `cacheTtl` | `10m` | Go duration, whole seconds, `0` (no cache block) or `1s` to `24h` |
| `sessionHeader` | `x-session-id` | `^[a-z0-9][a-z0-9-]{0,63}$` |
| `user` | `false` | `true` or `false` |

Durations are written as the largest whole unit: `<n>h`, `<n>m`, `<n>s`, else `<n>ms` (`10m`, `1s`, `1500ms`). A model
name is written plain when it matches `^[A-Za-z0-9][A-Za-z0-9._/-]*$`, else in single quotes (the name pattern excludes
`'`). Output, built with `strings.Builder` (no YAML library, so the quoting stays exact), `<h>` = `sessionHeader`:

```text
# Generated by PiPiMink for agentgateway v1.8.1. Review before use.
# Every gateway API key that may request these models needs the metadata field "client".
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
          failureMode:
            fallback: <effective fallback>
          cache:                                                  <- block only when cacheTtl > 0
            key:
              - apiKey.client
              - 'request.headers["<h>"]'
            ttl: <cacheTtl>
```

`<user>` is `, "user": (has(apiKey.user) ? apiKey.user : "")` when `user=true`, else empty. The two marked lines are
written without the `<-` notes. Entries follow each other under `virtualModels:` in profile order; the text ends with
one newline. With defaults and a single profile `auto` whose effective fallback is `backend/safe-default`, the lines
from `llm:` on equal the `llm:` line and the `virtualModels:` block of P1's `docs/examples/agentgateway-callout.yaml`.
Warnings (sorted): `fallback_not_in_catalog` (profile, model) when the catalog is known (P2) and the effective fallback
is not in it; `catalog_unknown` when a gateway provider exists but no refresh succeeded; `no_gateway_provider`;
`user_metadata_required` when `user=true`.

### D10 Proxy mode (decided; owner question Q5)

New helper `s.proxyProfile(requestedModel string, explicit bool) (routing.Profile, bool)`:

- `/v1/chat/completions`: a `model` that is a registry model keeps today's direct path; a `model` that is a profile
  name → that profile; otherwise (today's auto-route) → the default profile when set, else the legacy selector.
- `/chat`, `/api/chat`, `/api/generate`: the default profile when set, else the legacy selector.
- With a profile: decision input = the text the handler passes to the selector today; candidates with `callout` false;
  scoring as D7; tie-breaker and budget as P1 (`ROUTER_DECISION_BUDGET`, also when `ROUTER_TOKEN` is unset); a default
  answer uses `default_model`. The chosen model is forwarded exactly as a legacy decision would be; the row has source
  `proxy`, `profile`, evaluator `deterministic` (or the selection model after a tie-break) and the existing prompt
  fields of proxy rows.
- `handleOpenAIModels` appends each profile name (sorted) as `{"id":<name>,"object":"model","created":<as today>,
  "owned_by":"pipimink"}` after the models; with no profiles the output is unchanged.

### D11 Audit (decided)

After each successful write: `SaveAuditEntry` with a new UUID, `Actor` = the caller's user id (`admin:api-key` for the
admin key), `Action` one of `routing.profile.put`, `routing.profile.delete`, `routing.default.put`,
`routing.subject.put`, `routing.subject.delete`, `routing.costs.put`, `routing.import`, `Target` the profile name, the
subject as `<kind>:<name>`, `costs`, or `replace` / `merge`, `Details` counts only. An audit failure is logged and does
not fail the write. The seed at start writes no audit entry.

### D12 Docs (decided)

`SETUP.md` section "Routing profiles" after the P2 section: profile fields and defaults, weights and the cost tier
meaning (quality-first by default), tags and category overrides, resolution order, gateway keys' `allowedModels` as the
authority over which virtual model a client may request and `allowed_profiles` as an extra restriction, per-user
subjects only with gateway key metadata `user`, the API table, import and export, the seed rule, the 30-second
propagation and last-writer-wins across replicas, preview, the snippet generator and its parameters, proxy mode
behaviour. `docs/examples/routing-profiles.example.json` (D3). Swagger annotations on every new handler, regenerated
`docs/`. `CHANGELOG.md` under `[Unreleased]`.

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `internal/routing/profile_test.go`, `document_test.go` (new) | D3 table, defaults, example document, version 1 mapping |
| `internal/routing/resolve_test.go` (new) | D6 table |
| `internal/routing/candidates_test.go` (new) | tag candidates both paths, profile names excluded, overrides and the unavailable pin |
| `internal/routing/score_test.go` (extended) | P1 equivalence over 500 registries, cost weight, allowlist property with tags and overrides |
| `internal/routing/snippet_test.go` (new) | golden comparison with the P1 example, options, duration and quoting rules, YAML parse |
| `internal/config/router_profiles_test.go`, `router_config_test.go` (extended) | version 2 file, missing default file, explicit missing file |
| `internal/database/routing_store_sqlmock_test.go` (new), `routing_store_live_test.go` (new, PostgreSQL), `migrate_*` (updated, latest version 4) | apply in one transaction, one default, round trip, migration |
| `cmd/server/routing_handlers_test.go` (new; mock embedding `*MockDB` with `routingStore`) | every endpoint and error code, in-use, audit, preview |
| `cmd/server/routing_seed_test.go` (new) | seed once, ignore later, invalid file |
| `cmd/server/router_profiles_test.go` (new) | `/v1/route` with requested, user, allowed lists, immediate effect, no store read per decision, allowlist property |
| `cmd/server/proxy_profiles_test.go` (new) | profile as model name, default profile on `/chat` and Ollama, `/v1/models` |
| `cmd/server/routing_privacy_test.go` (new) | log-privacy delta |
| `cmd/server/gateway_catalog_test.go` (extended) | profile names excluded, issues from stored profiles |

## Owner decisions (plan gate)

The specs are written for the recommended option of each.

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
  else the legacy LLM selector; (B) proxy mode always uses profiles and the legacy selector is removed in 2.0.

## Risks / Trade-offs

- [Cost weighting against the project's quality-first rule] → cost weight is 0 by default and requested explicitly by
  issue #152; SETUP says so.
- [`has(apiKey.user)` and the `user` metadata path were not verified by the spike] → `user=false` by default, warning
  `user_metadata_required`, owner check in Handoff.
- [Tag candidates widen the allowlist dynamically] → only available (admin-enabled) models; on the callout only
  gateway catalog models; SETUP explains; profiles without tags behave as P1.
- [Last writer wins across replicas; 30-second propagation] → admin edits are rare; documented.
- [Whole-state replacement per write] → bounded state size; one transaction; snapshot rebuilt only after commit.
- [Proxy behaviour changes once a default profile is set] → deliberate (both modes decide the same way); without
  profiles nothing changes; owner question Q5.

## Migration Plan

Deploy the new image: migration 4 runs at start (or `pipimink migrate` first when `DATABASE_MIGRATE_ON_START=false`).
An existing P1 profiles file seeds the empty store at the first start, so callout decisions continue unchanged (default
weights reproduce P1). Rollback: previous image; it ignores the new tables and reads the profiles file again (a file
that was converted to version 2 must be replaced by a version 1 file or an export converted back by hand; SETUP notes
it).

## PR text

```markdown
Title: docs(openspec): plan routing-profiles (plan only)

## Description

Plan-only OpenSpec change `routing-profiles`, phase P3 of #152: routing profiles named after gateway virtual models
(`auto`, `auto-coding`, `auto-cheap`) with allowed models and tags, quality/latency/cost weights (quality-first by
default, reproducing P1 exactly), default and fallback model and category overrides; per-client and optional per-user
defaults from gateway-verified identity; storage in the database with an admin API, import and export, the P1 file as
seed; a side-effect-free decision preview; a gateway snippet generator for agentgateway v1.8.1 with the mandatory
fallback, auth, timeout, quoted CEL and per-client cache key; proxy mode deciding with the same profiles. Depends on
`router-decision-api` and `gateway-catalog`. Implementation is a later, separately run autonomous build. No code.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none in this PR (planned: additive migration 4, three new tables)
- HTTP API: none in this PR (planned: /admin/routing/* endpoints; `user` and 403 profile_not_allowed on POST /v1/route;
  profile names in GET /v1/models)
- Environment variable names: none (planned: ROUTER_PROFILES_FILE becomes a seed and import file)
- providers.json fields: none
- Docker image: none

## How Was This Tested?

openspec validate --all --strict; markdownlint; public text check and secret grep print 0.
```
