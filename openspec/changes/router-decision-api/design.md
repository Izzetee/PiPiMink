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
leaves the caller's allowlist and what the gateway serves; a model without evidence never wins by accident; a failure
yields a safe default answer or a fast error; every fallback is countable; no prompt content persists; proxy mode
and its tests stay untouched; an old instance in proxy mode works after the upgrade with no new setting.

**Non-Goals:** gateway catalog, profiles beyond an allowlist, console work, a mode switch, any LLM call, a gateway fork
or plugin, ExtProc (see proposal, Out of scope).

## Decisions

### D1 Plan only, five build milestones (decided)

One change, five pull requests, each one review cycle and independently mergeable:

| Milestone | Content | Language | Usable result |
| --- | --- | --- | --- |
| M0 | spike with go/no-go: workspace, evaluation sets, the pure scorer (D6), keywords, local models, measurement in process (D17, D18) | Rust | measured decision, no service |
| M1 | the router service deciding from a fixture snapshot (D2 to D5, D8, D10, D11, D14 validation), measured over HTTP | Rust | runnable binary with a fixture snapshot |
| M2 | snapshot endpoint and profiles file in Management; fetch and persistence in the router (D3, D14, D15) | Go, Rust | decisions on live data |
| M3 | decision records: migration 3, intake, analytics, router queue (D9, D16) | Go, Rust | decision log |
| M4 | router image, example, docs (D12, D19) | Docker, docs | deployable router |

M0 is kept code, not a throwaway: M1 continues with its crate, its production scorer, the evaluation sets and the tool.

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
  never reaches a log line, an error or a metric. Management never holds `ROUTER_TOKEN`. An unset token has no digest,
  so an empty value (`Bearer` and one space with nothing behind it) never matches, on either side.
- Limits before authentication, constants for each listener: the request headers within 5 seconds, 60 seconds idle, at
  most 256 open connections (a further one is accepted only when one closes).
- Rejections write at most one log line per second and cause, with the count since the last one.

### D3 Configuration (decided)

Router (environment only; a start error names the variable and never its value):

| Variable | Default | Rule |
| --- | --- | --- |
| `ROUTER_TOKEN` | none | required, ≥ 32 characters |
| `ROUTER_TOKEN_PREVIOUS` | empty | when set ≥ 32 characters and `ROUTER_TOKEN` is set |
| `ROUTER_SYNC_TOKEN` | none | required, ≥ 32 characters |
| `ROUTER_SYNC_TOKEN_PREVIOUS` | empty | as above with `ROUTER_SYNC_TOKEN`; used only to verify the snapshot file (D14) |
| `ROUTER_MANAGEMENT_URL` | none | required, `http` or `https` origin without user information, path or query |
| `ROUTER_SNAPSHOT_FILE` | `/var/lib/pipimink-router/snapshot` | absolute path |
| `ROUTER_SNAPSHOT_MAX_AGE` | `72h` | `1h` to `720h` (owner decision O2) |
| `ROUTER_DECISION_BUDGET` | `700ms` | greater than 0, below `10s` (approved Q2) |
| `ROUTER_MAX_REQUEST_SIZE` | `10485760` | 65536 to 33554432 bytes (D8, memory budget) |
| `ROUTER_CLASSIFIER` | `auto` | `auto` or `keywords`; `auto` = what M0 decided (D5) |
| `ROUTER_LISTEN`, `ROUTER_OPS_LISTEN` | `0.0.0.0:8090`, `0.0.0.0:8091` | socket addresses |

No gateway token (current or previous) may equal a sync token (current or previous): start error. Durations accept an
integer with `ms`, `s`, `m` or `h`. M1 may start without `ROUTER_MANAGEMENT_URL` and
`ROUTER_SYNC_TOKEN` (a plain fixture snapshot through a test-only constructor, never through a setting).

Management (Go, `Config`, read in `Load()`): `ROUTER_SYNC_TOKEN` (empty: both `/router/` paths answer `401`),
`ROUTER_SYNC_TOKEN_PREVIOUS`, `ROUTER_PROFILES_FILE` (default `router-profiles.json` in the working directory; read only
when `ROUTER_SYNC_TOKEN` is set; then missing or invalid is a load error). Load errors are also a previous sync token
without the current one and a sync token (current or previous) equal to `ADMIN_API_KEY`. All names of this section are
reserved names in `internal/config/readonly.go` (vault and `api_key_env` reject them), also those Management does not
read. They are not in the settings registry. Management logs at start either `Router sync disabled (ROUTER_SYNC_TOKEN
not set)` or `Router sync enabled: profiles=<n> clients=<n>`.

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
   the whole body within 5 seconds, else `408 {"error":"bad_request"}`. One of 32 permits is taken before the body is
   read and given back when the job of step 4 has really ended, also after a default answer. Without a free permit, or
   when the byte budget of D8 is used up: `503 {"error":"busy"}` at once.
2. Parse with a typed `serde` visitor that keeps only the text it needs (no full value tree): not an object → `400`;
   `messages` missing, `null` or not an array → `400`; `requested`, `client`, `session`: string or `null`, else `400`;
   `hints`: object or `null`, else `400`; a repeated known top-level field → `400`; nesting deeper than 128 → `400`.
   Unknown top-level fields are ignored. **One rule for identity fields:** `client` and `requested` (and `user` of
   `routing-profiles`) with more than 128 characters or a control character → `400`. They are refused, not cut, because
   a cut name could equal another client's name; the first plan's cut of the stored requested name is retired. So every
   later use (log, queue, record, intake) has the same bound. `session` and `hints` are checked and dropped. While
   parsing, at most 16384 bytes of text are kept per role (`system`, last `user`). Messages that are not objects, have
   no string `role` or have content of another shape are skipped; content parts other than
   `{"type":"text","text":<string>}` are skipped. Every `400` body is `{"error":"bad_request"}`; nothing from the
   request is echoed.
