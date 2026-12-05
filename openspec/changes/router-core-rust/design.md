# Design: router-core-rust (plan only)

## Context

See proposal.md. Today `cmd/server` depends on `LLMInterface` (7 methods) for every LLM interaction and on
`DatabaseInterface` for all persistence. `internal/llm` holds the client and provider map (`client.go`), routing
(`model_selection.go`: builds the meta-model prompt from enabled models' tags, benchmark scores as a secondary signal and
latency, parses the JSON decision), the LRU+TTL cache (`decision_cache.go`, key = hash of normalised prompt plus the
enabled-model snapshot), tagging (`model_tags.go`), chat dispatch (`chat.go`, `responses.go`, Anthropic), compatibility
rewrites, MLX detection and a rate limiter. `internal/benchmark/scorer.go` is a concrete `Scorer` (LLM judge for three
provider formats, score in [0, 1]); `runner.go` takes a `ChatFunc`. Domain types live in `internal/models`
(`ModelInfo`, `RoutingResult`). Results go to `routing_decisions`, tags to `models`, scores to `benchmark_results`.

## Goals / Non-Goals

**Goals:** a seam that lets two cores coexist; proof of equal behaviour before any user sees the new core; an
architecture choice made on measured criteria; instant rollback.

**Non-Goals:** choosing the architecture in this document; new routing logic; Rust access to the database.

## Decisions

