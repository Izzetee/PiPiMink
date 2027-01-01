# Design: router-decision-api (plan only, re-planned for Rust)

## Context

See proposal.md for the why. This change is **plan only**: it holds the planning artifacts; the build is a later,
separately run project that works from this change alone. Decisions below are normative where marked; the builder does
not re-decide them. The first version of this plan put the decision into the Go service; the owner has since decided
that the router is a small Rust service of its own from the start. Section "Approval" lists what that replaces.

**Three parts (owner decision).** The *router* (new, Rust) answers the gateway callout `POST /v1/route` and nothing else
a user calls. *Management* (the present Go service) keeps benchmarks, judge, tagging, catalog, profiles, users, tokens,
settings, database, analytics and the proxy chat endpoints. The *console* (React) talks to Management only.

Current state the build starts from:

- `internal/llm/model_selection.go`: `DecideModelBasedOnCapabilities` asks a selection LLM over the enabled models'
  tags, benchmark scores and latency. It stays the selector of proxy mode and is not touched by this change.
- `internal/database/database.go`: `GetAllBenchmarkScores` is `AVG(score)` per model, source and category over **all**
  stored results, without age or count; re-runs only insert, so an old run never fades. Failed tasks are not stored.
  `benchmark_results` has `task_id`, `score`, `latency_ms`, `judge_model` and `run_at`, so age, count and latest result
  per task need a new read-only query and no schema change.
- `internal/benchmark/task.go`: categories `coding`, `reasoning`, `instruction-following`, `creative-writing`,
  `summarization`, `factual-qa`, `coding-security`. The judge gives 0 to 10 per criterion; the stored score is 0 to 1.
- `cmd/server`: `requiredLevel` and `authMiddleware` decide access by path; metrics use `registerOrGet*` helpers;
  `logRoutingDecision` writes `database.RoutingDecisionRow`. Ten aggregate queries read `routing_decisions`.
- `internal/database`: goose migrations, SQL migrations from 2 on in `internal/database/migrations/sql/` (empty today).
- `internal/config`: env parsing in `Load()`, reserved names in `readonly.go`.
- `df/sandbox/Dockerfile` pins Rust 1.101.0 with clippy and rustfmt, stable only, without `rustup`. The egress contract
  and `scripts/df-check.sh` know no Rust yet (Handoff).
- P0 spike (agentgateway v1.8.1, standalone): callout body via CEL, `backendAuth.key` sends `Authorization: Bearer`,
  `transformation.model: callout.body.model`, `failureMode.fallback` (default is fail-closed), `requestTimeout`
  (default 10s), session cache keyed on `apiKey.client` plus the unguarded header expression, callout errors logged only
  at debug level, `allowedModels` checked only against the requested name.

```text
client ──> agentgateway ──POST /v1/route──> router (Rust, in memory) ──┐ snapshot file (last good)
                 │            ROUTER_TOKEN        │ ▲                   └──> own volume
                 │                                │ │ GET  /router/snapshot   every 5 s   } ROUTER_SYNC_TOKEN
                 └──> model backend               └─┴ POST /router/decisions  background  } router calls Management
                                                          Management (Go) ──> PostgreSQL
```

## Goals / Non-Goals

**Goals:** the right model first, then the shortest wait; while it answers, the router asks nobody; the answer never
leaves the caller's allowlist; a model without evidence never wins by accident; a failure yields a usable default answer
or a fast error the gateway turns into its fallback; every fallback is countable; no prompt content persists; proxy mode
and its tests stay untouched; an old instance in proxy mode works after the upgrade with no new setting.

**Non-Goals:** gateway catalog, profiles beyond an allowlist, console work, a mode switch, any LLM call, a gateway fork
or plugin, ExtProc (see proposal, Out of scope).

## Decisions

### D1 Plan only, five build milestones (decided)

One change, five pull requests, each one review cycle and independently mergeable:

| Milestone | Content | Language | Usable result |
| --- | --- | --- | --- |
| M0 | spike with go/no-go: workspace, evaluation set, keywords, local model, latency and memory (D17, D18) | Rust | measured decision, no service |
| M1 | the router service deciding from a snapshot file (D2 to D8, D10, D11, D14 reading side) | Rust | runnable binary with a fixture snapshot |
| M2 | snapshot endpoint and profiles file in Management; fetch and persistence in the router (D3, D14, D15) | Go, Rust | decisions on live data |
| M3 | decision records: migration 2, intake, analytics, router queue (D9, D16) | Go, Rust | decision log |
| M4 | router image, example, docs (D12, D19) | Docker, docs | deployable router |

M0 is kept code, not a throwaway: the crate, the evaluation set and the tool are what M1 continues with.

### D2 Endpoint and router token (decided; path and token form approved as Q4, Q5)

- The router listens on `ROUTER_LISTEN` (default `0.0.0.0:8090`) with exactly one route, `POST /v1/route`; every other
  path is `404`, another method `405`. Health and metrics are on a second listener `ROUTER_OPS_LISTEN` (default
  `0.0.0.0:8091`): `GET /healthz` (process runs), `GET /readyz` (`200` only with a usable snapshot, else `503`),
  `GET /metrics`. They carry no client, model or prompt value and are not published to users (SETUP).
- `Authorization: Bearer <t>` is checked from the headers **before** the body is read:
  SHA-256 of `t` is compared in constant time with the digest of `ROUTER_TOKEN` and, when set, of
  `ROUTER_TOKEN_PREVIOUS` (rotation, D15); both comparisons always run. Otherwise `401` with
  `{"error":"unauthorized"}`. No other credential is known to the router: no admin key, no `ppm_` token, no session.
- Tokens have at least 32 characters, e.g. `openssl rand -hex 32`. The router keeps digests only after start; a token
  never reaches a log line, an error or a metric. Management never holds `ROUTER_TOKEN`.

### D3 Configuration (decided)

Router (environment only; a start error names the variable and never its value):

