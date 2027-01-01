# Tasks: router-decision-api (plan only, re-planned for Rust)

Section 1 is this planning change. Sections 2 to 7 are the build tasks for the Dark Factory project (section "Dark
Factory execution"); they stay unticked here and are ticked by the build. Milestones: M0 section 2, M1 section 3, M2
sections 4 and 5, M3 section 6, M4 section 7; each is one PR on top of the previous one; section 8 runs for each. "Test
first" means the named test is written and seen failing before the code.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: each milestone M0 to M4 is one coordinator task and one pull request into `main`; the owner merges each. A
  numbered build task is one `implementer` iteration in one sandbox run (`base_task` = the coordinator task,
  `depends_on` the previous iteration with kind `done`), followed by a `reviewer` task; `security` runs once per
  milestone and for every iteration that touches authentication, tokens, the snapshot file, logging of request data,
  scripts or Dockerfiles.
- Order: M0 `depends_on` `user-token-expiry` (kind `done`); M1 to M4 each on the milestone before.
- Preconditions for M0: the owner has pinned the sandbox image with Rust and allowed `index.crates.io` and
  `static.crates.io` (Handoff H1). First command of M0: `cargo --version` prints `1.101.0` or the newer pin; otherwise
  stop and ask the owner.
- Preconditions for M1: M0 ended with a recorded classifier choice, and the owner's workflow part for Rust is merged
  (H2), so `ci-ok` covers the router.
- Sandbox: 2 CPUs, 2.25 GiB memory, `linux/amd64`, no Docker. Run `cargo clean --manifest-path router/Cargo.toml` at the
  end of a run. arm64, the image, fuzzing and advisories are checked by CI only.
- Final checks (section 8): `scripts/df-check.sh` (`--db` where a task names PostgreSQL), `scripts/router-check.sh` and
  `scripts/safety-check.sh --only text --text <PR text file>`; each reports `0 fail` or only `ok` lines. Completion per
  role as in the `AGENTS.md` section: a PR owner sets and checks the PR text and sees `ci-ok` green on the pushed head
  with `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main`; the coordinator repeats them on its
  own branch before it completes.

## 1. Plan (this change)

- [x] 1.1 First version (decision inside the Go service) with review round 1 and the owner's answers Q1 to Q6 (design
  "Approval"); check: `openspec validate router-decision-api --strict` passes
- [x] 1.2 Re-plan for Rust: proposal, design D1 to D20, specs, tasks, owner decisions O1 to O6; check: `openspec
  validate --all --strict` and markdownlint pass, `scripts/safety-check.sh --base origin/main` prints only `ok`

## 2. M0 Spike and go/no-go

- [ ] 2.1 Workspace `router/` with an empty `core` and a `service` that answers a fixed JSON, lints, nested
  `.gitignore`, committed `Cargo.lock`, and `scripts/router-check.sh` (D13, D19); record in `router/eval/RESULT.md`
  every dependency with version and licence, peak build memory and target size, and whether the chosen TLS crate needs a
  C compiler; check: `scripts/router-check.sh` prints no `FAIL`, and `cargo metadata --locked --format-version 1` lists
  only crates.io sources
- [ ] 2.2a German half of the evaluation set, 160 prompts (D18), and `router/core/tests/evalset.rs`; check: the test
  passes for the German counts
- [ ] 2.2b English half, 160 prompts, and the synthetic `models.json`; check: `evalset.rs` passes with 320 prompts
- [ ] 2.3 Test first: `router/core/tests/classify.rs` and the request-to-input part of `request.rs`, then the keyword
  classifier and the decision input (D4, D5); check: `cargo test --locked -p pipimink-router-core` passes
- [ ] 2.4 `router-eval accuracy`, `quality`, `latency`, `memory` and `report` (D17, D18); check: `router-eval report`
  writes the keyword row, and a unit test with 4 prompts yields the hand-computed shares and quality lost
- [ ] 2.5 `train.jsonl` (written by another task than 2.2), `router-eval train` and model b1 behind the `Classifier`
  trait; check: training twice gives byte-equal weights and the report has the rows (b1) and (c)
