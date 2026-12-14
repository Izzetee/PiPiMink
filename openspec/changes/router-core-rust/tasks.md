# Tasks: router-core-rust (milestones)

Each milestone is planned as its own OpenSpec change before work starts; the checkbox closes when that change is merged
and its check holds. The milestone changes follow the order below and are built in the Dark Factory (DF) project
(section "Dark Factory execution"). The benchmark runner and scorer tests are built by `gateway-auto-routing` M1; task
1.1 refers to them instead of repeating them.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: each milestone change (M0 to M8) has its own coordinator tasks and pull requests into `main`, as its own
  `tasks.md` states; the owner merges each. M0 is Go only and DF-ready. A numbered build task (a split task such as
  `2.1a` counts as its own task) is one `implementer` iteration (`base_task` = the coordinator task, `depends_on` the
  previous iteration with kind `done`), followed by a `reviewer` task; `security` runs once per milestone and for every
  iteration that touches authentication, tokens, logging of request data, configuration write-back, scripts or
  Dockerfiles; `a11y-reviewer` for every iteration that changes `web/console/src`.
- Preconditions: this change starts only after `release-2-0` M2 is merged (kind `done`), because P1 to P3 change
  `internal/llm` and `cmd/server`; task 1.1 also `depends_on` `gateway-auto-routing` M1 (kind `done`).
- Final checks (the final-checks task that every milestone change carries): `scripts/df-check.sh` (`scripts/df-check.sh
  --db` where a task names live database tests) and `scripts/safety-check.sh --only text --text <PR text file>` replace
  the by-hand list; each must report `0 fail` or only `ok` lines. Completion per role as in the `AGENTS.md` section: a
  PR owner reports `0 fail`, sets and checks the PR text and sees `ci-ok` green on the pushed head with
  `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main` (through the Git proxy); the
  coordinator repeats them on its own branch before it completes.
- Owner items: edits of guardrail paths (the Rust CI jobs in `.github/`, task 3.1b) and of DF-protected paths
  (`df/sandbox/` and `docs/df/`, task 2.0) cannot be pushed by DF; they are owner-merged parts and listed in the
  Handoff.

## 1. M0 Seam and reference (Go only)

- [ ] 1.1 Introduce `benchmark.Judge` and use it in the suite; replace the `*llm.Client` assertion in `logMLXStatus`
  with the `LLMInterface` method (D1); the runner and scorer tests of `internal/benchmark` come from
  `gateway-auto-routing` M1 (its task 1.1) and are not repeated here; check: `go test -short ./...` passes, the
  "Alternative adapter at start" scenario passes, and `grep -rc '\.(\*llm\.Client)' --include='*.go' cmd | awk -F:
  '{s+=$2} END {print s+0}'` prints `0`
- [ ] 1.2 Golden fixture set (synthetic prompts, snapshots, exchanges recorded from `httptest` stubs with the header
  allowlist of D4) and a Go test runner over it; check: the "Golden exchange" scenario passes for the Go core in CI, and
  on the fixture commit `gitleaks`, the secret grep and the public text check print `0`
- [ ] 1.3 Go re-validation of decisions and HMAC prompt fingerprints in the adapter path (D5, D8); check: the "Decision
  outside the snapshot" scenario passes for the Go core with a stub core

## 2. M1 Architecture spike and decision

- [ ] 2.0 First task of M1, before the spike: extend the sandbox image `ghcr.io/izzetee/pipimink-df-sandbox` with a
  pinned Rust toolchain and an extended version check, and add the Cargo hosts to the egress contract in
  `docs/df/project.md`: exactly the crates index host `index.crates.io` and the static download host `static.crates.io`
  (HTTPS only; no `crates.io` web host, no `github.com`, so a git dependency fails instead of opening another host), per
  the extension rule of `df-readiness` design D7 (`df/sandbox/` and `docs/df/` are DF-protected: the Pi team or the
  owner makes it in an owner-reviewed PR; the owner pins the new digest and adds the egress rules in the DF project
  before the DF tasks of M1 start); check: the `DF Sandbox Image` workflow of that PR builds and passes its smoke steps,
  `cargo --version` in the new image prints the pinned version, and the egress rules of the DF project list those two
  hosts and no other for Rust
- [ ] 2.1 Spike the three options of design D3 on the decision-cache key and the selection request builder; check: a
  measurement table (latency, image size, build time for amd64 and arm64, crash behaviour) and the trust-boundary design
  of D7 for each option in the M1 change's design; the sandbox is `linux/amd64`, so the arm64 numbers come from
  cross-compilation, not from a native run
- [ ] 2.2 Decision record with the owner's choice; check: the owner's answer recorded at that change's plan gate

## 3. M2 Rust skeleton and CI

- [ ] 3.1a Rust workspace and toolchain pin in the repository (DF part), with a committed `Cargo.lock`; crate build
  scripts run in the sandbox, so every cargo command uses `--locked` (the spike of 2.1 included) and no dependency comes
  from git or a path outside the repository; check: `cargo fmt --check`, `cargo clippy --locked -- -D warnings` and
  `cargo test --locked` pass in the sandbox image of task 2.0, `git ls-files Cargo.lock | wc -l` prints `1`, `cargo
  metadata --locked --format-version 1` succeeds, and `scripts/df-check.sh` reports `0 fail`
- [ ] 3.1b Lint and test jobs and the multi-arch build for the Rust workspace in `.github/` (owner-merged guardrail
  part: a PR of the owner, with actions pinned to full commit SHAs, least permissions per job and `--locked` on every
  cargo command, never pushed by DF); check: `ci-ok` green with the new jobs on the owner's PR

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

- Owner, when M1 starts: review and merge the sandbox image extension of task 2.0 (Rust toolchain, Cargo hosts in the
  egress contract) and pin the new digest in the DF project, with the two Cargo hosts `index.crates.io` and
  `static.crates.io` as the only Rust egress rules.
- Owner, in M2: the CI jobs of task 3.1b are his own guardrail PR (`.github/`); the Rust workspace of task 3.1a is built
  by DF.
- Owner decides the architecture at M1 and each rollout gate in M7, with the metrics of task 8.1 attached.
- Running the rollout stages of design D6 (switching the core selection setting, observing the gates) happens in an
  operator's own environments, outside this repository; the team never deploys or switches a running instance.