3. No usable snapshot (D14) → `503 {"error":"no_snapshot"}`. Profile: listed client → its profile; else
   `default_profile`; else `403 {"error":"unknown_client"}` (approved Q1), whatever the client requested (O8). The log
   line of `unknown_client` carries no client value.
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
{"model":"backend/model-b","reason":"category=coding evidence=category candidates=3 score=0.80 margin=0.04 ms=840 decided=benchmark","decision_id":"2f1c6a3e-8a4b-4c1d-9e2f-0a1b2c3d4e5f"}
```

### D5 Category detection (normative start; M0 measures the final choice)

The prompt decides the category and nothing else. Crate `pipimink-router-core` has one trait,
`Classifier::classify(&self, input: &str) -> Category`, where `Category` is one of the seven benchmark categories or
`general`. The operator's own categories come before it (below). Five variants are measured in M0 (D17): **(a)** keywords
in English and German, **(b1)** a small self-trained model and **(b2)** a ready-made multilingual model, each inside the router on the CPU, **(c1)** and
**(c2)** keywords with b1 or b2: the keyword result when its count leads the second category by at least 2, else the
model's.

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

**Own categories** (`benchmark-v2` D10). Before the classifier runs, the snapshot's own categories are matched by the
words the operator confirmed: fold as above; a term matches where it starts at the beginning of a word; each counts
once, one with a space counts 2; the category with most points wins when it has at least 2, equal points by name (byte
order). Without such a winner the classifier decides. So the result type is a built-in category, `general` or an own
name; the classifier, its training and the M0 measurement know only the first two. Table test: the one of
`benchmark-v2` D10, in `classify.rs`.

A word begins at a character when it is the first of the folded input, or the character before it does not have the
property `Alphabetic`, is not of the general category `Nd`, `Nl` or `No`, and lies in none of these ranges: U+0300 to
U+036F, U+0483 to U+0489, U+1AB0 to U+1AFF, U+1DC0 to U+1DFF, U+20D0 to U+20FF, U+FE20 to U+FE2F. Known limit: a mark
outside these ranges separates words when it is not `Alphabetic`, such as U+094D. The ranges are chosen for English and
German and for marks on Latin, Greek and Cyrillic letters. In Go `unicode.IsLetter` alone is not enough: `Alphabetic` is
`L`, `Nl` and `Other_Alphabetic`.

One function, `detect_category(input, snapshot, classifier)`, holds this order, and decision, preview and evaluation call
only it. So the planned change `category-similarity` adds one step between terms and classifier and touches neither the
trait nor the callers. If b2 or c2 ships, its code keeps "text to vector" as a function separate from the classification
layer, because that step would use the same vector. Nothing else is prepared; no unused field or switch is built.

M0 may change keywords only with a higher measured share on the tuning set (D18); the table test stays green or its
changed rows are named in the M0 result.

**Local model (b1, b2).** Its files are part of the image (compiled in or files below `/usr/share/pipimink-router/`),
never downloaded at run time; their SHA-256 is checked before they are parsed. `ROUTER_CLASSIFIER=keywords` turns it
off. A missing, wrong (SHA-256 compiled in) or failing model never stops the router: it logs one line, sets
`pipimink_router_classifier_info{kind="keywords"}` to 1 and decides with keywords.

For b2 (owner decision of 2027-01-02) the model input is cut to 128 tokens. Which part of a long input is kept is
decided and tested in task 2.9: the system text comes first and could push out the user's question.

### D6 Scoring and missing evidence (normative; owner decisions O1 and, in `benchmark-v2`, B2 and B4)

Candidates = the profile's `models` that the snapshot lists as available. For category `c` and the decision time `now`:

**Evidence.** The snapshot holds per model and category `score`, `margin` (half the 95 % interval, at most 1), `results`
(number of distinct tasks), `latency_ms` and `last_run_at`, all from the yardstick that counts (`benchmark-v2` D8). A
category counts as *measured* when `results ≥ 2`. `last_run_at` belongs to the newest complete measurement of the
category; an incomplete repeat changes nothing.

| Level | Condition | B and its margin h |
| --- | --- | --- |
| 2 `category` | `c` is measured | `score(c)` and `margin(c)`, both times 0.9 when `last_run_at` is older than 180 days |
| 1 `overall` | `c` is not measured (or is `general`) and more than half of the active categories are (4 of the built-in 7) | sum of the measured categories' values, each with the same age factor, divided by the number `N` of **all** active categories; `h = sqrt(Σ h²) / N` |
| 0 `none` | neither | no B; the model cannot win |

Active categories are those of the snapshot field `categories`. At level 1 a missing category counts as 0, so that all
models share one basis and a failed or skipped category never helps. `general` has no benchmarks of its own, so level 2
cannot occur for it; named categories and `general` may both use level 1 before the default answers. Candidates are
ranked by **level first**. So a model without results for a category never beats one that has them, whatever its
self-assessed tags say. When every candidate has level 0 the answer is the profile's `default_model` with cause
`no_evidence`: the operator's own choice, not chance. A future `last_run_at` counts as `now`.

**Latency**: level 2 `latency_ms` of `c`, level 1 the mean over all active categories when every one is
measured with a known latency, else unknown. Latencies are compared exactly; the reason and the candidate list show
whole milliseconds, half rounded up.

**T** (tags): lower-case each string of `strengths` and `weaknesses`. `1.0` if a strength contains a term of `c`; else
`0.0` if a weakness contains one; else `0.5`. `general` and own categories → `0.5`.

| Category | Tag terms |
| --- | --- |
| `coding` | `code`, `coding`, `programming`, `debug`, `software` |
| `coding-security` | `security`, `secure`, `vulnerab` |
| `reasoning` | `reason`, `logic`, `math`, `analytic` |
| `summarization` | `summar`, `condens` |
| `instruction-following` | `instruction`, `format`, `structured` |
| `creative-writing` | `creative`, `story`, `poetry`, `fiction`, `narrative` |
| `factual-qa` | `fact`, `knowledge`, `trivia`, `question-answer` |

**Rank.** Repeat on the remaining models until none is left:

1. Take the highest level present; `best` = its model with the highest `B` (equal `B`: the smaller `h`, then the name).
2. **Equal to the best** is every model `m` of that level with
   `B(best) − B(m) ≤ min(0.10, sqrt(h(best)² + h(m)²)) + 1e-9`. The others are out of this round.
3. **Speed**: of these keep the ones with a latency up to 1.2 times the lowest known one; when none is known, keep all.
4. **Benchmark again**: let `F` be the set left now. Remove every model `m` for which **any** `x` in `F` has
   `B(x) − B(m) > min(0.10, sqrt(h(x)² + h(m)²)) + 1e-9`. All comparisons use `F` as it was before this step, so the
   order plays no part, and the one with the highest `B` always stays. So tags never lift a model over one in `F` whose
   benchmark is clearly better.
5. **Tags**: keep those with the highest `T`.
6. The first by name (byte order) gets this rank.

Every comparison is against the best, the fastest or the fixed set of the round, never between neighbours, so the result
is a total order that does not depend on the input order. "Equal" for pairs is not transitive and must not be used in a
sort. The cap 0.10 (one point of the judge's scale) keeps a badly measured model from being equal to everything. No cost
term here; `routing-profiles` adds it right after speed. Candidates of level 0 come behind all others, ordered by tags
and then name; this order never decides an answer.

**Reason** (at most 200 ASCII characters): `category=<c> evidence=<level> candidates=<n> score=<B> margin=<h> ms=<latency
or none> decided=<d>`, two decimals for `score` and `margin`. `<d>` says what decided against the runner-up (rank 2):
`only` (one candidate), `evidence` (it has a lower level), `benchmark` (it was not equal to the best of round 1, or fell
out in step 4), `latency` (step 3), `tags` (step 5), `name`. Default answers: `default=<cause>`.

Test cases (`router/core/tests/score.rs`; `m-a`, `m-b`, no tags, latency 1000 ms, margin 0.04 per category unless
stated, category `coding`, seven active categories):

| Case | `m-a` | `m-b` | Winner, `decided` |
| --- | --- | --- | --- |
| measured beats measured | 0.9 (5 results) | 0.6 (5) | `m-a`, `benchmark` |
| unmeasured with best tags | 0.4 (5), no tag | none at all, strength `code-generation` | `m-a`, `evidence` |
| unmeasured with good other categories | 0.4 (5) | four others at 0.95 | `m-a`, `evidence` |
| single lucky result | 0.6 (5) | 1.0 (1) | `m-a`, `evidence` |
| both only `overall` | four others at 0.7 (5 each) | four others at 0.8 (5 each) | `m-b`, `benchmark` (0.457 vs 0.400, interval 0.016) |
| `general`, one with fewer categories | four at 0.9 (5 each) | the same four at 0.9, three at 0.4 (5 each) | `m-b`, `benchmark` (0.686 vs 0.514) |
| old result discounted | 0.80 (5), 200 days old, margin 0.01 | 0.75 (5), 10 days old, margin 0.01 | `m-b`, `benchmark` (0.72 vs 0.75) |
| old but clearly better | 0.95 (5), 200 days old | 0.60 (5), 10 days old | `m-a`, `benchmark` (0.855 vs 0.60) |
| old, then measured again | 0.80 (5), again complete 10 days ago, margin 0.01 | 0.75 (5), 10 days old, margin 0.01 | `m-a`, `benchmark` (no factor) |
| equal, one faster | 0.80, 1500 ms | 0.77, margin 0.03, 600 ms | `m-b`, `latency` (interval 0.05) |
| equal, same speed | 0.80, 1000 ms | 0.77, 1100 ms, strength `code-generation` | `m-b`, `tags` |
| equal, latency unknown | 0.80, unknown | 0.78, 900 ms | `m-b`, `latency` |
| cap of the interval | 0.90, margin 0.43 | 0.75, margin 0.02, 100 ms | `m-a`, `benchmark` (0.15 > 0.10) |
| weakness tag | 0.7 (5), weakness `code-generation` | 0.7 (5), no tag | `m-b`, `tags` |
| tags against benchmark | 0.9 (5), weakness `code-generation` | 0.6 (5), strength `code-generation` | `m-a`, `benchmark` |
| nobody measured | none | none | `default_model`, `no_evidence` |
| `general`, overall | 0.8, 0.7, 0.6, 0.5 in four (5 each) | three others at 0.99 (5 each) | `m-a`, `evidence` |
| `general`, nobody | three at 0.99 (5 each) | none | `default_model`, `no_evidence` |
| equal in everything | 0.7 (5) | 0.7 (5) | `m-a`, `name` |

Four chains, each with every input order:

| `m-a` | `m-b` | `m-c` | Rank |
| --- | --- | --- | --- |
| 0.80, 1500 ms | 0.76, 1000 ms | 0.72, 500 ms (interval between any two 0.057) | `m-b`, `m-a`, `m-c` (by pairs `m-c` would beat `m-b`, `m-b` `m-a` and `m-a` `m-c`) |
| 0.7 − 1.6e-9 | 0.7 − 0.8e-9 | 0.7, all with margin 0 | `m-b`, `m-c`, `m-a` |
| 0.80, margin 0.09, 1500 ms | 0.76, margin 0.01, 1000 ms | 0.71, margin 0.01, 1000 ms, strength `code-generation` | `m-b`, `m-c`, `m-a` (all equal to `m-a`, but `m-c` not to `m-b`, so its tag does not win) |
| 0.76, margin 0.01 | 0.80, margin 0.09 | 0.71, margin 0.01, strength `code-generation`, all 1000 ms | `m-a`, `m-c`, `m-b`, `decided=benchmark` (both equal to `m-b`, but `m-c` not to `m-a`) |

### D7 No LLM in the decision (decided by the owner)

The optional LLM tie-breaker of the first plan (`ROUTER_LLM_TIEBREAK`) is removed without replacement, together with its
outcome `tiebreak`, its cache counter and the change of `internal/llm`. While answering, the router opens no connection:
the decision is a pure function of the input, the snapshot and the time. The number D7 is not reused.

### D8 One invariant, default answers, budget and limits (normative; the default budget is approved as Q2)

**Invariant for every `200`, scored or default:** the model is in the resolved profile's `models` **and** the active
snapshot lists it as available. From `gateway-catalog` on, "available" also means: served by the gateway. There is no
exception for the `default_model`. When a default answer is due and the snapshot does not list the `default_model`, the
answer is `503 {"error":"no_safe_default"}`, at once. An empty candidate set always ends there, because a listed
`default_model` is itself a candidate.

- The budget starts after step 2 of D4. Ranking and classification run on a blocking pool with as many workers as CPUs,
  at most 4; waiting for a worker counts. Not ready in time → `default_model`, cause `budget`; a panic is caught →
  cause `error`; no evidence → `no_evidence`. Defaults answer `200` with the profile's `reasoning_effort`.
- A job that gets its worker after the budget has passed returns before it starts. A running job cannot be stopped, but
  it holds its permit (D4 step 1), so at most 32 jobs exist at any time.
- Default answers log one line with cause, client and profile; rejections as in D2; scored answers log nothing. When a
  snapshot becomes active, one warning per profile names a `default_model` that the snapshot does not list.
- **Memory budget, below 512 MiB in total:** 128 MiB for bodies in flight (each byte read counts twice, for the body and
  its decoded text; reserved while reading, otherwise `503 busy`), 96 MiB for the active and the next snapshot, 24 MiB
  for the record queue, 32 MiB for connections, 224 MiB for the process with its classifier. The sum is 504 MiB. Six
  bodies of 10 MiB fit at once; ordinary requests of 1 MiB use all 32 permits.
- **Targets to confirm by measurement, not promises.** A missed target names the value and the owner decides; the number
  is never edited silently.

| Gate | From | Input | Load | Limit |
| --- | --- | --- | --- | --- |
| classify and rank, in process | M0 | 2 KiB and 16 KiB, 20 candidates | 2000 sequential each | p95 < 5 ms (keywords), < 30 ms (local model) |
| process with classifier | M0 | 16 KiB | 2000 sequential | peak ≤ 224 MiB |
| answer over HTTP | M1 | 2 KiB and 16 KiB, 20 candidates | 2000 sequential each | the same p95 limits, first body byte to end of answer |
| large body over HTTP | M1 | 1 MiB | 200 sequential | p95 < 300 ms |
| whole process | M1 | 32 parallel of 10 MiB, escaped text in `system` and `user`; 16 MiB snapshot | 10 rounds | peak < 512 MiB, answers only `200` or `503 busy` |
| whole process, everything at once | M3 | the M1 load while a new 16 MiB snapshot is fetched and activated every 5 s, running decisions still hold the old one, and the record queue is full with a batch waiting for its retry | 10 rounds | the same; the numbers of answered and refused requests are printed |

The 504 MiB are an allocation target; only the last row tests it. `router-eval` measures against the release build,
`scripts/router-check.sh --eval` runs the M0 rows and `--http` the M1 and, once built, the M3 row (D17, D19).

### D9 Decision log (decided; storage form approved as Q6)

Migration `internal/database/migrations/sql/00003_routing_decision_source.sql`:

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
| `pipimink_router_defaults_total` | counter | `reason`: `budget`, `no_evidence`, `error` |
| `pipimink_router_rejected_total` | counter | `reason`: `unauthorized`, `bad_request`, `too_large`, `unknown_client`, `busy`, `no_snapshot`, `no_safe_default` |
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
  rotation, both listeners, `requestTimeout` above `ROUTER_DECISION_BUDGET`, CEL with brackets is quoted in YAML lists,
  header reads need a presence check, the cache key includes `apiKey.client`, `llm.models` lists concrete names, profile
  model names = gateway names = registry names, `reasoning_effort: callout.body.reasoning_effort` only when every
  profile sets it, benchmarks are needed for every allowed model (D6), staleness (D14).
- **Failed callouts.** A `400`, `403`, `503` or failed callout does not deny the request: with `failureMode.fallback`
  the gateway serves that model (spike T7, T8), and it checks `allowedModels` only against the requested name. So the
  section gives two safe ways: the operator checks that the fallback suits **every** key that may request the virtual
  model, also keys that the router would refuse, or he leaves `failureMode` out and the gateway refuses the request
  (its default is fail-closed). The example uses the first and says so in a comment.
- **Withdrawing access at once.** A change in PiPiMink reaches a running router within 15 seconds, but a router without
  Management keeps the old rights for up to 72 hours, and the gateway does not prevent it. At once works only: a
  client: delete its gateway key; a model: remove it from the gateway's `llm.models`; one client's right to one model:
  restart the router without its snapshot file, or delete the client's key. That restart does not empty the gateway's
  decision cache, so a cached answer still counts until its `ttl` (here 10 minutes) ends, unless the operator turns the
  cache off or empties it. The same time is added to every change made in PiPiMink; who needs changes within the 15
  seconds (conditions: D14) leaves the `cache` block out.
- **Also said there:** prompts and tokens cross the network between gateway, router and Management in clear text unless
  the operator puts TLS in front; disabling a model that is a profile's default ends that profile's default answers
  (`no_safe_default`).
- `.env.example`: commented names and defaults. `router-profiles.example.json` (D3). `docker-compose.router.yml`: a
  separate optional file that publishes no port, so the present start commands do not change. Swagger for the two
  `/router/` paths (admin-side documentation), regenerated `docs/`. `CHANGELOG.md` under `[Unreleased]`.

### D13 Workspace layout (decided)

```text
router/
  Cargo.toml            workspace, resolver, lints, rust-version = the pin of df/sandbox/Dockerfile
  Cargo.lock            committed
  .gitignore            target/ (nested file; the root .gitignore is a guardrail path)
  core/                 library pipimink-router-core: snapshot types and validation, request parsing, classify, score,
                        reason; no async, no network, no file access, no clock (the time is an argument)
  service/              binary pipimink-router: listeners, auth, budget, fetch, snapshot file, record queue, metrics
  deny.toml             sources, licences, advisories, bans (D19)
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
byte for byte with `snapshot-v1.json`, a Rust test loads that file; a Rust test writes `decisions-v1.json` (every reason
in it is a real ASCII reason of D6), a Go test accepts it.