- [ ] 2.6 Only with the owner's answer B to O4, or when neither keywords nor b1 reach the bar and he then allows it:
  model b2 with host, file name, size, SHA-256 and licence recorded before use; check: the report has the row (b2) and
  the checksum test passes; otherwise the task is closed as not needed with the reason in `RESULT.md`
- [ ] 2.7 Go or no-go by the rule of D17: keep the chosen classifier, delete the code and files of the others; check:
  `RESULT.md` names the decision with its numbers, `scripts/router-check.sh --eval` passes, and the coordinator's
  summary carries the table for the owner

## 3. M1 Router service

- [ ] 3.1 Test first: `router/core/tests/snapshot.rs`, then snapshot types and validation (D14) and the hand-written
  contract file `router/testdata/contract/snapshot-v1.json`; check: the named tests pass
- [ ] 3.2 Test first: `router/core/tests/score.rs` (D6 table, properties), then candidates, evidence, score and reason;
  check: the named tests pass
- [ ] 3.3 Test first: the rest of `router/core/tests/request.rs` (malformed, limits, 100000 generated inputs), then the
  parser of D4; check: the named tests pass in under 60 seconds
- [ ] 3.4 Test first: `router/service/tests/config.rs` and `auth.rs`, then configuration, both listeners and the token
  check (D2, D3); check: the named tests pass
- [ ] 3.5 Test first: `router/service/tests/route.rs`, then the handler with profile resolution, budget and default
  answers (D4, D8); check: the named tests pass
- [ ] 3.6 Test first: `router/service/tests/metrics.rs` and the log and metric parts of `privacy.rs`, then metrics, log
  lines and the panic hook (D10, D11); check: the named tests pass
- [ ] 3.7 Latency and memory of the release build; check: `scripts/router-check.sh --eval` prints p50, p95, maximum and
  peak memory, and `RESULT.md` holds them with the CPU class; a missed target is reported to the owner
- [ ] 3.8 Fuzz targets `request` and `snapshot` in `router/fuzz` (built and run by CI only); check:
  `cargo metadata --locked` of the main workspace does not list them and the CI fuzz job of H2 is green

## 4. M2 Management side of the snapshot

- [ ] 4.1 Test first: `internal/config/router_profiles_test.go`, then `internal/config/router_profiles.go`,
  `config.ModelNamePattern` and `router-profiles.example.json` (D3); check: `go test -short ./internal/config/...`
  passes
- [ ] 4.2 Test first: `internal/config/router_config_test.go`, then the sync token fields, start rules and reserved
  names (D3); check: the named tests pass
- [ ] 4.3 Test first: `internal/database/router_evidence_live_test.go` and a `sqlmock` test, then the evidence query of
  D14; check: both pass under `scripts/df-check.sh --db`
- [ ] 4.4 Test first: `internal/routersync/snapshot_test.go`, then the builder; check: its output is byte-equal to
  `router/testdata/contract/snapshot-v1.json` and the Rust test of 3.1 still passes
- [ ] 4.5 Test first: `cmd/server/router_sync_test.go` (credentials, `ETag`, `304`, `503`), then the exact-path branch
  in `authMiddleware` and `GET /router/snapshot` (D14, D15) with Swagger; check: the named tests pass and `go test
  -short ./cmd/server/...` passes with no existing test file changed

## 5. M2 Router side of the snapshot

- [ ] 5.1 Test first: `router/service/tests/snapshot_sync.rs`, then the fetch loop with `ETag`, back-off and limits
  (D14); check: the named tests pass
- [ ] 5.2 Test first: `router/service/tests/offline.rs`; check: passes with the handler of 3.5
- [ ] 5.3 Test first: `router/service/tests/snapshot_file.rs` without the maximum age, then writing, HMAC and loading
  (D14); check: the named tests pass, including the file mode
- [ ] 5.4 Rotation of both tokens (D15); check: the previous-token scenarios of `auth.rs`, `snapshot_file.rs` and
  `cmd/server/router_sync_test.go` pass
- [ ] 5.5 Maximum age and `/readyz` with a test clock (D14); check: scenario "Too old" passes

## 6. M3 Decision records

- [ ] 6.1 Migration `00002_routing_decision_source.sql` (D9), `migrate_sqlmock_test.go` (latest version 2),
  `migrate_live_test.go`; check: scenario "Migration and list" passes under `scripts/df-check.sh --db`