| Variable | Default | Rule |
| --- | --- | --- |
| `ROUTER_TOKEN` | none | required, ≥ 32 characters |
| `ROUTER_TOKEN_PREVIOUS` | empty | when set ≥ 32 characters |
| `ROUTER_SYNC_TOKEN` | none | required, ≥ 32 characters, different from `ROUTER_TOKEN` |
| `ROUTER_SYNC_TOKEN_PREVIOUS` | empty | used only to verify the snapshot file (D14) |
| `ROUTER_MANAGEMENT_URL` | none | required, `http` or `https` origin without user information, path or query |
| `ROUTER_SNAPSHOT_FILE` | `/var/lib/pipimink-router/snapshot` | absolute path |
| `ROUTER_SNAPSHOT_MAX_AGE` | `72h` | `1h` to `720h` (owner decision O2) |
| `ROUTER_DECISION_BUDGET` | `700ms` | greater than 0, below `10s` (approved Q2) |
| `ROUTER_MAX_REQUEST_SIZE` | `10485760` | 65536 to 104857600 bytes |
| `ROUTER_CLASSIFIER` | `auto` | `auto` or `keywords`; `auto` = what M0 decided (D5) |
| `ROUTER_LISTEN`, `ROUTER_OPS_LISTEN` | `0.0.0.0:8090`, `0.0.0.0:8091` | socket addresses |

Durations accept an integer with `ms`, `s`, `m` or `h`. M1 may start without `ROUTER_MANAGEMENT_URL` and
`ROUTER_SYNC_TOKEN` (a plain fixture snapshot through a test-only constructor, never through a setting).

Management (Go, `Config`, read in `Load()`): `ROUTER_SYNC_TOKEN` (empty: both `/router/` paths answer `401`),
`ROUTER_SYNC_TOKEN_PREVIOUS`, `ROUTER_PROFILES_FILE` (default `router-profiles.json` in the working directory; read only
when `ROUTER_SYNC_TOKEN` is set; then missing or invalid is a load error). All names of this section are reserved names
in `internal/config/readonly.go` (vault and `api_key_env` reject them), also those Management does not read. They are
not in the settings registry. Management logs at start either `Router sync disabled (ROUTER_SYNC_TOKEN not set)` or
`Router sync enabled: profiles=<n> clients=<n>`.

Profiles file (`internal/config/router_profiles.go`, `DisallowUnknownFields`), example `router-profiles.example.json`:

```json
{
  "version": 1,
  "default_profile": "",
  "profiles": {
    "standard": {
      "models": ["backend/model-a", "backend/model-b", "backend/safe-default"],
      "default_model": "backend/safe-default",
      "reasoning_effort": ""
    }
  },
  "clients": {
    "chat-ui": "standard"
  }
}
```

Validation (each failure names its JSON path, e.g. `profiles.standard.default_model: not one of models`, with a fixed
message that never echoes a value): the file is at most 4 MiB (4194304 bytes), else `file too large`; `version` `1`;
`profiles` 1 to 100 entries; profile names `^[a-z0-9][a-z0-9_-]{0,63}$`; `models` 1 to 200 entries, unique, compared
exactly, each matching the model name pattern and none equal to a profile name; `default_model` in `models`;
`reasoning_effort` in `""`, `minimal`, `low`, `medium`, `high`; at most 10000 `clients`; client names 1 to 128
characters, valid UTF-8, no control characters; every client's profile exists; `default_profile` empty or existing. The
pattern is `config.ModelNamePattern`, `^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,199}$`; it keeps quotes, spaces, control
characters and YAML or CEL syntax out of every name. `gateway-catalog` and `routing-profiles` reuse it. Model names are
the names the gateway knows and must equal the names in PiPiMink's registry.

### D4 Request handling and decision input (normative; the input subset is approved as Q3)

1. Authenticate (D2), then read the body: at most `ROUTER_MAX_REQUEST_SIZE` bytes, else `413 {"error":"too_large"}`;
   the whole body within 5 seconds, else `408 {"error":"bad_request"}`. At most 32 requests are between steps 1 and 4;
   the next one gets `503 {"error":"busy"}` at once.
2. Parse with a typed `serde` visitor that keeps only the text it needs (no full value tree): not an object → `400`;
   `messages` missing, `null` or not an array → `400`; `requested`, `client`, `session`: string or `null`, else `400`;
   `hints`: object or `null`, else `400`; a repeated known top-level field → `400`; nesting deeper than 128 → `400`.
   Unknown top-level fields are ignored. Messages that are not objects, have no string `role` or have content of
   another shape are skipped; content parts other than `{"type":"text","text":<string>}` are skipped. Every `400` body
   is `{"error":"bad_request"}`; nothing from the request is echoed.
3. No usable snapshot (D14) → `503 {"error":"no_snapshot"}`. Profile: listed client → its profile; else
   `default_profile`; else `403 {"error":"unknown_client"}` (approved Q1).
4. Decision input = text of every `system` message in order, then the text of the **last** `user` message, joined with
   `\n`, cut to the first 16384 bytes without splitting a UTF-8 sequence. Part texts of one message are joined with
   `\n`. It lives only in memory for this request.
5. Answer: `model`, `reason`, `decision_id` (random UUID version 4) and `reasoning_effort` only when the profile sets
   it.

Example exchange (fixture `router/testdata/contract/callout-request.json`):

```json
{"messages":[{"role":"system","content":"You are a helpful assistant."},{"role":"user","content":"Refactor this golang function to return an error."}],"requested":"auto","client":"chat-ui","session":""}
```

```json
{"model":"backend/model-b","reason":"category=coding evidence=category candidates=3 score=0.81 b=0.80 t=1.00 l=0.30 decided=benchmark","decision_id":"2f1c6a3e-8a4b-4c1d-9e2f-0a1b2c3d4e5f"}
```

### D5 Category detection (normative start; M0 measures the final choice)

The prompt decides the category and nothing else. Crate `pipimink-router-core` has one trait,
`Classifier::classify(&self, input: &str) -> Category`, where `Category` is one of the seven benchmark categories or
`general`. Three implementations are measured in M0 (D17): **(a)** keywords in English and German, **(b)** a small
multilingual model inside the router on the CPU, **(c)** both: the keyword result when its count leads the second
category by at least 2, else the model's.

**Keywords (a).** Lower-case the input, then fold `ä`, `ö`, `ü`, `ß` to `ae`, `oe`, `ue`, `ss` (the keywords are folded
the same way, so `Lösung` and `Loesung` match alike). For each category count the keywords that occur as substrings
(each counts once; the code fence counts 3). The highest count wins; equal counts go to the earlier row; no hit →
`general`. Quoted keywords end in a space.

