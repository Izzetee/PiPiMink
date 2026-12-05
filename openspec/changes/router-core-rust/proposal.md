# Proposal: router-core-rust (plan only)

## Why

The router core (capability tagging, meta-model selection, the decision cache, the provider adapters and the benchmark
judge) is the part of PiPiMink that later work wants to reuse outside the Go service, run with strict resource limits and
evolve faster than the admin surface. A Rust core is the candidate. Moving it is large and risky, so this change only
fixes the seam, the parity proof, the rollout and the decision criteria; the architecture stays open until a spike
decides. Implementation is a later, separately planned autonomous build project with its own changes.

## What Changes

- **Boundary**: Rust takes over the operations behind `LLMInterface` in `cmd/server/interfaces.go` (`ChatWithModel`,
  `DecideModelBasedOnCapabilities`, `GetModelTags`, `GetModelsByProvider`, `IsLocalServerUsingMLX`,
  `UpdateTaggingPrompts`, `SetProviders`), the decision cache inside it, the Responses API and Anthropic adapters, the
  o-series compatibility rewrites, the rate limiter, and the benchmark judge (`internal/benchmark/scorer.go`, behind a
  new Go interface introduced in milestone M0). Go keeps the HTTP API and its compatibility layers, auth, the console,
  the database and all writes to it, analytics, benchmark orchestration and configuration.
- **Open architecture**, decided at milestone M1 by an owner decision record against fixed criteria (design.md): a
  separate Rust service (gRPC or HTTP), a Rust library linked through cgo/FFI, or a WASM module run by a pure-Go runtime.
- **Parity first**: golden tests on synthetic routing exchanges recorded from `httptest` stubs only; a deterministic
  shadow mode (the Rust core builds the meta-model request and parses the same response, no extra LLM call) and a
  sampled live shadow mode; the user always gets the primary core's answer during shadowing.
- **Trust boundary**: Go keeps all authentication and authorisation; whatever the architecture, the core exposes no
  endpoint beyond the local seam, authenticates every call from Go, never logs a key, and receives key rotations; Go
  re-validates every decision against the enabled models before it uses it.
- **M0 seam fix**: `cmd/server` stops asserting the concrete `*llm.Client` (today in `logMLXStatus`), so an alternative
  adapter behind `LLMInterface` cannot panic at start.
- **Rollout and rollback** by one setting with the stages `go` (default), `shadow`, `rust` with Go fallback, `rust`;
  rollback is switching back, because the database tables and API stay the same.

## Capabilities

### New Capabilities

- `routing-core`: the contract of the routing core (inputs, decision fields, failure behaviour) and how an alternative
  core is proven equal and switched on or off.

### Modified Capabilities

None.

## Impact

- This change: planning artifacts only, no code, nothing to merge beyond the plan.
- Later changes (per milestone): new Rust workspace (path decided at M1), new CI jobs (Rust toolchain, multi-arch
  builds), Go adapter behind `LLMInterface`, a benchmark judge interface, shadow metrics.
- Database schema: none planned (same tables; Go stays the only writer). HTTP API: none planned. Environment variable
  names: one core-selection setting and one shadow sample ratio (names fixed in M5's change). `providers.json` fields:
  none. Docker image: depends on M1 (a second image for a separate service, or a cgo/WASM build of the same image).

## Out of scope

- Choosing the architecture now; writing Rust code; any user-visible routing change (routing stays LLM-based over
  capability tags and optimises output quality).
- Moving the HTTP API, auth, console, database access or analytics out of Go.
- Recording real user prompts or real provider exchanges anywhere in the repository (fixtures are synthetic and come
  from `httptest` stubs).