- [ ] 6.2 Test first: `internal/database/analytics_live_test.go`, then row fields, insert with `ON CONFLICT DO NOTHING`,
  list queries and the proxy-only aggregates (D9); check: scenarios "Mixed rows" and "Repeated batch" pass under
  `scripts/df-check.sh --db`
- [ ] 6.3 Test first: `internal/routersync/decisions_test.go` and the intake part of `cmd/server/router_sync_test.go`,
  then `POST /router/decisions` and the heartbeat store (D16) with Swagger; check: the named tests pass and the intake
  accepts `router/testdata/contract/decisions-v1.json`
- [ ] 6.4 Test first: `router/service/tests/records.rs` and the record part of `privacy.rs`, then queue, sender,
  heartbeat and shutdown (D16); check: the named tests pass and the sent batch equals the contract file after fixed ids
  and times

## 7. M4 Image and docs

- [ ] 7.1 `router/Dockerfile` (D19, pinned bases) and `docker-compose.router.yml`; check: CI builds the image for both
  platforms and the container starts read-only as non-root (job of H2); in the sandbox only
  `cargo build --locked --profile dist` for `linux/amd64`, or its skip for memory is named in the PR text
- [ ] 7.2 `docs/examples/agentgateway-callout.yaml`, `SETUP.md` section, `.env.example`, `CHANGELOG.md` (D12), with the
  measured numbers of `RESULT.md`; then `router/service/tests/gateway_example.rs`; check: the named test and
  markdownlint pass

## 8. Final checks (each PR)

- [ ] 8.1 `scripts/df-check.sh` (with `--db` in M2 and M3) and `scripts/router-check.sh` (`--eval` in M0 and M1);
  `./scripts/generate-swagger.sh` leaves `docs/` unchanged; check: `0 fail` and no `FAIL`
- [ ] 8.2 Spec "Proxy mode unchanged": `git fetch origin main`, then `git diff --name-only --diff-filter=MD
  origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/'` prints nothing; check: empty output and
  `go test -short ./...` passes
- [ ] 8.3 `scripts/safety-check.sh --base origin/main` and `scripts/safety-check.sh --only text --text <PR text file>`;
  check: each prints only `ok` lines

## Handoff

Owner items that DF cannot push (guardrail or DF-protected paths) or cannot do:

- **H1 before M0**: publish and pin the sandbox image with the Rust toolchain of `df/sandbox/Dockerfile`; allow exactly
  `index.crates.io` and `static.crates.io` in the DF project and add both rows to the egress table of
  `docs/df/project.md` with the Rust commands of the check list.
- **H2 after M0, before M1**: `.github/workflows/ci.yml`: a job `Router` in `ci-ok` that runs
  `scripts/router-check.sh --eval`, builds `linux/arm64` natively or by cross-compilation, checks licences and
  advisories (`cargo deny` or equal), and from M4 builds and scans `router/Dockerfile`; a weekly fuzz job with a pinned
  nightly. Actions pinned to full SHAs, least permissions, no secret.
- **H3 before the release**: `.github/workflows/release.yml` builds, scans, pushes and signs `pipimink-router` for both
  platforms from the same tag as the present image; the new package is set to public once.
- **H4 after M0**: `scripts/df-check.sh` calls `scripts/router-check.sh` when `router/` exists; `renovate.json` covers
  Cargo and the router's base images; `docs/df/personas.md` names the Rust checks for `implementer` and `reviewer`.
- **H5 only with O4 answer B**: the file host and its download host for task 2.6, removed after it.
- **H6** `AGENTS.md`: "What NOT to assume" and "How routing works" say that model selection is done by an LLM (true only
  for proxy mode without a router); key files, API table, test commands. Joins the consolidated update of
  `release-2-0`.
- Owner, before the release: run the example against agentgateway v1.8.1 with both built images and confirm that
  `model: "auto"` is answered by the chosen model, the fallback answers with the router stopped and during a `503`,
  explicit names with `stripPrefix` work, and a missing `reasoning_effort` does not break the callout.
- Operators generate both tokens themselves and keep them in their own secret store.
- Release tag and release notes stay with the owner.