| Priority | Category | English | German |
| --- | --- | --- | --- |
| 1 | `coding-security` | `vulnerab`, `exploit`, `xss`, `csrf`, `injection`, `cve-`, `sanitiz`, `owasp`, `secure coding`, `security review`, `threat model` | `schwachstelle`, `sicherheitslücke`, `angriff`, `einschleus`, `absichern` |
| 2 | `coding` | three backticks (weight 3), `"func "`, `function`, `"class "`, `"def "`, `"import "`, `compile`, `stack trace`, `traceback`, `exception`, `refactor`, `unit test`, `regex`, `sql`, `golang`, `python`, `javascript`, `typescript`, `java`, `bug`, `debug`, `code` | `funktion`, `programmier`, `fehlermeldung`, `kompilier`, `skript`, `"klasse "`, `quelltext` |
| 3 | `reasoning` | `step by step`, `prove that`, `proof`, `calculate`, `solve`, `logic`, `puzzle`, `math`, `equation`, `probability`, `derive` | `schritt für schritt`, `beweise`, `berechne`, `"löse "`, `logik`, `rätsel`, `gleichung`, `wahrscheinlichkeit`, `herleit` |
| 4 | `summarization` | `summar`, `tl;dr`, `tldr`, `key points`, `condense`, `shorten`, `recap` | `zusammenfass`, `"fasse "`, `kernpunkte`, `"kürze "` |
| 5 | `instruction-following` | `exactly`, `format as`, `in json`, `as json`, `bullet points`, `no more than`, `at most`, `word limit`, `only output`, `respond with` | `"genau "`, `formatiere`, `als json`, `stichpunkte`, `höchstens`, `maximal`, `antworte mit` |
| 6 | `creative-writing` | `short story`, `story about`, `poem`, `poetry`, `lyrics`, `fiction`, `haiku`, `slogan`, `screenplay`, `creative` | `kurzgeschichte`, `geschichte über`, `gedicht`, `liedtext`, `märchen`, `werbespruch`, `drehbuch`, `kreativ` |
| 7 | `factual-qa` | `what is`, `what are`, `who is`, `who was`, `when did`, `when was`, `where is`, `how many`, `capital of`, `"define "`, `definition of` | `was ist`, `was sind`, `wer ist`, `wer war`, `wann wurde`, `wann war`, `wo liegt`, `wie viele`, `hauptstadt`, `definiere` |

Table test (`router/core/tests/classify.rs`):

| Input | Category |
| --- | --- |
| `Refactor this Go function:` plus a fenced `func a() {}` | `coding` |
| `Is this login form vulnerable to XSS or SQL injection?` | `coding-security` (3 vs `coding` 1) |
| `Solve step by step: what is the probability of two sixes?` | `reasoning` (3 vs `factual-qa` 1) |
| `Summarize this article in three key points` | `summarization` |
| `Respond with exactly three bullet points in JSON` | `instruction-following` |
| `Write a haiku about autumn` | `creative-writing` |
| `What is the capital of Australia?` | `factual-qa` |
| `Debug this short story generator` | `coding` (2 vs `creative-writing` 1) |
| `Tell me a short story about a bug` | `creative-writing` (2 vs `coding` 1) |
| `Schreibe eine Python-Funktion, die eine Liste sortiert` | `coding` |
| `Hat dieses Login-Formular eine Sicherheitslücke oder Schwachstelle?` | `coding-security` |
| `Berechne Schritt für Schritt die Wahrscheinlichkeit für zwei Sechser` | `reasoning` |
| `Loese diese Gleichung` | `reasoning` (folded umlaut) |
| `Fasse den Text in drei Kernpunkten zusammen` | `summarization` |
| `Antworte mit höchstens drei Stichpunkten als JSON` | `instruction-following` |
| `Schreibe ein Gedicht über den Herbst` | `creative-writing` |
| `Was ist die Hauptstadt von Australien?` | `factual-qa` |
| `Hello there`, `Guten Morgen`, empty input | `general` |

M0 may change keywords only with a higher measured share on the evaluation set; the table test stays green or its
changed rows are named in the M0 result.

**Local model (b).** Its file is part of the image (compiled in or a file below `/usr/share/pipimink-router/`), never
downloaded at run time. `ROUTER_CLASSIFIER=keywords` turns it off. A missing, wrong (SHA-256 compiled in) or failing
model never stops the router: it logs one line, sets `pipimink_router_classifier_info{kind="keywords"}` to 1 and decides
with keywords.

### D6 Scoring and missing evidence (normative; the rule for missing evidence is owner decision O1)

Candidates = the profile's `models` that the snapshot lists as available with parsed tags. For category `c` and the
decision time `now`:

**Evidence.** The snapshot holds per model and category `score` (mean of the **latest** result per benchmark task),
`results` (number of distinct tasks) and `last_run_at`. A category counts as *measured* when `results ≥ 2`.

| Level | Condition | B |
| --- | --- | --- |
| 2 `category` | `c` is measured | `score(c)`, times 0.9 when `last_run_at` is older than 180 days |
| 1 `overall` | `c` is not measured (or is `general`) and at least 4 of the 7 categories are | mean of the measured categories' values, each with the same age factor |
| 0 `none` | neither | no B; the model cannot win |

Candidates are ranked by **level first**, then by score. So a model without results for a category never beats one that
has them, whatever its self-assessed tags say. When every candidate has level 0 the answer is the profile's
`default_model` with cause `no_evidence`: the operator's own choice, not chance. A future `last_run_at` counts as `now`.

**T** (tags): lower-case each string of `strengths` and `weaknesses`. `1.0` if a strength contains a term of `c`; else
`0.0` if a weakness contains one; else `0.5`. `general` → `0.5`.

| Category | Tag terms |
| --- | --- |
| `coding` | `code`, `coding`, `programming`, `debug`, `software` |
| `coding-security` | `security`, `secure`, `vulnerab` |
| `reasoning` | `reason`, `logic`, `math`, `analytic` |
| `summarization` | `summar`, `condens` |
| `instruction-following` | `instruction`, `format`, `structured` |
| `creative-writing` | `creative`, `story`, `poetry`, `fiction`, `narrative` |
| `factual-qa` | `fact`, `knowledge`, `trivia`, `question-answer` |

**L** (latency): over candidates with a `latency_ms`, `1 − (l − min) / (max − min)`; `0.5` when unknown, when fewer than
two are known or when `max == min`.

**S** = `0.6·B + 0.3·T + 0.1·L` (start values; `routing-profiles` makes them configurable per profile). Scores within
`1e-9` are equal and ordered by model name (byte order). No cost term.

**Reason** (at most 200 ASCII characters): `category=<c> evidence=<level> candidates=<n> score=<S> b=<B> t=<T> l=<L>
decided=<d>`, two decimals each. `<d>` says what decided against the runner-up: `only` (one candidate), `evidence`
(runner-up has a lower level), `name` (equal scores), else the part with the largest weighted lead, `benchmark`, `tags`
or `latency` (equal leads in this order). Default answers: `default=<cause>`.

