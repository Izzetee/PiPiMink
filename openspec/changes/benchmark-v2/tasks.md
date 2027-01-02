# Tasks: benchmark-v2 (plan only)

Section 1 is this planning change. Sections 2 to 6 are the build tasks (milestones M1 to M5, one PR each); they stay
unticked here. "Test first" means the named test is written and seen failing before the code.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: each milestone is one coordinator task and one pull request into `main`; the owner merges each. A numbered task
  is one `implementer` iteration (`base_task` = the coordinator task, `depends_on` the previous iteration with kind
  `done`), followed by a `reviewer` task. `security` runs once per milestone and for 2.3, 2.4, 3.1 to 3.4, 3.6, 4.3, 4.4
  and 5.1 (untrusted model text, patterns, data that leaves, admin paths). `a11y-reviewer` runs for every iteration of
  M5.
- Order: M1 `depends_on` `user-token-expiry` (kind `done`) and may run beside `router-decision-api` M0,
  which touches only `router/`. M2 to M4 each on the milestone before, M2 also on `dev-seed`, which needs the storage of
  M1. `router-decision-api` M1 waits for `dev-seed` too and may run beside M2 and M3; its M2 `depends_on` M3. So the
  router cannot decide for real traffic before this benchmark works.
- Migration: M1 merges before `router-decision-api` M3. First command of M1:
  `git ls-tree --name-only origin/main internal/database/migrations/sql/`; when number 2 is taken, use the next free one
  and tell the coordinator to have the open plans corrected (design D2).
- M5 precondition: `git show origin/main:openspec/changes/console-2/design.md` or this change's design on `origin/main`
  names the approved frames of design D15; else stop and ask the owner. It `depends_on` `console-2` M4.
- No real model is called in a test: stub servers only. No provider key exists in the sandbox.
- Final checks (section 7). Completion per role as in the `AGENTS.md` section.

## 1. Plan (this change)

- [x] 1.1 Proposal, design, spec, tasks and the edits of neighbouring changes; check: `openspec validate --all --strict`
  and markdownlint pass
- [x] 1.2 Owner's answers folded in (design "Owner decisions"); check: as 1.1
- [x] 1.3 Review round 1 (B01 to B08, N01 to N04, S1 to S15) and round 2 (R2-01 to R2-07, R1 to R6) worked in; check: as
  1.1

## 2. M1 Storage, tasks, judges, categories

- [x] 2.1 Test first: `migrate_sqlmock_test.go` (latest version 2, no gap), `migrate_live_test.go` and
  `internal/database/benchmark_v2_live_test.go` "Upgrade keeps edits" without the new tasks, then
  `00002_benchmark_v2.sql` (D2) and the `fresh` mark in `Migrate` (D14); check: pass under `scripts/df-check.sh --db`
- [ ] 2.2 Test first: `cmd/server/config_handlers_test.go` "Old form", "Large task" (save part), then the task fields in
  `internal/benchmark/task.go`, store, reset and handler (D3); check: the scenarios pass and no existing test is changed
- [ ] 2.3 Test first: `internal/benchmark/checks_test.go`, then checks and the answer score (D3); check: scenarios
  "Weighted score", "Check table", "Nothing invented" (scoring part), "Check against expectation" (score part) and
  "Built-in format rule" pass
- [ ] 2.4 Test first: `internal/benchmark/terms_test.go`, then name rules, suggestion and matching (D10); check: scenarios
  "Suggestion" and "Matching table" pass
- [ ] 2.5 Test first: `internal/benchmark/panel_test.go`, then family detection, panel rules and facts (D5, D9); check:
  "Own family excluded", "Never itself" (unit part) and "One judge" pass
- [ ] 2.6 Test first: `cmd/server/benchmark_admin_handlers_test.go`, then the endpoints for judges, settings,
  categories, suggestion and facts (D16), `facts` in `GET /models`, deletion with the model, Swagger; check: "Invalid
  categories", "Family corrected by the operator" (save part), "Facts" and "Access" pass. Every later task that adds an
  endpoint adds it to "Access"

## 3. M2 Runs

- [ ] 3.1 Test first: `internal/benchmark/judge_prompt_test.go`, then the request of D4; check: every scenario that
  names this file passes
- [ ] 3.2a Test first: `internal/llm/benchmark_call_test.go` with stub servers for the three provider formats, then the
  benchmark call of D4 beside the unchanged chat functions; check: "Benchmark call" passes and no existing test of
  `internal/llm` is changed
- [ ] 3.2b Test first: `internal/benchmark/verdict_test.go` with a test clock and stub servers for the three provider
  formats, then parsing, validity and retries; check: the named scenarios pass
- [ ] 3.3 Test first: `internal/benchmark/run_test.go` and `imports_test.go`, then the run over panel and answers with
  second pass and `judge_down` (D6), storing through an interface; check: "Judge down", "What leaves" (run part), "Logs"
  and "No process start" pass
- [ ] 3.4 Test first: run part of `benchmark_v2_live_test.go`, then run, answer and verdict store with index, heartbeat,
  owner token, call reservation and clean-up; check: "Two starts", "Shutdown, crash and resume", "Worker that lost its
  run", "Reset during a run", "Worker stopped before sending", "Crash does not block", "Reset before a resume" and
  "Limit" (store parts) pass under `scripts/df-check.sh --db`
- [ ] 3.5 Test first: `internal/benchmark/estimate_test.go`, then the estimate (D7); check: "Worked example"
  passes
