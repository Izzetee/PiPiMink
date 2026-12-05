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
  today's `Scorer`) so the judge can move too. A Go adapter implements both interfaces on top of the chosen transport.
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

  Working hypothesis for the spike: a separate service fits all criteria except operations cost; WASM fits everything
  except the provider adapters. The M1 decision record scores the three with measurements and names the owner's choice.
- **D4 Golden tests** (decided). Fixtures are synthetic: a fixed set of prompts and model snapshots, with meta-model
  and provider HTTP exchanges recorded from `httptest` stubs (and, for the initial set, once from real providers by the
  owner, with keys removed and responses reviewed before commit). Each fixture holds input, the normalised outbound
  request, the raw response and the expected `RoutingResult`. Go must pass them before Rust starts (M0), so the Go
  behaviour is the reference. Real user prompts are never recorded.
- **D5 Shadow modes** (decided). Deterministic shadow: the secondary builds the request for the same input and parses the
  primary's raw meta-model response; compare request, decision and cache key; no extra LLM call. Live shadow (sampled):
  the secondary makes its own meta-model call for a configurable fraction of requests; compare the selected model.
  Metrics: `pipimink_router_shadow_total{result="match|mismatch|error|timeout"}`; logs carry a prompt hash only.
- **D6 Rollout stages and gates** (decided): `go` → deterministic `shadow` (gate: at least 99.5 % match over 7 days and
  1,000 decisions) → live sampled shadow (gate: model agreement within the Go core's own run-to-run variance) → `rust`
  with Go fallback (gate: fallback rate below 0.1 % for 7 days) → `rust` only. Each gate is the owner's decision with the
  metrics attached. Rollback at any stage: set `go` and restart.

## Risks / Trade-offs

- [LLM non-determinism hides real differences] → deterministic shadow compares everything except the LLM's choice;
  live shadow compares against Go's own variance, not against zero.
- [Two cores drift while both exist] → golden fixtures run in CI for both; a change to routing behaviour updates the
  fixtures and both cores in the same PR.
- [Prompt data leaks into fixtures or logs] → synthetic prompts only, hash-only logging, public text and secret checks.
- [The project stalls halfway] → every milestone leaves the service working with the Go core as default.
- [Operational cost of a second service] → part of the M1 score; the homelab-style single-node case is weighed.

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