Test cases (`router/core/tests/score.rs`; `m-a`, `m-b`, equal tags and latency unless stated, category `coding`):

| Case | `m-a` | `m-b` | Winner, `decided` |
| --- | --- | --- | --- |
| measured beats measured | 0.9 (5 results) | 0.6 (5) | `m-a`, `benchmark` |
| unmeasured with best tags | 0.4 (5), no tag | none at all, strength `code-generation` | `m-a`, `evidence` |
| unmeasured with good other categories | 0.4 (5) | four others at 0.95 | `m-a`, `evidence` |
| single lucky result | 0.6 (5) | 1.0 (1) | `m-a`, `evidence` |
| both only `overall` | four others at 0.7 | four others at 0.8 | `m-b`, `benchmark` |
| old result discounted | 0.80, 200 days old | 0.75, 10 days old | `m-b`, `benchmark` (0.72 vs 0.75) |
| old but clearly better | 0.95, 200 days old | 0.60, 10 days old | `m-a`, `benchmark` (0.855 vs 0.60) |
| weakness tag | 0.7, weakness `code-generation` | 0.7, no tag | `m-b`, `tags` |
| nobody measured | none | none | `default_model`, `no_evidence` |
| equal in everything | 0.7 | 0.7 | `m-a`, `name` |

### D7 No LLM in the decision (decided by the owner)

The optional LLM tie-breaker of the first plan (`ROUTER_LLM_TIEBREAK`) is removed without replacement, together with its
outcome `tiebreak`, its cache counter and the change of `internal/llm`. While answering, the router opens no connection:
the decision is a pure function of the input, the snapshot and the time. The number D7 is not reused.

### D8 Budget and default answers (decided; the default value is approved as Q2)

- The budget starts after step 2 of D4. Classification and ranking run on a blocking pool with as many workers as CPUs;
  waiting for a worker counts. Not ready in time → `default_model`, cause `budget`; a panic is caught → cause `error`;
  no candidate → `no_candidates`; no evidence → `no_evidence`. Defaults answer `200` with the profile's
  `reasoning_effort`. The `default_model` is answered even when the registry does not list it as available.