- [ ] 3.6 Test first: `cmd/server/benchmark_runs_test.go`, then start, resume, limit, shutdown, scheduler and the
  present endpoints on the new run (D6, D7, D16), old runner removed, Swagger; check: "Two starts", "Limit", "Targets",
  "No tasks", "Large task", "Reset during a run", "Reset before a resume", "Worker stopped before sending", "Family
  corrected during and after a run" (asking part), "Edit during a run" and "Shutdown, crash and resume" pass and `go
  test -short ./cmd/server/...` passes

## 4. M3 Evaluation and evidence

Merged only together with or right after M2: between them new runs are stored but not yet shown. No release in between.

- [ ] 4.1 Test first: `internal/benchmark/severity_test.go`, then the fit (D5); check: "Severity table", "Judge joins
  later", "No guessed severity" and "Two families without a link" (unit part) pass
- [ ] 4.2 Test first: `internal/benchmark/evaluate_test.go` and `yardstick_test.go`, then score, margin and yardstick (D8);
  check: "Interval table", "Margin above 1", "Order does not matter" and "Other categories untouched" pass
- [ ] 4.3 Test first: evaluation part of `benchmark_v2_live_test.go`, then `benchmark_scores`, `benchmark_counting` and
  `EvidenceForRouter()` (D8, D9); check: "One missing judgement", "Yardstick change", "Two edits in a row",
  "Judges of a result", "Judge joins later", "Two evaluations at once", "Family corrected during and after a run",
  "Two judges of one family after a correction", "Crash after a complete category",
  "Two families without a link", "Never itself", "Family corrected by the operator", "Old and too many names" and
  "What leaves" pass under `scripts/df-check.sh --db`
- [ ] 4.4 Test first: "After the upgrade", "New model" and `cmd/server/benchmark_access_test.go`, then the readers of
  D11, `benchmarkState`, the evidence endpoint and the fields by caller of D16; check: all and "Existing paths" pass
- [ ] 4.5 Test first: "Measured model without tags" in `cmd/server/models_test.go`, then the one function
  for every switch by tags (D9); check: it passes
- [ ] 4.6 Test first: `internal/benchmark/hints_test.go`, then hints and their endpoint (D17); check: "Hint table" and
  "Check against expectation" pass

## 5. M4 Review, new tasks, docs

- [ ] 5.1 Test first: `internal/benchmark/agreement_test.go` and `cmd/server/benchmark_reviews_test.go`, then D12 with its
  endpoints; check: "Blind" and "Agreement table" pass
- [ ] 5.2 Seven harder English tasks (D14), each with expectation; check: a table test finds unique ids, one per category,
  valid checks and a non-empty expectation
- [ ] 5.3 Seven German tasks and the insert at start; check: as 5.2, and "Upgrade keeps edits" passes completely under
  `scripts/df-check.sh --db`, a fresh database has 61 enabled tasks without
  `DEVELOPMENT_INSTANCE`, and "Restart of a development instance" passes
- [ ] 5.4 "Runs, reviews and hints change no task" as one test over M1 to M4; check: it passes under
  `scripts/df-check.sh --db`
- [ ] 5.5 `SETUP.md` section "Benchmark": first rule, where task prompts go, what terms reveal, three judges, families,
  estimate, the limit per run and the worst case of a month, what stays stored and how long, more tasks before more
  answers, what 30 reviews can and cannot show; `CHANGELOG.md` with the API change of D16; `product/` data model; check:
  markdownlint and `design-os.test.ts` pass

## 6. M5 Console (only after the approved design)

- [ ] 6.1 Task form with expectation, examples, weights, checks and the Markdown setting; check: a page test sends every
  field of D3, and the accessibility test of the page passes
- [ ] 6.2 Categories with example prompts, suggested terms and the text about what leaves; check: a page test shows that
  only confirmed terms are sent
- [ ] 6.3 Judges with family, severity and agreement, and the blind review; check: a page test finds no model name before
  the choice, and "Hostile text" and "Limits of the judge check" pass
- [ ] 6.4 Runs with estimate, limit, state, causes and resume, evidence with margin, and hints; check: "Incomplete run"
  passes, and a page test saves answers per task and `max_calls`
- [ ] 6.5 Models page: facts, state, coverage and "Measure"; check: "Not measured" passes, and a model with old results
  only has coverage 0
- [ ] 6.6 `product/` section files of the changed pages; check: `design-os.test.ts` passes

## 7. Final checks (each PR)

- [ ] 7.1 `scripts/df-check.sh` (with `--db` in M1 to M4); `./scripts/generate-swagger.sh` leaves `docs/` unchanged; check:
  `0 fail`
- [ ] 7.2 `scripts/safety-check.sh --base origin/main` and `--only text --text <PR text file>`; check: only `ok` lines
- [ ] 7.3 Adds its example entries (`dev-seed` D9): from M2 on; M1 comes before the rule, `dev-seed` covers its kinds;
  check: "Every stored kind" (`internal/entries/kinds_test.go`) passes

## Handoff

- **B-H1 after M4, before real traffic**: the owner sets three judges, checks the detected families, writes expectations
  for the tasks he cares about, reads the estimate and runs the benchmark once. Then he looks at severity, margins and
  hints; DF has no provider keys and cannot do this. The start values 0.10, 1.2 and two answers are checked against that
  run.
- **B-H2** `AGENTS.md` (guardrail): "How routing works", the API table, key files and the benchmark defaults join the
  consolidated update of `release-2-0`.
- **B-H3** Frames for M5 in the `console-2` design session (design D15).
- **B-H4** After the router's M0, only when b2 or c2 won: before `category-similarity` is planned, the owner is asked what
  may leave PiPiMink for it (design D10).
- A separate runner for generated code is a later change in the backlog (owner decision B6, design D13).
