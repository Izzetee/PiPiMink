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
  dependencies, lockfiles or `router/deny.toml`, the fetched model file or its pin, scripts or Dockerfiles.
- Order: M0 `depends_on` `user-token-expiry` (kind `done`); M1 to M4 each on the milestone before; M2
  also on `benchmark-v2` M3, which supplies its evidence (M0 and M1 may run beside that change). Inside M0, 2.8 (the
  owner gate for the ready-made model) starts right after 2.1 as a task of its own, and only 2.9 waits for it; 2.2a to
  2.7 go on. 2.9 waits for 2.6, 2.7 and 2.8; 2.9b for 2.9; 2.10 for 2.7 and for the end of 2.9b.
- Preconditions for M0: the owner has pinned the sandbox image with Rust and allowed `index.crates.io` and
  `static.crates.io` (Handoff H1). First command of M0: `cargo --version` prints `1.101.0` or the newer pin; otherwise
  stop and ask the owner.
- Before the merge of M0: the owner's licence and advisory check on its head is `ok` (H2a), because crates run code at
  build time and CI does not check them yet.
- Preconditions for M1: M0 ended with a recorded classifier choice, and the owner's workflow part for Rust is merged
  (H2b), so `ci-ok` covers the router. If b2 or c2 was chosen, the CI log also shows that the job fetched its files
  and that they match the pin; if that fetch fails for good, the iteration of D17 that applies the rule again comes
  first, and M1 starts only when it names a winner; if none may ship, M1 stays closed and the owner is asked with the
  table (D17, step 4).