- Default answers and rejections log one line with cause, client and profile; scored answers log nothing.
- **Targets to confirm by measurement, not promises:** p95 from the first body byte to the end of the answer below
  30 ms with the local model and below 5 ms with keywords only, each for prompts up to 16 KiB with 20 candidates;
  process memory below 512 MiB, also with 32 requests of 10 MiB at once. `router-eval latency` and `router-eval memory`
  measure them against the release build (D17); a 1 MiB body stays below 300 ms (the issue's target). If a target is
  missed, the result names the value and the owner decides; the number is never edited silently.

### D9 Decision log (decided; storage form approved as Q6)

Migration `internal/database/migrations/sql/00002_routing_decision_source.sql`:

```sql
-- +goose Up
ALTER TABLE routing_decisions
    ADD COLUMN IF NOT EXISTS source          TEXT NOT NULL DEFAULT 'proxy',
    ADD COLUMN IF NOT EXISTS client          TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS profile         TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS requested_model TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS decision_id     TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS fallback_reason TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS routing_decisions_decision_id
    ON routing_decisions (decision_id) WHERE decision_id <> '';
```

Additive, no Down section; the index is empty at creation and makes a repeated batch harmless
(`ON CONFLICT DO NOTHING`). `RoutingDecisionRow` gains `Source`, `Client`, `Profile`, `RequestedModel`, `DecisionID`,
`FallbackReason` (JSON `source`, `client`, `profile`, `requestedModel`, `decisionId`, `fallbackReason`); an empty
`Source` is stored as `proxy`. Both list queries select them; the ten aggregate functions add `source = 'proxy'`. A
callout row has `PromptSnippet` and `FullPrompt` `""`, `AnalyzedTags` `[]`, `TagRelevance` `{}`, `SelectedModel`,
`Provider` = registry source or `""`, `RoutingReason` = reason, `EvaluatorModel` `router`, `EvaluationTimeMs`,
`CacheHit` false, `LatencyMs` 0, `Status` `success` or `fallback`, `UserID` `router:gateway`, `Source`
`gateway-callout`, the time of the decision.

### D10 Metrics of the router (decided)

On the operations listener, all label values pre-initialised at 0:

| Name | Type | Labels |
| --- | --- | --- |
| `pipimink_router_decisions_total` | counter | `outcome`: `scored`, `default` |
| `pipimink_router_defaults_total` | counter | `reason`: `budget`, `no_candidates`, `no_evidence`, `error` |
| `pipimink_router_rejected_total` | counter | `reason`: `unauthorized`, `bad_request`, `too_large`, `unknown_client`, `busy`, `no_snapshot` |
| `pipimink_router_decision_duration_seconds` | histogram | buckets 0.0005, 0.001, 0.0025, 0.005, 0.01, 0.03, 0.1, 0.3, 0.7, 1, 10 |
| `pipimink_router_snapshot_age_seconds` | gauge | seconds since the last confirmed contact; −1 without a snapshot |
| `pipimink_router_snapshot_fetch_total` | counter | `result`: `changed`, `unchanged`, `unreachable`, `unauthorized`, `invalid`, `unsupported_schema` |
| `pipimink_router_snapshot_store_errors_total` | counter | none |
| `pipimink_router_records_dropped_total` | counter | `reason`: `queue_full`, `rejected`, `shutdown` |
| `pipimink_router_classifier_info` | gauge | `kind`: `keywords`, `model`, `both` |

Silent-fallback detection: compare `rate(pipimink_router_decisions_total[5m])` with the gateway's request rate for the
virtual model; SETUP says so in words.

### D11 Privacy (decided)

Decision input, `session` and `hints` never reach a log line, a record, a metric label, the snapshot file or an error
body. Panics log a fixed text without the payload (own panic hook). The `reason` holds only fixed words, the category,
counts and numbers.

### D12 Docs and gateway example (decided)

- `docs/examples/agentgateway-callout.yaml` and the same text in a new `SETUP.md` section "Router for agentgateway":

  ```yaml
  gateways:
    default:
      port: 4000
  llm:
    policies:
      apiKey:
        mode: strict
        keys:
          - keyHash: "sha256:<hash of the client key>"
            metadata:
              client: chat-ui
            allowedModels:
              - auto
    models:
      - name: backend/model-a
        provider:
          custom:
            formats:
              - type: completions
        params:
          baseUrl: http://llm-backend.example.com/v1
        transformation:
          model: llmRequest.model.stripPrefix("backend/")
      - name: backend/model-b
        provider:
          custom:
            formats:
              - type: completions
        params:
          baseUrl: http://llm-backend.example.com/v1
        transformation:
          model: llmRequest.model.stripPrefix("backend/")
      - name: backend/safe-default
        provider:
          custom:
            formats:
              - type: completions
        params:
          baseUrl: http://llm-backend.example.com/v1
        transformation:
          model: llmRequest.model.stripPrefix("backend/")
    virtualModels:
      - name: auto
        routing:
          callout:
            host: http://pipimink-router:8090/v1/route
            policies:
              http:
                requestTimeout: 1s
              backendAuth:
                key: $PIPIMINK_ROUTER_TOKEN
            body: '{"messages": llmRequest.messages, "requested": llmRequest.model, "client": apiKey.client, "session": ("x-session-id" in request.headers ? request.headers["x-session-id"] : "")}'
            transformation:
              model: callout.body.model
            failureMode:
              fallback: backend/safe-default
            cache:
              key:
                - apiKey.client
                - 'request.headers["x-session-id"]'
              ttl: 10m
  ```

- The section explains: starting the router next to Management, its volume, the two tokens and who holds which (D15),
  rotation, both listeners, `failureMode.fallback` is mandatory (the gateway default is fail-closed), `requestTimeout`
  above `ROUTER_DECISION_BUDGET`, CEL with brackets is quoted in YAML lists, header reads need a presence check, the
  cache key includes `apiKey.client`, `llm.models` lists concrete names, profile model names = gateway names = registry
  names, `reasoning_effort: callout.body.reasoning_effort` only when every profile sets it, benchmarks are needed for
  every allowed model (D6), staleness (D14), and that **a `403`, `503` or failed callout does not deny the request**:
  the gateway serves `failureMode.fallback` (spike T7, T8), so that fallback must suit every key that may request the
  virtual model and the gateway's `allowedModels` stays the access boundary.
- `.env.example`: commented names and defaults. `router-profiles.example.json` (D3). `docker-compose.router.yml`: a
  separate optional file, so the present start commands do not change. Swagger for the two `/router/` paths (admin-side
  documentation), regenerated `docs/`. `CHANGELOG.md` under `[Unreleased]`.

### D13 Workspace layout (decided)

```text
router/
  Cargo.toml            workspace, resolver, lints, rust-version = the pin of df/sandbox/Dockerfile
  Cargo.lock            committed
  .gitignore            target/ (nested file; the root .gitignore is a guardrail path)
  core/                 library pipimink-router-core: snapshot types and validation, request parsing, classify, score,
                        reason; no async, no network, no file access, no clock (the time is an argument)
  service/              binary pipimink-router: listeners, auth, budget, fetch, snapshot file, record queue, metrics
  eval/                 binary router-eval: accuracy, quality, latency, memory, train (never in the image)
  fuzz/                 cargo-fuzz targets, excluded from the workspace (nightly, CI only)
  testdata/             contract/ (shared with the Go tests), eval/
  Dockerfile            release image of the router
scripts/router-check.sh every Rust check in one command (D19)
internal/routersync/    Go: snapshot document, builder, record intake types (no scoring)
```

Scoring and classification exist **once**, in `core`. Go builds no `internal/routing` scorer; every other change uses
the router (D20). Two parts of the contract exist in both languages, the snapshot and the record batch; both sides test
against the same files in `router/testdata/contract/`: a Go test builds the snapshot from seeded data and compares it
byte for byte with `snapshot-v1.json`, a Rust test loads that file; a Rust test writes `decisions-v1.json`, a Go test
accepts it.

Lints: `unsafe_code = "forbid"`, clippy `all` plus `unwrap_used`, `expect_used`, `panic`, `indexing_slicing`,
`await_holding_lock` as errors outside tests. Dependencies: few, from crates.io only, default features off. Planned:
an async runtime, an HTTP server and client, `serde`, `serde_json`, SHA-256, HMAC, constant-time comparison, UUID. No
crate name, version, licence or size is verified yet (no Rust tool in the planning sandbox): **to verify in the spike**
by `cargo metadata --locked` (versions, licences) and `cargo tree -d`; task 2.1 records the list. Accepted licences:
Apache-2.0, MIT, BSD-2-Clause, BSD-3-Clause, ISC, Zlib, Unicode-3.0; another one is an owner question.

### D14 Snapshot from Management to the router (decided; the maximum age is owner decision O2)

**Fetch, not push.** The router calls `GET /router/snapshot` at start and every 5 seconds with `If-None-Match`. So
Management needs no router address, any number of routers works, and a router that starts late needs no special case. A
change is active in the router at most 10 seconds after the database has it, while both run. A failed fetch waits 5, 10,
20, 40, then 60 seconds. Connect timeout 2 s, total 10 s, body at most 16 MiB, redirects are not followed.

**Document**, schema 1 (`Content-Type: application/json`, deterministic bytes: fixed field order, sorted keys, no
build time; `ETag` = quoted SHA-256 of the body):

```json
{
  "schema": 1,
  "default_profile": "",
  "profiles": {
    "standard": {"models": ["backend/model-a", "backend/model-b"], "default_model": "backend/model-b", "reasoning_effort": ""}
  },
  "clients": {"chat-ui": "standard"},
  "models": {
    "backend/model-a": {
      "strengths": ["code-generation"],
      "weaknesses": [],
      "latency_ms": 840,
      "benchmarks": {"coding": {"score": 0.91, "results": 20, "last_run_at": "2026-12-01T08:00:00Z"}}
    }
  }
}
```

`models` holds only available models that a profile names and whose tags parse as an object; `latency_ms` may be
`null`; the order of `models` in a profile is kept. It holds no prompt, benchmark answer, provider address, key or user
data. Builder `internal/routersync/snapshot.go`; source is the database (models and the query below) plus the profiles,
so every Management replica gives the same bytes; a result is reused for 5 seconds. A database error → `503`.

```sql
SELECT model_name, source, category, AVG(score), COUNT(*), MAX(run_at), AVG(latency_ms)
FROM (SELECT DISTINCT ON (model_name, source, category, task_id)
             model_name, source, category, score, run_at, latency_ms
      FROM benchmark_results
      ORDER BY model_name, source, category, task_id, run_at DESC) latest
GROUP BY model_name, source, category
```

Model latency = the mean over all its latest results. The present functions stay as they are for the console and the
proxy selector.

**Versions.** `schema` is an integer. Management emits exactly one; a router accepts its own and the previous one. A new
field that would change a decision when ignored needs a new number; other unknown fields are ignored. Upgrade the router
first, then Management. An unsupported schema counts as `unsupported_schema` and the last good snapshot stays. This
breaks the former dependency cycle: **schema 1 carries the profiles of the file** and needs nothing from
`routing-profiles`; that change later raises the schema to 2 (weights, tags, overrides, subjects, cost tiers) and feeds
it from the database.

**Validation** in `core`, the same for network and disk: the limits of D3, scores finite in 0 to 1, `results` 0 to
1000000, RFC 3339 times, known categories only, `default_model` in `models` of its profile, at most 20000 models. An
invalid snapshot is rejected as a whole; the last good one stays active.

**File.** After each accepted change, and at most every 5 minutes to renew the confirmation time, the router writes
`ROUTER_SNAPSHOT_FILE`: line 1 `pipimink-snapshot 1 <confirmed_at> <hmac>`, then the body. `<hmac>` is HMAC-SHA256 over
`<confirmed_at>`, a newline and the body, with a key derived from `ROUTER_SYNC_TOKEN` (HMAC-SHA256 of the text
`pipimink snapshot file v1`). Temporary file in the same directory, created exclusively with mode `0600`, `fsync`, then
rename; the directory is expected with `0700`. At start the file must be a regular file of at most 16 MiB + 256 bytes
(no symbolic link), have a valid HMAC (current or previous sync token), a confirmation time not more than 5 minutes in
the future, and pass the validation; otherwise it is ignored with one log line that names the cause (`missing`,
`unreadable`, `bad_mac`, `in_future`, `invalid`, `too_old`) and the router waits for Management. An unwritable
directory never stops decisions: one log line and `snapshot_store_errors_total`.

**Staleness.** Each `200` or `304` confirms the snapshot. Without a confirmation the router goes on deciding for
`ROUTER_SNAPSHOT_MAX_AGE` (default 72 hours, a weekend), then answers `503 no_snapshot`, so the gateway serves its
fallback. Until then a client or model removed in Management may still be used. That is acceptable because the gateway
authenticates every client itself and stays the access boundary: to lock a client out at once, remove its gateway key.
`401` from Management does not confirm.

### D15 Trust edges and tokens (decided)

| Edge | Who proves itself | Secret | Held by | Opens |
| --- | --- | --- | --- | --- |
| gateway → router | gateway | `ROUTER_TOKEN` | gateway, router | `POST /v1/route` of the router |
| router → Management | router | `ROUTER_SYNC_TOKEN` | router, Management | `GET /router/snapshot`, `POST /router/decisions` |
| Management → router | nobody in this change | none | none | nothing (`routing-profiles` adds it, D20) |
| disk → router | file | key derived from `ROUTER_SYNC_TOKEN` | router | the last good snapshot |

- **Least privilege.** The router holds no admin key, no provider key and no database access. Management does not hold
  `ROUTER_TOKEN`. A stolen `ROUTER_TOKEN` yields model names for guessed client names; a stolen `ROUTER_SYNC_TOKEN`
  yields model, profile and client names and false rows in the decision log, and nothing else.
- **Management side.** `authMiddleware` gets an exact-path branch before its other phases for the two `/router/` paths:
  only `Bearer`, digests compared in constant time with `ROUTER_SYNC_TOKEN` and `ROUTER_SYNC_TOKEN_PREVIOUS`;
  `X-API-Key`, `ppm_` tokens and sessions are `401`; the sync token opens no other path.
- **Network.** Only the gateway needs to reach port 8090, only the router needs `/router/` of Management; SETUP says to
  keep both inside the private network and to block `/router/` at a public reverse proxy. `https` for
  `ROUTER_MANAGEMENT_URL` verifies certificates and has no switch to turn that off; `http` is for the same host or a
  private container network, and the router logs one warning for it. Server TLS in front of the router is the
  operator's proxy. TLS crates and their C compiler need are to be verified in the spike (`cargo build --locked` for
  both targets).
