# Tasks: router-core-rust (milestones)

Each milestone is planned as its own OpenSpec change before work starts; the checkbox closes when that change is merged
and its check holds.

## 1. M0 Seam and reference (Go only)

- [ ] 1.1 Introduce `benchmark.Judge` and use it in the suite; replace the `*llm.Client` assertion in `logMLXStatus` with
  the `LLMInterface` method (D1); check: `go test -short ./...` passes, `internal/benchmark` gains runner and scorer
  tests (today only `strictness_test.go`), the "Alternative adapter at start" scenario passes, and
  `grep -rc '\.(\*llm\.Client)' --include='*.go' cmd | awk -F: '{s+=$2} END {print s+0}'` prints `0`
- [ ] 1.2 Golden fixture set (synthetic prompts, snapshots, exchanges recorded from `httptest` stubs with the header
  allowlist of D4) and a Go test runner over it; check: the "Golden exchange" scenario passes for the Go core in CI,
  and on the fixture commit `gitleaks`, the secret grep and the public text check print `0`
- [ ] 1.3 Go re-validation of decisions and HMAC prompt fingerprints in the adapter path (D5, D8); check: the
  "Decision outside the snapshot" scenario passes for the Go core with a stub core

## 2. M1 Architecture spike and decision

- [ ] 2.1 Spike the three options of design D3 on the decision-cache key and the selection request builder; check: a
  measurement table (latency, image size, build time for amd64 and arm64, crash behaviour) and the trust-boundary
  design of D7 for each option in the M1 change's design
- [ ] 2.2 Decision record with the owner's choice; check: the owner's answer recorded at that change's plan gate

## 3. M2 Rust skeleton and CI

- [ ] 3.1 Rust workspace, toolchain pin, lint and test jobs, multi-arch build; check: `ci-ok` green with the new jobs

## 4. M3 Selection and cache parity

- [ ] 4.1 Rust selection request builder, decision parser and cache; check: golden fixtures pass for both cores and the
  "Snapshot change" scenario passes

## 5. M4 Provider adapter parity

- [ ] 5.1 OpenAI-compatible, Responses API and Anthropic adapters, compatibility rewrites, rate limiter, MLX detection;
  check: adapter fixtures pass for both cores

## 6. M5 Tagging and judge parity

- [ ] 6.1 Tagging and benchmark judge in Rust; check: fixture-based tagging and judge tests pass for both cores (scores
  equal within 0.01 on replayed judge responses)

## 7. M6 Shadow mode

- [ ] 7.1 Core selection setting, deterministic and sampled live shadow, metrics and fingerprint-only logs (design D5);
  check: the "Secondary disagrees" and "Secondary fails" scenarios pass in Go tests

## 8. M7 Staged rollout

- [ ] 8.1 Fallback path and the per-stage metrics the gates of design D6 need (shadow match rate, fallback rate),
  exposed on `/metrics`; check: the "Core unavailable" and "Roll back" scenarios pass in Go tests, and the metric names
  appear in `SETUP.md`

## 9. M8 Retire the Go core

- [ ] 9.1 Remove the Go routing core after the agreed `rust`-only period; check: its own change with a rollback plan
  (re-release of the last version with the Go core)

## Handoff

- Owner decides the architecture at M1 and each rollout gate in M7, with the metrics of task 8.1 attached.
- Running the rollout stages of design D6 (switching the core selection setting, observing the gates) happens in an
  operator's own environments, outside this repository; the team never deploys or switches a running instance.