Lints: `unsafe_code = "forbid"`, clippy `all` plus `unwrap_used`, `expect_used`, `panic`, `indexing_slicing`,
`await_holding_lock` as errors outside tests. Dependencies: few, from crates.io only, default features off. Planned:
an async runtime, an HTTP server and client, `serde`, `serde_json`, SHA-256, HMAC, constant-time comparison, UUID. No
crate name, version, licence or size is verified yet (no Rust tool in the planning sandbox): **to verify in the spike**
by `cargo metadata --locked` (versions, licences) and `cargo tree -d`; task 2.1 records the list, and separately, with a
reason for each, every crate with a build script, a procedural macro or a native library (`links`), because their code
runs or links at build time. A later addition to that second list is named in the PR text. Accepted licences:
Apache-2.0, MIT, BSD-2-Clause, BSD-3-Clause, ISC, Zlib, Unicode-3.0; another one is an owner question.

### D14 Snapshot from Management to the router (decided; the maximum age is owner decision O2)

**Fetch, not push.** The router calls `GET /router/snapshot` at start and every 5 seconds with `If-None-Match`. So
Management needs no router address, any number of routers works, and a router that starts late needs no special case.

A change is active in the router **within 15 seconds under two conditions**: no fetch fails, and building, sending and
activating the document together take at most 5 s. The sum is 5 s builder cache, 5 s poll and those 5 s; tasks 4.4 and
6.5 measure them with the largest document. A slower fetch that still succeeds within its 10 s timeout makes it up to
20 seconds. After a failure the router waits 5, 10, 20, 40, then 60 seconds, so recovery takes up to 60 seconds more.