- **Rotation without a gap.** Accepting side first: `*_PREVIOUS` = old value, new value in the main variable, restart;
  then the sending side; then remove `*_PREVIOUS`. For `ROUTER_SYNC_TOKEN` the accepting side is Management; the router
  then gets the new value and, for its file, the old one as `ROUTER_SYNC_TOKEN_PREVIOUS`.
- **Tampered input.** A snapshot from a taken-over Management can steer choices; the router cannot prevent that, but its
  answers are still only names, and the gateway refuses models it does not serve.

### D16 Decision records from the router to Management (decided)

- After an answer is written, its record goes into a bounded in-memory queue of 10000. Full → the **new** record is
  dropped and counted; the answer is never delayed (`try_send`, no lock across an await).
- One background task sends `POST /router/decisions` every 2 seconds with up to 500 records, and every 30 seconds
  without records (heartbeat). Timeout 5 s. A network error, `5xx` or `401` keeps the batch and retries after 2, 4, 8, …
  60 seconds; any other `4xx` drops the batch (`rejected`). At shutdown it tries for 3 seconds, then counts the rest as
  `shutdown`. Records are not written to disk: a lost record costs a log line, never an answer.
- Body, schema 1, at most 1 MiB:

```json
{
  "schema": 1,
  "instance": "0b7a4c1e-5f0e-4a57-9d3e-1c1d6a0c2f11",
  "version": "2.0.0",
  "started_at": "2026-12-01T08:00:00Z",
  "snapshot": {"etag": "<64 hex>", "confirmed_at": "2026-12-01T08:10:00Z"},
  "classifier": "keywords",
  "counters": {"served": 12, "defaults": 1, "rejected": {"unauthorized": 0}, "records_dropped": 0},
  "records": [
    {"decision_id": "2f1c6a3e-8a4b-4c1d-9e2f-0a1b2c3d4e5f", "decided_at": "2026-12-01T08:09:58.120Z", "client": "chat-ui",
     "profile": "standard", "requested": "auto", "model": "backend/model-b", "reason": "category=coding …",
     "fallback_reason": "", "duration_us": 840}
  ]
}
```

- Management (`internal/routersync/decisions.go`, handler in `cmd/server/router_sync_handlers.go`) decodes with
  `DisallowUnknownFields` off, checks every record (UUID, time not older than 7 days and not more than 5 minutes ahead,
  client and requested ≤ 128 characters, names matching their patterns, `reason` ≤ 200 printable ASCII characters, known
  cause), skips bad ones and answers `200 {"accepted":n,"rejected":n}`; a database error answers `503` so the router
  retries. `source`, `user_id` and the empty prompt fields are set by Management, never taken from the router.