- **D1 Seam = `LLMInterface` plus a judge interface** (decided). M0 introduces `benchmark.Judge` (the `Score` method of
  today's `Scorer`) so the judge can move too, and removes the one concrete-type assertion on the seam:
  `logMLXStatus` in `cmd/server/server.go` calls `s.llmClient.(*llm.Client).IsLocalServerUsingMLX()`, which panics with
  any other implementation once a local provider is configured; it calls the interface method instead (R7). A Go adapter implements both interfaces on top of the chosen transport.
  Prompts (tagging system prompts) and provider configuration flow from Go into the core through
  `UpdateTaggingPrompts` and `SetProviders`, so the core holds no own configuration source.
- **D2 Go stays the only database writer** (decided). The core is stateless apart from its in-memory cache; Go stores
  tags, routing decisions and benchmark results in the same tables as today. This keeps schema, analytics and rollback
  unchanged.
- **D3 Architecture open, decided at M1** (owner decision then, not now). Options and what is known before the spike:

  | Criterion | Separate service (gRPC or HTTP/JSON) | Library via cgo/FFI | WASM in a pure-Go runtime |
  | --- | --- | --- | --- |
  | Added latency per routed request (LLM calls take seconds) | about 1 ms on localhost or in-pod, measured in M1 | microseconds | microseconds to ms for (de)serialisation |
  | Operations cost | second process and image, health, version skew between Go and Rust | one binary; `CGO_ENABLED=1`, libc in the image | one binary, pure Go build |
  | Multi-arch (amd64, arm64) | separate Rust image, cross-compile with standard targets | C toolchain per target for cgo, hardest | one `.wasm` artifact for both |
  | Network to providers | native async HTTP in Rust | native in Rust | needs host functions (WASI sockets immature): adapters would stay in Go |
  | Failure isolation | crash isolated, Go falls back | a panic or memory fault kills the Go process | sandboxed, traps are recoverable |
  | Testability | contract tests over the wire, fixtures reusable | in-process tests, FFI glue untested by Rust alone | in-process, deterministic |
  | Secrets | provider keys must reach a second process (env or Secret) | in-process | in-process, passed per call |
  | Trust boundary (D7) | needs a private channel, per-call authentication and key propagation | none beyond the process | none beyond the process |

  Working hypothesis for the spike: a separate service fits all criteria except operations cost and the trust
  boundary work; WASM fits everything except the provider adapters. The M1 decision record scores the three with
  measurements and names the owner's choice.
- **D4 Golden tests** (decided). Fixtures are synthetic: a fixed set of prompts and model snapshots, with meta-model
  and provider HTTP exchanges recorded from `httptest` stubs only; nothing is recorded from a real provider, because a
  real exchange carries headers and identifiers (organisation, project, account, request ids) that must not reach a
  public repository (S3). The recorder keeps an allowlist of headers (`Content-Type`) and drops every other header,
  including `Authorization`. Each fixture holds input, the normalised outbound request, the raw response and the
  expected `RoutingResult`. Go must pass them before Rust starts (M0), so the Go behaviour is the reference. A commit
  that adds or changes fixtures passes `gitleaks`, the secret grep and the public text check of `AGENTS.md` with count
  `0`. Real user prompts are never recorded.
- **D5 Shadow modes** (decided). Deterministic shadow: the secondary builds the request for the same input and parses the
  primary's raw meta-model response; compare request, decision and cache key; no extra LLM call. Live shadow (sampled):
  the secondary makes its own meta-model call for a configurable fraction of requests; compare the selected model.
  Metrics: `pipimink_router_shadow_total{result="match|mismatch|error|timeout"}`. Logs carry a prompt fingerprint
  only: HMAC-SHA256 with a random key generated at process start and never persisted or logged, so a short prompt
  cannot be confirmed by hashing guesses (S13); fingerprints correlate within one process lifetime, which is all
  shadow analysis needs.
- **D6 Rollout stages and gates** (decided): `go` → deterministic `shadow` (gate: at least 99.5 % match over 7 days and
  1,000 decisions) → live sampled shadow (gate: model agreement within the Go core's own run-to-run variance) → `rust`
  with Go fallback (gate: fallback rate below 0.1 % for 7 days) → `rust` only. Each gate is the owner's decision with the
  metrics attached. Rollback at any stage: set `go` and restart.

- **D7 Trust boundary of the core** (decided; an M1 criterion for every option, binding for a separate service; S2).
  Go stays the only place that authenticates callers and authorises requests; the core has no user-facing endpoint and
  cannot widen access. A separate core listens only on a Unix domain socket (preferred) or loopback, never on a
  routable address, and authenticates every call from Go with a per-start shared secret (or mTLS) handed over at
  start-up outside the command line. Provider keys reach the core through the seam (`SetProviders` gains a key channel
  that is not the JSON-serialised `ProviderConfig`, whose `APIKey` is `json:"-"`), are re-sent when the API key vault
  changes a key at run time (today `os.Setenv` in `cmd/server/apikeys_handlers.go`, which a second process would never
  see), and never appear in the core's logs, error texts or metrics.
- **D8 Go re-validates decisions** (decided; S13). Whatever core decides, the Go adapter checks that the selected model
  is in the enabled snapshot it sent, exactly as `internal/llm/model_selection.go` does today, and on a mismatch uses
  the same fallback model as today's Go core and counts the event. A core bug can then never route to a disabled or
  unknown model.

## Risks / Trade-offs

- [LLM non-determinism hides real differences] → deterministic shadow compares everything except the LLM's choice;
  live shadow compares against Go's own variance, not against zero.
- [Two cores drift while both exist] → golden fixtures run in CI for both; a change to routing behaviour updates the
  fixtures and both cores in the same PR.
- [Prompt data leaks into fixtures or logs] → synthetic prompts and `httptest`-only exchanges, header allowlist,
  HMAC fingerprints in logs, public text and secret checks.
- [A separate core becomes an open relay for provider keys] → D7: private socket, per-call authentication, no
  user-facing endpoint.
- [The project stalls halfway] → every milestone leaves the service working with the Go core as default.
- [Operational cost of a second service] → part of the M1 score; a small single-node installation is weighed.

## Migration Plan

Milestones M0 to M8 (tasks.md), each its own OpenSpec change and PR. The Go core is removed only in a final change after
the `rust`-only stage has run for an agreed period.

## PR text

Title: `docs(openspec): plan router-core-rust (plan only)`

Body:

```markdown
## Description

Plan-only OpenSpec change `router-core-rust`: seam (LLMInterface plus a judge interface), open architecture with
decision criteria (separate service, cgo/FFI library, WASM), golden tests, deterministic and live shadow modes, staged
rollout and rollback. No code; each milestone becomes its own change.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

openspec validate router-core-rust --strict; markdownlint.
```

## Review round 1

| Finding | Resolution |
| --- | --- |
| R4 rollout operations as checkboxes | fixed: M7 checkbox covers the repository work only; running stages and gates moved to Handoff |
| R7 `*llm.Client` assertion in `logMLXStatus` | fixed: D1, task 1.1, scenario "Alternative adapter at start" |
| S2 no trust boundary for a separate core | fixed: D7, D3 table row, requirement "Core trust boundary", task 2.1 |
| S3 fixtures recorded from real providers | fixed: `httptest` only, header allowlist, fixture checks (D4, task 1.2) |
| S13 no re-validation; unsalted prompt hash | fixed: D8, D5 (HMAC), requirement "Decisions re-validated by Go", shadow scenario |
| S17 private-setup wording | fixed: generic wording in Risks and Handoff |