Connect timeout 2 s, total 10 s, body at most 16 MiB, redirects are not followed, proxy variables of the environment are
ignored (also for D16).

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
      "benchmarks": {
        "coding": {"score": 0.91, "margin": 0.03, "results": 20, "latency_ms": 840, "last_run_at": "2026-12-01T08:00:00Z"}
      }
    }
  },
  "categories": {"coding": {}, "tax-letters": {"terms": ["einspruch", "steuer"]}}
}
```

`models` holds only available models that a profile names; unreadable tags become empty lists; `latency_ms` may be
`null`; the order of `models` in a profile is kept. `categories` holds every routable category (`benchmark-v2` D10),
called active here, as an object with the optional field `terms`, the words the operator confirmed; built-in ones have
none. It is an object and not a list, so a later way of detection gets a field of its own beside `terms`. `margin`, the
latency per category and `categories` were added to schema 1 before anything was built, so the number stays 1. It holds
no prompt, also no example prompt of a category, no benchmark answer, provider address, key or user data. Builder
`internal/routersync/snapshot.go`; source is the database (models and the evidence below) plus the profiles, so every
Management replica gives the same bytes; a result is reused for 5 seconds. A database error → `503`.

**Untrusted values.** Tags and scores come from models and judges, so one bad value must not stop all updates, client
removals included. The builder keeps at most 64 strings per tag list, each at most 64 characters, and drops the rest. It
leaves out results of categories that are not active, and a single category entry with an unusable value (score or
margin not finite or outside 0 to 1, `results` or latency out of range) and logs the model's name; the model and its
other entries stay. A category with a bad name is left out with its results, and a bad term is dropped. Then it checks
its own result with the limits below, the 16 MiB included; a result that fails is not served: `503` and one error line
with the cause.

**Evidence** comes from `EvidenceForRouter()` of `benchmark-v2` D9: complete categories of one yardstick per category,
never results of the old benchmark. There is no query of its own here.

**Versions.** `schema` is an integer from 0 to 2^64 − 1. Management emits exactly one; a router accepts its own and the
previous one (schema 1 has none). Another value in that range is `unsupported_schema`; anything else (negative, larger,
not an integer, missing) makes the document invalid. A new field that would change a decision when ignored needs a new
number; other unknown fields are ignored. Upgrade the router first, then Management. An unsupported schema counts as
`unsupported_schema` and the last good snapshot stays. This breaks the former dependency cycle: **schema 1 carries the
profiles of the file** and needs nothing from `routing-profiles`; that change later raises the schema to 2 (weights,
tags, overrides, subjects, cost tiers) and feeds it from the database.

**Validation** in `core`, the same for network and disk: the limits of D3, scores and margins finite in 0 to 1, `results` 0
to 1000000, RFC 3339 times, at most 57 categories whose names are built-in or match `^[a-z0-9][a-z0-9_-]{0,39}$` and are
not `general`, at most 40 terms of 3 to 64 characters without control characters each and none for a built-in one,
`benchmarks` only for listed categories, the tag limits above, `default_model` in `models` of its profile, at
most 20000 models. An invalid snapshot is rejected as a whole; the last good one stays active. A body whose SHA-256 is
not its `ETag` is invalid.

The following rules also hold, and the builder follows them:

- **Times** have one form, `YYYY-MM-DDTHH:MM:SSZ`: UTC, whole seconds, upper case, seconds 00 to 59. Offsets,
  fractions, lower case and leap seconds are invalid. The builder converts to UTC and cuts to whole seconds; the 180 days
  of D6 are compared in whole seconds.
- **Numbers** must be finite for the router's JSON reader, anywhere, also in an unknown field. Above 1e308 it may refuse
  a number that would just fit, depending on its spelling. The builder writes scores, margins and counts only, so it
  never comes near.
- **Texts**, keys included and also below an unknown field, have at most 1024 bytes after decoding.
- **Reading** has two steps. A first pass over the whole document checks syntax, repeated keys, nesting (objects and
  lists at most 127 levels deep, the document included), numbers, the length of texts and the limit of 20000 keys per
  object, and stores no values. Only then are the fields read into the types, and that stops at the first entry beyond
  the limit of a field: 64 tags per list, 40 terms, 200 models of a profile, 100 profiles, 10000 clients, 20000 models,
  57 categories and 57 benchmarks of a model. When a document breaks several rules, which one is reported is not fixed;
  it is rejected in every case.
- **Repeated keys.** No object uses a key twice. The first pass compares 64-bit hashes of the keys with a random seed,
  so a repeated key is always found; the chance that it refuses a valid document is about 1 in 10^11 per object of 20000
  keys, and the next fetch uses another seed.
- **Tags.** The router keeps each tag list as one lower-cased text with line feeds between the tags,
  lower-cased character by character, like the terms.
- **Terms** are judged after folding (D5): 3 to 64 characters, the first one a letter or digit, no white space at the
  end, and no two terms of one category equal. The router takes every alphabetic or numeric character as letter or
  digit; the builder keeps a term only when it starts with a Unicode letter or decimal digit, and drops one that breaks a
  rule. Folding lower-cases character by character, so `İ` becomes two characters.
- A score or margin of `-0.0` is read as `0.0`.

The router sends `If-None-Match` only with the `ETag` of the active, validated snapshot; a `304` to a request without it
counts as `invalid`.

**File.** After each accepted change, and at most every 5 minutes to renew the confirmation time, the router writes
`ROUTER_SNAPSHOT_FILE`: line 1 `pipimink-snapshot 1 <confirmed_at> <hmac>`, then the body. `<hmac>` is HMAC-SHA256 over
`<confirmed_at>`, a newline and the body, with a key derived from `ROUTER_SYNC_TOKEN` (HMAC-SHA256 of the text
`pipimink snapshot file v1`). Temporary file in the same directory, created exclusively with mode `0600`, `fsync`, then
rename; the directory is expected with `0700`. At start the file must be a regular file of at most 16 MiB + 256 bytes
(no symbolic link), have a valid HMAC (current or previous sync token), a confirmation time not more than 5 minutes in
the future, and pass the validation; otherwise it is ignored with one log line that names the cause (`missing`,
`unreadable`, `bad_mac`, `in_future`, `invalid`, `too_old`) and the router waits for Management. A file found `too_old`
at start is also deleted, like one that gets too old while the router runs. An unwritable directory never stops
decisions: one log line and `snapshot_store_errors_total`.

**Staleness.** Only two answers confirm: a `200` whose document was fully validated and activated, and a `304` to a
request that carried the `ETag` of the active snapshot. A rejected document changes neither the confirmation time nor
the stored `ETag`, and the file is not rewritten. Without a confirmation the router goes on deciding for
`ROUTER_SNAPSHOT_MAX_AGE` (default 72 hours, a weekend; owner decision O2), then answers `503 no_snapshot` and deletes
the file, because it may hold user names from schema 2 on. A later confirmation makes the snapshot in memory usable
again.

Until then a removed client or a withdrawn model can still be used. **The gateway does not prevent this**: it stops a
client only when its key is deleted, and it checks `allowedModels` only against the requested name, so it forwards to a
model that was taken from the client in PiPiMink. D12 lists what withdraws access at once.

Known limits: an older genuine file put back by someone with access to the volume is accepted within the maximum age,
and a clock set back while the router is stopped extends it. While it runs, the age is the larger of wall clock and
monotonic clock.

### D15 Trust edges and tokens (decided)

| Edge | Who proves itself | Secret | Held by | Opens |
| --- | --- | --- | --- | --- |
| gateway → router | gateway | `ROUTER_TOKEN` | gateway, router | `POST /v1/route` of the router |
| router → Management | router | `ROUTER_SYNC_TOKEN` | router, Management | `GET /router/snapshot`, `POST /router/decisions` |
| Management → router | nobody in this change | none | none | nothing (`routing-profiles` adds it, D20) |
| disk → router | file | key derived from `ROUTER_SYNC_TOKEN` | router | the last good snapshot |

- **Least privilege.** The router holds no admin key, no provider key and no database access. Management does not hold
  `ROUTER_TOKEN`. A stolen `ROUTER_TOKEN` yields model names for guessed client names; a stolen `ROUTER_SYNC_TOKEN`
  yields model, profile and client names, from schema 2 on also user names (often email addresses), and false rows in
  the decision log. The snapshot file on the router's volume holds the same names; SETUP says so.
- **Management side.** `authMiddleware` gets an exact-path branch before its other phases for the two `/router/` paths:
  only `Bearer`, digests compared in constant time with `ROUTER_SYNC_TOKEN` and `ROUTER_SYNC_TOKEN_PREVIOUS`;
  `X-API-Key`, `ppm_` tokens and sessions are `401`; the sync token opens no other path, with `REQUIRE_AUTH_FOR_CHAT` on
  or off (where it is off, an anonymous chat request stays anonymous with that token).
- **Network.** Only the gateway needs to reach port 8090, only the router needs `/router/` of Management; SETUP says to
  keep both inside the private network and to block `/router/` at a public reverse proxy. `https` for
  `ROUTER_MANAGEMENT_URL` verifies certificates and has no switch to turn that off; `http` is for the same host or a
  private container network, and the router logs one warning for it. Server TLS in front of the router is the
  operator's proxy. TLS crates and their C compiler need are to be verified: for `linux/amd64` in the spike, for
  `linux/arm64` by CI (H2b).
- **Rotation without a gap.** Accepting side first: `*_PREVIOUS` = old value, new value in the main variable, restart;
  then the sending side; then remove `*_PREVIOUS`. For `ROUTER_SYNC_TOKEN` the accepting side is Management; the router
  then gets the new value and, for its file, the old one as `ROUTER_SYNC_TOKEN_PREVIOUS`.
- **Tampered input.** A snapshot from a taken-over Management can steer choices; the router cannot prevent that, but its
  answers are still only names, and the gateway serves only models of its own `llm.models`.

### D16 Decision records from the router to Management (decided)

- After an answer is written, its record goes into a bounded in-memory queue. At most 10000 records are held, **the
  batch in flight or waiting for a retry included**. Full → the **new** record is dropped and counted; the answer is
  never delayed (`try_send`, no lock across an await).
- One background task sends `POST /router/decisions` every 2 seconds and every 30 seconds without records (heartbeat). A
  batch ends at 500 records or before its encoded body would pass 1000000 bytes. Timeout 5 s. A network error, `5xx` or
  `401` keeps the batch and retries after 2, 4, 8, … 60 seconds; any other `4xx` drops the batch (`rejected`). At
  shutdown it tries for 3 seconds, then counts the rest as `shutdown`. Records are not written to disk: a lost record
  costs a log line, never an answer.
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
     "profile": "standard", "requested": "auto", "model": "backend/model-b", "reason": "category=coding evidence=category candidates=3 score=0.80 margin=0.04 ms=840 decided=benchmark",
     "fallback_reason": "", "duration_us": 840}
  ]
}
```