- Management keeps the last heartbeat per `instance` in memory (at most 32, dropped after 10 minutes) for the console
  (`console-2` M0). It is information, not state: a restart loses it.

### D17 Spike M0 and go/no-go for the local model (decided; the bar is owner decision O6, external files O4)

Order: keywords, then a model without any external file, then (only with the owner's answer to O4) a pretrained one.

- **Model b1**: a linear classifier over hashed character and word n-grams, trained by `router-eval train` from
  committed synthetic prompts in both languages; deterministic (fixed seed), so the committed weights can be rebuilt and
  compared. No licence question, no download. Size and accuracy: to measure.
- **Model b2** (only after O4): a pretrained multilingual sentence-embedding model with a small classification layer.
  Candidates to check, not chosen: the multilingual MiniLM and multilingual E5 small families. Licence, file size,
  SHA-256, memory, a CPU inference crate without a native download at build time and musl support are all **to verify in
  the spike**, each written into the result with its source.
- **Result table** in `router/eval/RESULT.md`, written by `router-eval report`: for (a), (b1), (c) and, if allowed,
  (b2): correct-category share overall, per category and language; quality lost; p50, p95, max for 2 KiB and 16 KiB
  inputs; resident memory; binary or file size; build time and peak build memory.
- **Go** for a local model (as (b) or (c)) when all hold on the evaluation set against keywords: at least 5 percentage
  points more correct categories overall, in no language more than 2 points worse, mean quality lost not higher, p95
  below 30 ms at 16 KiB, memory below 512 MiB, a licence of D13's list. Else **no-go**: the router ships with keywords
  and nothing of the model stays in the repository except the result table.
- If neither way reaches 80 % overall and 65 % in every category and language, the run stops before M1 and asks the
  owner with the table.
- The sandbox measures `linux/amd64` on 2 CPUs; arm64 numbers come from CI (Handoff). Shared hardware: a failed latency
  run is repeated once before it counts.

### D18 Evaluation set (decided)

- `router/testdata/eval/prompts.jsonl`: 320 synthetic prompts, 20 for each of the 8 labels (7 categories and `general`)
  in German and in English: `{"id":"de-coding-01","lang":"de","category":"coding","text":"…"}`. Short (≤ 600
  characters), at least a quarter without any keyword of D5, at least 16 with terms of a second category. Written for
  this purpose; **never** a real user prompt, no names of persons, companies or hosts.
- `router/testdata/eval/train.jsonl`: separate prompts for b1, same format, written by another task than the evaluation
  set. A test fails on an equal normalised text in both files.
- Order rule against fitting to the test: the evaluation set is committed before the German keywords and the model are
  tuned; a later change of an evaluation prompt or label is its own commit with a reason.
- `router/testdata/eval/models.json`: a synthetic snapshot of 6 models with different strengths per category.
- **Metrics.** Correct-category share = correct / all, overall, per category, per language. Quality lost per prompt =
  `B` of the best allowed model for the true category minus `B` of the chosen model for the true category (0 to 1;
  `general`: the overall mean); reported as mean and p95.

### D19 Build, checks, image, release (decided; the separate image is owner decision O5)

- Every cargo command uses `--locked`; no git, path-outside or registry other than crates.io. Cargo needs exactly
  `index.crates.io` and `static.crates.io`.
- `scripts/router-check.sh` (DF may edit it): `cargo fmt --check`, `cargo clippy --locked --all-targets -- -D warnings`,
  `cargo test --locked`, `cargo build --locked --release`, a check that `Cargo.lock` is unchanged and that no dependency
  has a git source; prints `ok` or `FAIL` per step. `--eval` adds the accuracy, latency and memory gates.
- **Sandbox fit** (2 CPUs, 2.25 GiB, no swap, small volume, `linux/amd64`): two build jobs, `debug = 0` for dev and test
  profiles, thin or no link-time optimisation in the default release profile, `cargo clean` at the end of a run. Peak
  memory and target size are measured in task 2.1. The profile `dist` with full link-time optimisation is built in CI.
- **CI must do** (owner-merged workflow part, Handoff): the same script, the arm64 build, the image build and scan,
  licence and advisory check, fuzzing, arm64 latency.
- **Fuzzing.** Stable and in the sandbox: property tests of the request parser and the snapshot loader (random bytes,
  mutated fixtures, 100000 cases, never a panic, always one of the specified outcomes). Coverage-guided: two
  `cargo fuzz` targets in `router/fuzz`, which need nightly, so only CI runs them (5 minutes per target weekly and on
  changes of `router/`).
- **Image** `ghcr.io/izzetee/pipimink-router`, `linux/amd64` and `linux/arm64`, cross-compiled static binary without
  emulation on a distroless static non-root base pinned `tag@digest`, no shell, read-only root file system, one volume
  for the snapshot. Published by the same `v*.*.*` tag with SBOM, provenance and keyless cosign signature like the
  present image. `router/Cargo.toml` and the tag carry the same version (`release-2-0`). The Go image does not change.

### D20 Proxy mode (decided here in principle, built in `routing-profiles`; owner decision O3)

This change does not touch the proxy endpoints: without a router they keep the present LLM selector, so an upgraded old
instance behaves as before. `routing-profiles` M3 lets them ask **the same router** when `ROUTER_URL` is set and a
profile applies: Management calls `POST /v1/route` with `ROUTER_SYNC_TOKEN`. No second scorer in Go. If the router does
not answer, the proxy uses the profile's `default_model`, never a model outside the profile.

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `router/core/tests/classify.rs` | D5 table, folding, 16 KiB cut on a UTF-8 boundary, category names equal the contract file |
| `router/core/tests/score.rs` | D6 table, `decided`, weakness tag, latency, reason format, 500 random snapshots: winner is a candidate, is never level 0, never a lower level than another candidate |
| `router/core/tests/request.rs` | content parts, malformed bodies, repeated fields, depth, property test |
| `router/core/tests/snapshot.rs` | contract file loads, invalid table, schema rule, unknown field, property test |
| `router/core/tests/evalset.rs` | counts per label and language, lengths, no overlap of evaluation and training texts |
| `router/service/tests/auth.rs` | token matrix, previous token, check before body, other paths and methods, operations listener |
| `router/service/tests/route.rs` | contract request, response shape, unknown client, no snapshot, 413, 408, busy, budget, panic, no candidate, no evidence |
| `router/service/tests/offline.rs` | no outgoing connection during decisions with Management stopped |
| `router/service/tests/snapshot_sync.rs` | change within 10 s, 304, 401, invalid, wrong schema, redirect, oversized |
| `router/service/tests/snapshot_file.rs` | start without Management, modes, each ignore cause, tampering, rotation, unwritable directory, maximum age |
| `router/service/tests/records.rs` | batch file, retry, full queue, heartbeat, shutdown |
| `router/service/tests/privacy.rs`, `metrics.rs`, `config.rs` | marker, metric names and values, start errors without the value |
| `router/service/tests/gateway_example.rs` | example YAML against request fields, `SETUP.md` holds it verbatim |
| `internal/config/router_profiles_test.go`, `router_config_test.go` | profiles file table, sync token rules, reserved names |
| `internal/routersync/snapshot_test.go`, `decisions_test.go` | byte-equal contract file, deterministic bytes, allowlist of fields; record checks |
| `internal/database/router_evidence_live_test.go` | latest per task, count, age, latency (PostgreSQL) |
| `cmd/server/router_sync_test.go` | credential matrix, `ETag` and `304`, `503`, batch intake, heartbeat limits |
| `internal/database/analytics_live_test.go`, `migrate_sqlmock_test.go`, `migrate_live_test.go` | proxy-only aggregates, new fields, migration 2, repeated batch |

## Owner decisions (plan gate)

The plan is written for the recommended option (A) of each; another answer changes the named places. The questions in
German are in the artifact `decisions.md` of the planning task.

- **O1 Models without results**: (A, recommended) evidence level first: never beats a measured model; nobody measured →
  the profile's default model (D6); (B) a penalty instead of a hard order, so very good tags could still win; (C) the
  first plan's rule, mean of other categories or 0.5. Changes: D6, spec "Deterministic scoring", tasks 3.2, 4.3.
- **O2 Maximum snapshot age**: (A, recommended) 72 hours; (B) 24 hours; (C) unlimited, only a metric warns. Changes: D3,
  D14, spec "Last good snapshot", task 5.5.
- **O3 Proxy mode**: (A, recommended) asks the same router when configured, else the present LLM selector; (B) always
  keeps the LLM selector; (C) needs the router, the LLM selector goes. Changes: D20, `routing-profiles` D8 and D10 with
  its tasks 6.1 and 7.2, its spec "Proxy mode uses profiles".
- **O4 Pretrained model file**: (A, recommended) first measure keywords and the self-trained small model; ask again only
  if they miss the bar; (B) allow the download for the spike now (host `huggingface.co` and its file host, an estimated
  100 to 500 MB; exact file, size and SHA-256 are recorded before use); (C) exclude pretrained models for 2.0. Changes:
  D17, tasks 2.6 and 2.7, Handoff (egress).
- **O5 Delivery**: (A, recommended) own image `pipimink-router`; (B) both programs in the present image. Changes: D19,
  tasks 7.1 and 7.2, Handoff (release workflow), `release-2-0` tasks for the release.
- **O6 Bar for the local model**: (A, recommended) at least 5 points better than keywords; (B) any measurable gain;
  (C) no local model in 2.0. Changes: D17, tasks 2.5 to 2.7.

Decided without a question (reversible): fetch instead of push and its 5 seconds, HMAC on the file, queue sizes, two
listeners, two tokens, 180 days and factor 0.9, two results as minimum, workspace paths, crates, milestones.

## Conflicts with neighbouring changes

- `gateway-catalog`, `routing-profiles`, `console-2`, `release-2-0`: their Go routing assumptions are changed in the
  same pull request as this plan. Migration numbers stay 2, 3, 4.
- `gateway-auto-routing` exports `AVG(score)` over all history; the router uses the latest result per task. Both are
  documented; the numbers may differ for a model with repeated runs. No change there.
- `user-token-expiry` also edits `internal/config/config.go` (one place); it is merged first.

## Risks / Trade-offs

- [A second service to run] → optional; without it nothing changes; one static binary, one volume, no database.
- [Nothing is benchmarked on a fresh install, so every answer is the default model] → deliberate (O1); the metric
  `no_evidence` and SETUP say what to do.
- [A weak but measured model beats an unmeasured strong one] → deliberate: the profile names only models the operator
  allows; the cure is a benchmark run.
- [Judges differ between runs] → scores of different judge models are not normalised; known limit, as today.
- [Evaluation prompts are synthetic and few] → 320 prompts give roughly ±4 points; the bar is 5 points; no real prompts.
- [Crates, musl and arm64 cross-build unverified] → first spike task; a C dependency that breaks the static build is
  replaced before M1.
- [CI does not test Rust until the owner's workflow part is merged] → precondition of M1.
- [The router image and Management drift] → schema number, router first, same release tag.
- [Callout rows in the existing console log show empty prompts] → intended until `console-2`.
- [Rollback to the previous image counts callout rows in its aggregates] → only rows written meanwhile; CHANGELOG.
- [`router-profiles.json` is not git-ignored] → it holds no secret; SETUP advises keeping it outside the clone.

## Approval

History of the first version of this plan (the decision inside the Go service):

- Plan gate, owner 2026-12-10T11:22Z: Q1 A (`default_profile`, else `403`), Q2 A (`700ms`), Q3 A (system messages and
  the last user message, 16 KiB), Q4 A (`POST /v1/route`), Q5 A (`ROUTER_TOKEN`), Q6 A (six columns on
  `routing_decisions`).
- Plan review round 1 (`reviewer`, `security`, `a11y-reviewer`) was folded in: model name rules, latency test, fallback
  note.

This re-plan keeps all six answers. It replaces: the endpoint inside the Go service (now the Rust router), the LLM
tie-breaker, the English-only keyword table, the value for missing benchmarks, the token held by the Go service and the
in-process log write. The re-plan itself, with O1 to O6, waits for the owner's plan gate.

## Migration Plan

1. Deploy the new Management image: migration 2 runs at start (or `pipimink migrate` first when
   `DATABASE_MIGRATE_ON_START=false`). Without `ROUTER_SYNC_TOKEN` nothing else changes.
2. Benchmark the allowed models, write the profiles file, set `ROUTER_SYNC_TOKEN`, restart Management.
3. Start the router, wait for `/readyz`, then add the virtual model to the gateway.

Rollback: remove the virtual model or stop the router (the gateway serves its fallback); previous Management image: the
new columns stay and are ignored.

## PR text

The text of the planning pull request is kept in the pull request itself. Each build milestone states: database schema
(M3: migration 2; else none), HTTP API (M2, M3: two `/router/` paths; M3: fields of the decision list), environment
variable names (D3), `providers.json` fields (none), Docker image (M4: new router image; Go image unchanged).