- Sandbox: 2 CPUs, 2.25 GiB memory, `linux/amd64`, no Docker. Run `cargo clean --manifest-path router/Cargo.toml` at the
  end of a run. arm64, the image, fuzzing and advisories are checked outside the sandbox only (H2a, H2b). A step of H2b
  that depends on a file is skipped until the file exists; the coordinator checks in the CI log that it ran in the
  milestone that adds the file.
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
- [x] 1.3 Plan review round 2 and the owner's answers O1 to O8 folded in (design "Owner decisions"); check: `openspec
  validate --all --strict` and markdownlint pass, `scripts/safety-check.sh --base origin/main` prints only `ok`
- [x] 1.4 Correction after the second review: every result of the M0 rule has an outcome, delivery of a ready-made model
  is shown before the decision, own benchmark categories do not stop updates; check: as 1.3

## 2. M0 Spike and go/no-go

- [x] 2.1 Workspace `router/` with an empty `core` and a `service` that answers a fixed JSON, lints, `panic = "unwind"`,
  nested `.gitignore`, committed `Cargo.lock`, `deny.toml` and `scripts/router-check.sh` (D13, D19); record in
  `router/eval/RESULT.md` every dependency with version and licence, separately and with a reason every crate with a
  build script, a procedural macro or `links`, peak build memory and target size, and whether the chosen TLS crate needs
  a C compiler; check: `scripts/router-check.sh` prints no `FAIL`, also the test of its licence step with a
  `GPL-3.0-only` crate fails as expected
- [x] 2.2a German half of the final test part, 160 prompts (D18), and `router/core/tests/evalset.rs`; check: the test
  passes for the German counts
- [x] 2.2b English half, 160 prompts, and the synthetic `models.json`; check: `evalset.rs` passes with 320 prompts
- [x] 2.2c `tune.jsonl`, 160 prompts, written without reading `prompts.jsonl`; check: `evalset.rs` passes with its
  counts and the overlap test
- [x] 2.3 Test first: `router/core/tests/classify.rs` and the request-to-input part of `request.rs`, then the keyword
  classifier and the decision input (D4, D5); check: `cargo test --locked -p pipimink-router-core` passes
- [x] 2.4a Test first: `router/core/tests/snapshot.rs`, then snapshot types and validation (D14) and the hand-written
  contract file `router/testdata/contract/snapshot-v1.json`; check: the named tests pass
- [x] 2.4b Test first: `router/core/tests/score.rs` (D6 table, all chains, properties), then candidates, evidence, rank
  and reason, and own categories before the classifier in `detect_category`
  (D5), the production scorer; check: the named tests pass
- [x] 2.5a Test first: `router/eval/tests/report.rs` (4 prompts with hand-computed shares and quality lost, the
  bootstrap interval of a fixed case, a negative quality difference counted as 0, both cases of D18, every row of the
  decision table of D17, among them keywords 79 % and b1 82 % with every slice above 65 % → stop and ask, and keywords
  84 % with the floor met and b2 93 % with all of step 2 met, a valid pin, matching local files and no CI fetch yet →
  b2, `--final` and the SHA-256), then `router-eval accuracy`, `quality` and `report` over `models.json`, in process
  (D17, D18); check: the named tests pass and the report on the tuning part has the keyword row
- [x] 2.5b `router-eval latency` and `memory`, in process (M0 rows of D8), called by `scripts/router-check.sh --eval`;
  check: it prints p50, p95, maximum and peak memory and no `FAIL` for keywords
- [x] 2.6 `train.jsonl`, written by another task than 2.2a to 2.2c and without reading their files; check: `evalset.rs`
  passes
- [ ] 2.7 `router-eval train` and model b1 behind the `Classifier` trait; settings chosen on the tuning part only;
  check: training twice gives byte-equal weights and the tuning report has the rows (a), (b1) and (c1)
- [x] 2.8 Owner gate for model b2 (D17, owner decision O4): a sheet with one or more candidates and the six facts for
  each, all marked unconfirmed, then `ask_question` in which the owner confirms or sends the facts, names another
  candidate or goes on without b2, and names the place of delivery (D17; proposed: the project's own container
  registry); nothing is downloaded; check: the owner's answer with the complete facts of one candidate and the place, or
  the reason for *not measured* or *not shippable*, is in `RESULT.md`
- [ ] 2.9 Only after approval in 2.8, and after 2.6 and 2.7: take the approved files from the folder of the sandbox image
  (D17), compare size and SHA-256 with the approved values before anything reads them, cut the model input to 128 tokens
  and decide which part of a long input is kept (D5), train its layer on `train.jsonl`, add it behind the trait; check:
  a test with one changed byte is refused before parsing, a test with a long system text shows the kept part, the tuning
  report has the rows (b2) and (c2), `git status` shows no model file; otherwise the task ends as *not measured* with
  the reason in `RESULT.md`
- [ ] 2.9b Delivery (D17): `router/model.json` and `scripts/router-check.sh --fetch-model <dir>`, test first against a
  local test server with synthetic files; check: the right file arrives; one changed byte, a wrong size and a wrong
  digest each end with `FAIL`; a redirect is followed without the token; no file is left after a failure; the files in
  the folder of the image match `router/model.json`; `--eval` without the files is `FAIL` and with `--without-model`
  prints `note: model not checked`. No real host is contacted; the real fetch is proven in CI (H2b)
- [ ] 2.10 First one commit that fixes keywords, weights, settings, fixture and rule (D18); then one final measurement
  of all available variants in one run (`router-eval report --final`; b2's files from the folder of the image,
  compared with the pin) and the decision by the rule of D17; check: `RESULT.md` has every row of D17, the decision
  and the fixing commit, which is the measured one, `git diff` from it to the head shows no change of what it fixed,
  the named command repeats the result, and the table is in the coordinator's summary; when no variant may ship,
  `ask_question` with the table and stop before M1
- [ ] 2.11 Keep the chosen classifier, and **always** the keyword code and its tables (D5: failed model start and
  `ROUTER_CLASSIFIER=keywords`), also when b1 or b2 won alone; delete code and weights of the other variants, keep all
  prompt files and the report; check: `scripts/router-check.sh --eval` passes with the chosen classifier in use (b2 or
  c2: with files that match the pin, in the sandbox from the folder of the image), the table test of D5 still passes,
  and for b1 or c1 a fresh training gives the committed weights

## 3. M1 Router service

- [ ] 3.1 Test first: the rest of `router/core/tests/request.rs` (malformed, limits, 100000 generated inputs), then the
  parser of D4; check: the named tests pass in under 60 seconds
- [ ] 3.2 Test first: `router/service/tests/config.rs` and `auth.rs`, then configuration, both listeners and the token
  check (D2, D3); check: the named tests pass
- [ ] 3.3 Test first: `router/service/tests/route.rs`, then the handler with profile resolution, budget, default answers
  and `no_safe_default` (D4, D8); check: the named tests pass
- [ ] 3.4 Test first: `router/service/tests/limits.rs`, then header, idle and connection limits, permits, byte budget
  and the rate of rejection lines (D2, D4, D8); check: the named tests pass
- [ ] 3.5 Test first: `router/service/tests/metrics.rs` and the log and metric parts of `privacy.rs`, then metrics, log
  lines and the panic hook (D10, D11); check: the named tests pass
- [ ] 3.6 Latency and memory over HTTP of the release build (M1 rows of D8); check: `scripts/router-check.sh --http`
  prints p50, p95, maximum, sample count and peak memory without a `FAIL`, and `RESULT.md` holds them with the CPU
  class; a missed target is reported to the owner
- [ ] 3.7 Fuzz targets `request` and `snapshot` in `router/fuzz`, seeds only from `router/testdata`; check: `cargo
  metadata --locked` of the main workspace does not list them, and the fuzz step of H2b ran and is green

## 4. M2 Management side of the snapshot

- [ ] 4.1 Test first: `internal/config/router_profiles_test.go`, then `internal/config/router_profiles.go`,
  `config.ModelNamePattern` and `router-profiles.example.json` (D3); check: `go test -short ./internal/config/...`
  passes
- [ ] 4.2 Test first: `internal/config/router_config_test.go`, then the sync token fields, start rules and reserved
  names (D3); check: the named tests pass
- [ ] 4.3 Test first: `internal/database/router_evidence_live_test.go` and a `sqlmock` test, then the
  evidence of D14 from `EvidenceForRouter()` of `benchmark-v2`; check: both pass under `scripts/df-check.sh --db`
- [ ] 4.4 Test first: `internal/routersync/snapshot_test.go` (bytes, field list, 10000 tags, wrong score, a result in
  category `my-own`, size), then the builder; check: its output is byte-equal to
  `router/testdata/contract/snapshot-v1.json`, the Rust test of 2.4a still passes, and the test prints the build time of
  a document just below 16 MiB for 6.5
- [ ] 4.5 Test first: `cmd/server/router_sync_test.go` (both credential scenarios of the snapshot, both chat settings,
  no token configured, `ETag`, `304`, `503`), then the exact-path branch in `authMiddleware` and `GET /router/snapshot`
  (D14, D15) with Swagger; check: the named tests pass and `go test -short ./cmd/server/...` passes with no existing
  test file changed

## 5. M2 Router side of the snapshot

- [ ] 5.1 Test first: `router/service/tests/snapshot_sync.rs`, then the fetch loop with `ETag`, back-off and limits
  (D14), including the rule which answers confirm; check: the named tests pass, among them scenario "Rejected answers do
  not confirm"
- [ ] 5.2 Test first: `router/service/tests/offline.rs`; check: passes with the handler of 3.3
- [ ] 5.3 Test first: `router/service/tests/snapshot_file.rs` without the maximum age, then writing, HMAC and loading
  (D14); check: the named tests pass, including the file mode
- [ ] 5.4 Rotation of both tokens (D15); check: the previous-token scenarios of `auth.rs`, `snapshot_file.rs` and
  `cmd/server/router_sync_test.go` pass
- [ ] 5.5 Maximum age, also of a file found at start, and `/readyz` with a test clock (D14); check: scenarios "Too old"
  and "Rejected answers do not confirm" pass, the latter with the file unchanged and no new confirmation time

## 6. M3 Decision records

- [ ] 6.1 Migration `00003_routing_decision_source.sql` (D9), `migrate_sqlmock_test.go` (latest version 3),
  `migrate_live_test.go`; check: scenario "Migration and list" passes under `scripts/df-check.sh --db`
- [ ] 6.2 Test first: `internal/database/analytics_live_test.go`, then row fields, insert with `ON CONFLICT DO NOTHING`,
  list queries and the proxy-only aggregates (D9); check: scenarios "Mixed rows", "Stored row" and "Repeated batch" pass
  under `scripts/df-check.sh --db`
- [ ] 6.3 Test first: `internal/routersync/decisions_test.go` and the intake part of `cmd/server/router_sync_test.go`,
  then `POST /router/decisions` and the heartbeat store (D16) with Swagger; check: the named tests pass and the intake
  accepts `router/testdata/contract/decisions-v1.json`
- [ ] 6.4 Test first: `router/service/tests/records.rs` and the record part of `privacy.rs`, then queue, sender, batch
  size, heartbeat and shutdown (D16); check: the named tests pass and the sent batch equals the contract file after
  fixed ids and times
- [ ] 6.5 Peak memory of the release build once more with everything at once (M3 row of D8: refresh, old snapshot still
  held, full record queue with a waiting batch), and the time from the start of a fetch of a document just below 16 MiB
  to its activation; check: `scripts/router-check.sh --http` prints peak memory, answered and refused requests without a
  `FAIL`, and `RESULT.md` holds them and the sum of build time (4.4), fetch and activation beside the 5 s of D14; a
  missed value is reported to the owner

## 7. M4 Image and docs

- [ ] 7.1 `router/Dockerfile` (D19, pinned bases) and `docker-compose.router.yml`; check: CI builds the image for both
  platforms, the container starts read-only as non-root and the SBOM names `serde` (step of H2b), and with b2 or c2
  the image holds the model's `LICENSE` and `NOTICE`; in the sandbox only `cargo build --locked --profile dist` for
  `linux/amd64`, or its skip for memory is named in the PR text
- [ ] 7.2 `docs/examples/agentgateway-callout.yaml`, `SETUP.md` section, `.env.example`, `CHANGELOG.md` (D12), with the
  measured numbers of `RESULT.md`; then `router/service/tests/gateway_example.rs` (fields, model names, fallback,
  `SETUP.md` block); check: the named test and markdownlint pass

## 8. Final checks (each PR)

- [ ] 8.1 `scripts/df-check.sh` (with `--db` in M2 and M3) and `scripts/router-check.sh` (`--eval` from M0, `--http`
  from M1); `./scripts/generate-swagger.sh` leaves `docs/` unchanged; check: `0 fail` and no `FAIL`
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
- **H2a on the finished M0 head, before its merge**: run `cargo deny --manifest-path router/Cargo.toml check` once on a
  machine with network and report `ok` or the findings. Without it no crate that runs code at build time enters `main`.
  Repeat it when a `Cargo.toml`, `Cargo.lock` or `deny.toml` changed after the run.
- **H2b after the merge of M0, before M1**: `.github/workflows/ci.yml`: a job `Router` in `ci-ok` that runs
  `scripts/router-check.sh --ci` and `cargo deny check`, builds both static targets with one pinned toolchain, starts
  both binaries, measures arm64 latency and runs the panic test with the `dist` profile. Two steps run only when their
  path exists: a short run of the fuzz targets (`router/fuzz`, from M1, with a pinned nightly; a long one weekly) and
  the build, scan, SBOM check and read-only start of the image (`router/Dockerfile`, from M4). Actions pinned to full
  SHAs, least permissions, no secret. **If b2 or c2 was chosen:** the job runs `scripts/router-check.sh --fetch-model`
  before the checks and before the image build, from the place pinned in `router/model.json`. It needs two hosts,
  `ghcr.io` (anonymous token, manifest, layer) and `pkg-containers.githubusercontent.com` (where the layer redirects;
  the token is not sent there), and no secret. The first run is the proof of the fetch (D17).
- **H3 before the release**: `.github/workflows/release.yml` builds, scans, pushes and signs `pipimink-router` for both
  platforms from the same tag as the present image; each job has only the permissions it needs, actions are pinned to
  full SHAs, no build cache is used, the SBOM names `serde`; the new package is set to public once. If b2 or c2 was
  chosen, the workflow fetches the files with `--fetch-model` like CI (the same two hosts, no secret), never from a
  model host, and the image holds the model's `LICENSE` and `NOTICE`.
- **H4 after M0**: `scripts/df-check.sh` calls `scripts/router-check.sh` when `router/` exists; `renovate.json` covers
  Cargo and the router's base images; `docs/df/personas.md` names the Rust checks for `implementer` and `reviewer`.
- **H5 inside M0, done (owner decision of 2027-01-02, D17)**: no model host is opened and nothing is downloaded from
  one in the sandbox. The owner delivered the files in the pinned sandbox image and as an artifact of the project's
  container registry. No step is left for him in M0.
- **H6** `AGENTS.md`: "What NOT to assume" and "How routing works" say that model selection is done by an LLM (true only
  for proxy mode without a router); key files, API table, test commands. Joins the consolidated update of
  `release-2-0`.
- **H6a before any router answers real traffic**: `benchmark-v2` M1 to M4 are on `main` and its B-H1 (judges,
  expectations, one complete run) is done. Without it every answer is the `default_model`.
- **H7 after M4, before the first deployment that uses the example and again before the release**: run the example
  against agentgateway v1.8.1 with both built images and confirm that `model: "auto"` is answered by the chosen model,
  the fallback answers with the router stopped and during a `403` and a `503`, a configuration without `failureMode`
  refuses instead, explicit names with `stripPrefix` work, a missing `reasoning_effort` does not break the callout, and
  a cached decision is not reused for another client.
- Operators generate both tokens themselves and keep them in their own secret store.
- Release tag and release notes stay with the owner.