- **Envelope and heartbeat**, checked first; a violation is `400` and stores nothing:

  | Field | Rule |
  | --- | --- |
  | `schema` | integer; Management accepts its own number and the previous one |
  | `instance`, `started_at` | UUID; RFC 3339 |
  | `version` | `^[0-9A-Za-z.+-]{1,32}$` |
  | `snapshot` | `null` without a usable snapshot, else `etag` (64 hex) and `confirmed_at` |
  | `classifier` | `keywords`, `model` or `both` |
  | `counters` | integers ≥ 0 since `started_at`: `served`, `defaults`, `records_dropped`, and `rejected` by the reasons of D10; a missing reason is 0 |
  | `records` | array of 0 to 500 |

  Unknown fields and unknown reasons are ignored and not stored, so a later router may add one without a new number
  (`routing-profiles` adds only the counter `not_allowed`; a record never holds the request's `user`).
- **Records** (`internal/routersync/decisions.go`, handler in `cmd/server/router_sync_handlers.go`): each is checked
  (UUID, time not older than 7 days and not more than 5 minutes ahead, the identity rule of D4, names matching their
  patterns, `reason` ≤ 200 printable ASCII characters, known cause). Bad ones are skipped. The answer is
  `200 {"accepted":n,"rejected":n}`; a `decision_id` already stored counts as accepted. A database error answers `503`
  and stores nothing of the batch, so the router retries. `source`, `user_id` and the empty prompt fields are set by
  Management, never taken from the router.
- Management keeps the last heartbeat per `instance` in memory (at most 32, dropped after 10 minutes; a 33rd replaces
  the one heard longest ago) for the console (`console-2` M0). It is information, not state: a restart loses it, and
  with several Management replicas each shows only the routers that reported to it.

### D17 Spike M0 and go/no-go for the local model (decided; owner decisions O4 and O6)

Measured are five variants: (a) keywords, (b1) the self-trained model, (b2) a ready-made model, (c1) and (c2) keywords
with b1 or b2. All use the production scorer of D6 over the fixture `models.json`, in process and without HTTP.

- **Model b1**: a linear classifier over hashed character and word n-grams, trained by `router-eval train` from
  committed synthetic prompts in both languages; deterministic (fixed seed), so the committed weights can be rebuilt and
  compared. No licence question, no download. Size and accuracy: to measure.
- **Model b2** (owner decision O4, not the planner's recommendation): a pretrained multilingual sentence-embedding model
  with a small classification layer trained on the same prompts as b1. Ideas to check, **none of them verified**: the
  multilingual MiniLM and multilingual E5 small families. Whether a file exists that meets the rules below, its size,
  its licence and a fitting inference crate are all open.

**Gate before b2 (owner).** At the start of M0 the builder writes a sheet with one or more candidates
and asks the owner with `ask_question`. The sheet has for each candidate:

| Fact | Rule |
| --- | --- |
| exact file | one weights file, plus its tokenizer file if it needs one |
| hosts | the page host and the file host the download is redirected to, both by exact name, no wildcard |
| size | the files together at most 160 MiB, so that they can fit the 224 MiB of D8 |
| licence | of the weights, on the list of D13 |
| revision | an immutable commit id, no branch and no tag |
| SHA-256 | of each file |

The sandbox reaches no model host, so the builder cannot look these facts up. He marks every entry *unconfirmed* and
takes none from memory as a fact. The gate asks the owner to read the missing ones from the model's page in his own
browser (the second host shows in the address of the finished download) and to send them. If a fact cannot be had, the
candidate is out unless the owner answers how to go on. Possible answers: approve candidate X with these values, name
another, or go on without b2. Only an approved candidate goes on to task 2.9. The same question asks for the place of
delivery (below).

Changed by owner decision of 2027-01-02, after the approval of this plan: no model host is opened and nothing is
downloaded from one in the sandbox, so H5 is dropped. The hosts of the sheet are a record only.

**Rules for the file.** Only a data format that cannot run code: safetensors, or ONNX without custom operators; never
pickle. Each file, fetched or taken from the image, must have the size and SHA-256 of the gate before anything parses
it; a wrong fetched file is deleted, and the owner is asked. The same check runs in the spike, in CI and at each start
of the router. The files stay outside the worktree, are never committed to Git and never downloaded at run time; only
the small layer trained on them is committed. The inference crate's native libraries are named in `RESULT.md`.

**Delivery of the file (owner decision of 2027-01-02).** It replaces the proof in a fresh sandbox run before task 2.10
that the approved plan required.

- *Place:* `ghcr.io/izzetee/pipimink-router-model`, an artifact of the project's own container registry, readable without
  a login, so that CI needs no secret. It holds the model files with their `LICENSE` and `NOTICE`. The pinned sandbox
  image holds the same files. A build that downloads from a model host is excluded.
- *Pin:* `router/model.json` in Git holds place, digest, and size and SHA-256 per file. The pinned values and those
  compiled into the router are those of the owner's approval. `scripts/router-check.sh --fetch-model <dir>` is the only
  command that fetches the files.
- *Where the checks find the files:* in the sandbox the folder of the image,
  `/opt/models/paraphrase-multilingual-MiniLM-L12-v2/`; in CI and in the release workflow the folder that
  `--fetch-model <dir>` filled. Both are compared with the pin before anything parses them. A missing or wrong file is
  `FAIL`, never a silent change to keywords.
- *Delivery in M0,* as an input of the decision rule: it counts as proven when the owner named place and digest,
  `router/model.json` pins them and the files used for the measurement match that pin. b2 and c2 may therefore win in
  M0.
- *Proof of the fetch:* the first run in CI (H2b), before M1 starts. If that fetch fails for good, one iteration before
  M1 applies the decision rule again without b2 and c2 to the recorded numbers, restores the new winner from the
  measured commit and repeats the checks of task 2.11. The original result stays documented. M1 starts only when the
  repeated rule names a winner; if none may ship, M1 stays closed and the owner is asked with the table (step 4).

If b2 or c2 ships, each later check that needs the files gets them this way:

| Check | Runs in | File |
| --- | --- | --- |
| final measurement (2.10) | sandbox | folder of the image |
| `scripts/router-check.sh --eval` and `--http` (2.11, 3.6, 6.5, section 8, later changes) | sandbox and CI job `Router` | sandbox: folder of the image; CI: `--fetch-model` first |
| `dist` build and image (7.1, H2b, H3) | sandbox (build only), CI, release workflow | sandbox: folder of the image; CI and release: `--fetch-model` before the build; then copied in |
| `cargo test` | sandbox and CI | none: a small synthetic test file; no check of b2 or c2 |

`--eval` and `--http` are `FAIL` when a file is missing or does not match the pin, or when the classifier in use is not
the chosen one: a silent change to keywords never passes. Only `--without-model` runs them on keywords; it then prints
`note: model not checked` and never counts as a check of b2 or c2.

**b2 never blocks the rest.** Only the final measurement waits for tasks 2.9 and 2.9b. No fitting candidate, a refusal,
a wrong checksum, no crate that builds statically, or a load that does not fit 2 CPUs, 2.25 GiB and the small volume:
the spike goes on with the other variants and `RESULT.md` reports b2 and c2 as *not measured*, with the reason; without
the delivery in M0 (above) as *not shippable*.

**Result** in `router/eval/RESULT.md`, written by `router-eval report`, per variant: correct-category share overall, per
category and language; quality lost; difference to keywords with its interval; p50, p95, maximum for 2 KiB and 16 KiB
inputs; peak memory; file size on disk; build time and peak build memory; the commit it was measured at. That commit
holds all measured variants, stays reachable through the M0 pull request, and has the command that repeats the run. The
variants that lose are deleted afterwards; the report and all prompt files stay.

**Decision rule**, on the final test part (D18), in this order:

1. *Floor.* A variant may ship only with 80 % correct overall and 65 % in every category and in every language (owner
   decision O6). For keywords this is the only condition; a missed latency or memory gate goes to the owner by D8.
2. *Gain.* A variant with a local model may ship only when it also has at least 5 percentage points more correct
   categories than keywords, the 95 % interval of that difference lies above 0, no language is more than 2 points
   worse, mean quality lost is not higher, and it meets the M0 gates of D8, D13's licences and the file rules above; b2
   and c2 also need the delivery in M0 (above).
3. *Winner.* Of the local variants that may ship, the one with the highest share. All within 1 percentage point of it
   count as equal; then the first of b1, c1, b2, c2 wins (no outside file before an outside file, one classifier before
   two). If no local variant may ship, keywords win if they may.
4. *Stop.* **No variant may ship, for whatever reason** → M0 stops before M1 and asks the owner with the table. This
   covers the case that a local variant reaches the floor but misses step 2 while keywords miss the floor.

The test of the rule (task 2.5a) has at least these rows; "floor" means overall and every slice:

| Keywords | Local variants | Result |
| --- | --- | --- |
| 84 %, floor met | b1 86 % | keywords |
| 84 %, floor met | b1 90 %, all of step 2 met | b1 |
| 79 %, every slice above 65 % | b1 82 %, every slice above 65 %, gain 3 points | stop and ask |
| 79 %, every slice above 65 % | b1 85 %, all of step 2 met | b1 |
| 85 %, one slice 60 % | b1 79 % | stop and ask |
| 84 %, floor met | b2 93 %, all of step 2 met except the delivery in M0; b1 90 %, all met | b1 |
| 79 %, every slice above 65 % | b2 93 %, all of step 2 met except the delivery in M0; no other | stop and ask |
| 84 %, floor met | b2 93 %, all of step 2 met: valid pin, local files match it, no CI fetch yet | b2 |
| 84 %, floor met | b2 and c2 not measured; b1 and c1 miss the gain | keywords |

Choices of tasks 2.5a and 2.5b for cases the text above leaves open, in `router/eval/src/rule.rs`,
`router/eval/src/measure.rs` and their tests:

- Counts are compared, never rounded shares; every threshold counts as met when reached exactly. The interval lies above
  0 only when its lower end does. The latency gate is strict (`p95 <` limit) and holds for both input sizes.
- A gate without a value is not met; so is a floor slice without a prompt.
- A local variant is compared with keywords only over the same number of prompts per language and overall.
- The difference and its interval come from the paired outcomes only. They count when their number of prompts and
  their difference are those of the two shares; otherwise gain and interval are not met and neither is shown.
- "The one with the highest share" is the best of the local variants that may ship.
- A request without a safe default has no answer: its value is 0, so the whole reference is lost.
- "Classify and rank" in D8 means category detection and `decide` over all 20 candidates, which the router runs for each
  request; the full `rank` serves only a preview.
- A build counts as release when it has no debug assertions.

Keywords and their tables always stay in the router, also when b1 or b2 wins alone: D5 needs them when the model cannot
start and for `ROUTER_CLASSIFIER=keywords`.

The sandbox measures `linux/amd64` on 2 CPUs; arm64 numbers come from CI (Handoff). Shared hardware: a failed latency
run is repeated once before it counts.

### D18 Evaluation sets (decided)

Three parts, each `{"id":"de-coding-01","lang":"de","category":"coding","text":"…"}` per line, in
`router/testdata/eval/`:

| File | Part | Size | Used for |
| --- | --- | --- | --- |
| `train.jsonl` | training | free | training b1 and the layer of b2 |
| `tune.jsonl` | tuning | 160: 10 per label and language | changing keywords, settings and thresholds, as often as needed |
| `prompts.jsonl` | final test | 320: 20 per label and language | one measurement of all variants, at the end of M0 |

- Labels are the 7 categories and `general`. Texts are short (≤ 600 characters), at least a quarter of the tuning and
  test prompts without any keyword of D5, at least 16 in the test with terms of a second category. All are synthetic and
  written for this purpose; **never** a real user prompt, no names of persons, companies or hosts.
- The three files are written by different tasks; a test fails on an equal normalised text in two of them.
- **Frozen.** The test part is committed before keywords or models are tuned. `router-eval` reads it only with
  `--final`; the report then holds its SHA-256, and a later change of a prompt or label makes the result invalid. After
  M0 the same call is only a regression check of the shipped variant.
- **Fixed before the final run.** One commit fixes keywords, weights, settings and thresholds of all variants, the
  fixture `models.json` and the decision rule; `RESULT.md` names it, and `--final` runs on it. Afterwards nothing is
  tuned on the same test part. Repeating the run without a change is allowed (D17, latency); a new round of tuning
  needs a freshly written test part.
- `models.json`: a synthetic snapshot of 6 models with different scores, margins and latencies per category, one of them
  without results, and no own category.
- **Paired comparison.** All variants answer the same prompts. The difference to keywords is reported with a 95 %
  interval from 10000 paired bootstrap samples with a fixed seed. A gain of 5 points on 320 prompts can still be chance;
  the interval shows it.
- **Quality lost** per prompt, for its true category `c`, by two functions with the evidence of D6 at the fixed test
  time (same age factor, more than half of the active categories for level 1, all active ones as its divisor):
  - `value(m, c)` = `B` of D6 for model `m`: level 2, else level 1, else 0;
  - `reference(c)` = the highest `value(m, c)` among the allowed models of the highest level present;
  - `lost = max(0, reference(c) − value(chosen, c))`, reported as mean and p95. `general` has only level 1.

  Any choice counts this way, a default answer and a win by speed too, even when D6 calls the two equal. When no allowed
  model has level 1 or 2, the prompt is left out and counted in its own column. Two cases for `coding`, seven active
  categories: `m-a` has only four others at 0.90, so 3.6 / 7 = 0.514286, `m-b` has `coding` 0.80. Choosing `m-a` loses
  0.285714, choosing `m-b` loses 0.

Quality lost is summed from the unrounded values of `core`; only a display rounds. The mean of a variant is "not
higher" when the mean of the variant minus the mean of keywords is at most 1e-12: without this allowance two variants
with equal losses on different prompts could differ by the error of floating-point addition alone. When every prompt is left out, mean and
p95 are *not measured*.

The ends of the interval are taken by nearest rank, without interpolation: the 250th and the 9750th of the 10000 sorted
sample differences. The generator is SplitMix64 with seed `0x0D18`, written in `router/eval`. The fixed test time is
`2026-12-15T00:00:00Z`; p95 of the quality lost is taken by nearest rank too. A report on the tuning part does not
replace a final report, and a later `--final` fails when `prompts.jsonl` no longer has the recorded SHA-256.

### D19 Build, checks, image, release (decided; the separate image is owner decision O5)

- Every cargo command that resolves dependencies (`build`, `test`, `clippy`, `metadata`, `tree`, `run`, `install`) uses
  `--locked`; `cargo fmt` does not know it, and only the first creation or a named update of `Cargo.lock` goes without.
  No git, path-outside or registry other than crates.io. Cargo needs exactly `index.crates.io` and `static.crates.io`.
- `scripts/router-check.sh` (DF may edit it): `cargo fmt --check`, `cargo clippy --locked --all-targets -- -D warnings`,
  `cargo test --locked`, `cargo build --locked --release`, a check that `Cargo.lock` is unchanged, that no dependency
  has another source and that every licence expression of `cargo metadata` is satisfied by the list of D13; prints `ok`
  or `FAIL` per step. `--eval` adds the M0 gates of D8, `--http` (from M1) its HTTP gates, `--ci` everything that exists
  at that commit, so the workflow calls one command from the start. `--fetch-model` and `--without-model`: D17.
- **Crate check before `main`.** Crates run code at build time, and the sandbox has no advisory data. So M0 is merged
  only after the owner has run `cargo deny --manifest-path router/Cargo.toml check` on the M0 head with `ok` (H2a), and
  again when a `Cargo.toml`, `Cargo.lock` or `deny.toml` changed after that. From M1 on CI runs it on every pull
  request.
- `panic = "unwind"` in every profile, `dist` included, because D8 catches panics; CI runs the panic test with `dist`.
- **Sandbox fit** (2 CPUs, 2.25 GiB, no swap, small volume, `linux/amd64`): two build jobs, `debug = 0` for dev and test
  profiles, thin or no link-time optimisation in the default release profile, `cargo clean` at the end of a run. Peak
  memory and target size are measured in task 2.1. The profile `dist` with full link-time optimisation is built in CI.
- **CI must do** (owner-merged workflow part, H2b): `scripts/router-check.sh --ci`, `cargo deny`, static builds for
  `x86_64-unknown-linux-musl` and `aarch64-unknown-linux-musl` with one pinned toolchain of the version in
  `rust-version`, a start of both binaries, arm64 latency; later fuzzing and the image with a start on its distroless
  base. Until these are green no text says that arm64 or the image works.
- **Fuzzing.** Stable and in the sandbox: property tests of the request parser and the snapshot loader (random bytes,
  mutated fixtures, 100000 cases, never a panic, always one of the specified outcomes). Coverage-guided: two
  `cargo fuzz` targets in `router/fuzz`, which need nightly, so only CI runs them (5 minutes per target weekly and on
  changes of `router/`). Seeds and fixtures come only from `router/testdata`; recorded traffic is never one.
- **Image** `ghcr.io/izzetee/pipimink-router`, `linux/amd64` and `linux/arm64`, cross-compiled static binary without
  emulation on a distroless static non-root base pinned `tag@digest`, no shell, read-only root file system, one volume
  for the snapshot. Published by the same `v*.*.*` tag with SBOM, provenance and keyless cosign signature like the
  present image. If b2 or c2 ships, the image also holds the model's files with its `LICENSE` and `NOTICE` (D17). A
  static Rust binary carries no crate list by itself, so the list is embedded at build time (for example with `cargo
  auditable`, to verify) or the build stage is part of the SBOM; check: the SBOM names `serde`. `router/Cargo.toml` and
  the tag carry the same version (`release-2-0`). The Go image does not change.

### D20 Proxy mode (decided here in principle, built in `routing-profiles`; owner decision O3)

This change does not touch the proxy endpoints: without a router they keep the present LLM selector, so an upgraded old
instance behaves as before. `routing-profiles` M3 lets them ask **the same router** when `ROUTER_URL` is set and a
profile applies: Management calls `POST /v1/route` with `ROUTER_SYNC_TOKEN`. No second scorer in Go. If the router does
not answer, the proxy uses the profile's `default_model` when it is available, else it answers an error; never a model
outside the profile.

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `router/core/tests/classify.rs` | D5 table, own categories, folding, 16 KiB cut on a UTF-8 boundary, category names equal the contract file |
| `router/core/tests/score.rs` | D6 table, all chains, `decided`, reason format, 500 random snapshots: winner is a candidate, is never level 0, never a lower level than another candidate, never more than 0.10 below the best, never clearly worse than a model left after speed |
| `router/core/tests/request.rs` | content parts, malformed bodies, repeated fields, depth, property test |
| `router/core/tests/snapshot.rs` | contract file loads, invalid table, schema rule, unknown field, property test |
| `router/eval/tests/report.rs` | shares, interval, quality lost with both cases of D18 and never below 0, decision table of D17, frozen test part, `FAIL` without the chosen model |
| `router/core/tests/evalset.rs` | counts per label and language, lengths, no equal text in two of the three files |
| `router/service/tests/auth.rs` | token matrix, previous token, empty bearer, check before body, other paths and methods, operations listener |
| `router/service/tests/limits.rs` | stalled header, idle and 257th connection, permits with a blocked classifier, rejection log rate |
| `router/service/tests/route.rs` | contract request, response shape, unknown client, no snapshot, 413, 408, busy, budget, panic, no safe default, no evidence |
| `router/service/tests/offline.rs` | no outgoing connection during decisions with Management stopped |
| `router/service/tests/snapshot_sync.rs` | change within 15 s, 304, `ETag` not matching, 401, invalid, wrong schema, redirect, oversized, proxy variable ignored |
| `router/service/tests/snapshot_file.rs` | start without Management, modes, each ignore cause, tampering, rotation, unwritable directory, maximum age, only valid answers confirm |
| `router/service/tests/records.rs` | batch file, batch size, retry, full queue, heartbeat without a snapshot, shutdown |
| `router/service/tests/privacy.rs`, `metrics.rs`, `config.rs` | marker, metric names and values, start errors without the value |
| `router/service/tests/gateway_example.rs` | example YAML against request fields, model names against `router-profiles.example.json`, `SETUP.md` holds it verbatim |
| `internal/config/router_profiles_test.go`, `router_config_test.go` | profiles file table, sync token rules, reserved names |
| `internal/routersync/snapshot_test.go`, `decisions_test.go` | byte-equal contract file, deterministic bytes, allowlist of fields, 10000 tags, wrong score, own category, 16 MiB; record and envelope checks |
| `internal/database/router_evidence_live_test.go` | evidence of `benchmark-v2` reaches the document, old results do not (PostgreSQL) |
| `cmd/server/router_sync_test.go` | credential matrix, `ETag` and `304`, `503`, batch intake, heartbeat limits |
| `internal/database/analytics_live_test.go`, `migrate_sqlmock_test.go`, `migrate_live_test.go` | proxy-only aggregates, new fields, migration 3, repeated batch |

## Owner decisions (plan gate)

Answered by the owner on 2027-01-01. They record his answers, not an approval of this plan; the approval is his merge of
the planning pull request. The German text is in the artifact `decisions.md` of the planning task.

| Id | Question | Decision | Where |
| --- | --- | --- | --- |
| O1 | models without results | Measured models always come first: results for the category, then results in at least 4 of 7 categories, then the rest. No allowed model measured → the profile's default model. Results older than 180 days count with factor 0.9. | D6 |
| O2 | maximum snapshot age | 72 hours. He was told that until then a client can still get a model withdrawn from it, that the gateway does not prevent this, and that the file later holds user names, often email addresses. | D3, D14 |
| O3 | proxy mode | It asks the same router when router and profiles are configured, else the LLM selection as today. | D20; `routing-profiles` D10, task 7.2 |
| O4 | ready-made model | It is measured in M0 with keywords, the self-trained model and the combinations. The plan had recommended to measure it only after a miss. On 2027-01-02, after the approval: no model host in the sandbox, files by the pinned image and the project's registry, fetch proven by the first CI run before M1, input cut to 128 tokens. | D5, D17, tasks 2.8 to 2.11, H2b, H3, H5 |
| O5 | delivery | An own image `pipimink-router`. | D19 |
| O6 | bar for a local model | At least 5 percentage points more correct categories than keywords only. The floor (80 % overall, 65 % per category and language) applies on its own; if no variant reaches it, the spike stops and asks him. | D17 |
| O7 | weights of a profile | One quality weight per profile; benchmarks to tags stay 2:1 (this ratio is replaced by B2 of `benchmark-v2`). | D6; `routing-profiles` D3 |
| O8 | unlisted client | Without a default profile it is always refused, whatever it requests. This applies to gateway clients only: in mode `proxy` the profile named by the request applies, also without a default profile (confirmed by the owner on 2027-01-01). | D4; `routing-profiles` D6, D7a |

**Changed later by `benchmark-v2`** (its table "Owner decisions" holds the owner's answers B1 to B6): O7's ratio of
benchmarks to tags (B2: tags only break ties), the meaning of "equal" (B4) and own categories in the router (B3). O1
stays; "4 of 7" reads "more than half of the active categories".

Decided without a question (reversible): fetch instead of push and its 5 seconds, HMAC on the file, queue sizes, two
listeners, two tokens, 180 days and factor 0.9, two results as minimum, workspace paths, crates, milestones.

## Conflicts with neighbouring changes

- `gateway-catalog`, `routing-profiles`, `console-2`, `release-2-0`: their Go routing assumptions are changed in the
  same pull request as this plan. Migration numbers are 3, 4 and 5, because `benchmark-v2` M1
  merges first with 2.
- `benchmark-v2` supplies the evidence; M2 here waits for its M3. `gateway-auto-routing` exports the same evidence.
- `user-token-expiry` also edits `internal/config/config.go` (one place); it is merged first.

## Risks / Trade-offs

- [A second service to run] → optional; without it nothing changes; one static binary, one volume, no database.
- [Nothing is benchmarked on a fresh install, so every answer is the default model] → deliberate (O1); the metric
  `no_evidence` and SETUP say what to do.
- [A weak but measured model beats an unmeasured strong one] → deliberate: the profile names only models the operator
  allows; the cure is a benchmark run.
- [Judges differ between runs] → `benchmark-v2` D5 and D8: one yardstick per category, severity of each judge allowed for.
- [Evaluation prompts are synthetic and few] → a 5 point gain on 320 prompts can be chance, so the paired interval must
  lie above 0 as well; no real prompts.
- [No candidate for b2 meets the rules] → the spike goes on without it and says so (D17).
- [b2 or c2 wins, but CI or a later run cannot get its files] → the files are pinned, a check without them fails or says
  that it does not count, and if the first CI fetch fails for good the rule is applied again before M1 (D17).
- [A switched-off default model ends the default answers of its profile] → deliberate (D8): an error instead of a model
  nobody may use; the log warns when the snapshot becomes active.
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
in-process log write, the cut of an over-long requested name (now `400`, D4) and the `200` with an unavailable default
model (now `503`, D8). The owner answered O1 to O8; his merge of the planning pull request is the approval.

## Migration Plan

1. Deploy the new Management image: migration 3 runs at start (or `pipimink migrate` first when
   `DATABASE_MIGRATE_ON_START=false`). Without `ROUTER_SYNC_TOKEN` nothing else changes.
2. Benchmark the allowed models, write the profiles file, set `ROUTER_SYNC_TOKEN`, restart Management.
3. Start the router, wait for `/readyz`, then add the virtual model to the gateway.

Rollback: remove the virtual model or stop the router (the gateway serves its fallback); previous Management image: the
new columns stay and are ignored.

## PR text

The text of the planning pull request is kept in the pull request itself. Each build milestone states: database schema
(M3: migration 3; else none), HTTP API (M2, M3: two `/router/` paths; M3: fields of the decision list), environment
variable names (D3), `providers.json` fields (none), Docker image (M4: new router image; Go image unchanged).
