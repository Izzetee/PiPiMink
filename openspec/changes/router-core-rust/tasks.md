# Tasks: router-core-rust (milestones)

Each milestone is planned as its own OpenSpec change before work starts; the checkbox closes when that change is merged
and its check holds.

## 1. M0 Seam and reference (Go only)

- [ ] 1.1 Introduce `benchmark.Judge` and use it in the suite; check: `go test -short ./...` passes and
  `internal/benchmark` gains runner and scorer tests (today only `strictness_test.go`)
- [ ] 1.2 Golden fixture set (synthetic prompts, snapshots, recorded exchanges) and a Go test runner over it; check: the
  "Golden exchange" scenario passes for the Go core in CI

## 2. M1 Architecture spike and decision

- [ ] 2.1 Spike the three options of design D3 on the decision-cache key and the selection request builder; check: a
  measurement table (latency, image size, build time for amd64 and arm64, crash behaviour) in the M1 change's design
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

- [ ] 7.1 Core selection setting, deterministic and sampled live shadow, metrics and hash-only logs (design D5); check:
  the "Secondary disagrees" and "Secondary fails" scenarios pass in Go tests

## 8. M7 Staged rollout

- [ ] 8.1 Run the stages and gates of design D6 with fallback; check: the "Core unavailable" and "Roll back" scenarios
  pass, and each gate's metrics are attached to the owner's decision

## 9. M8 Retire the Go core

- [ ] 9.1 Remove the Go routing core after the agreed `rust`-only period; check: its own change with a rollback plan
  (re-release of the last version with the Go core)

## Handoff

- Owner decides the architecture at M1 and each rollout gate in M7.
- Owner runs any deployment stage change in his own environments; this repository never deploys.
