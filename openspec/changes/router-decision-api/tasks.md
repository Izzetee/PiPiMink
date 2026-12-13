# Tasks: router-decision-api (plan only)

Section 1 is this planning change. Sections 2 to 9 are the build tasks for the Dark Factory project (section "Dark
Factory execution"); they stay unticked here and are ticked by the build. Order is the dependency order; milestone M1
(sections 2 to 7) is one PR, M2 (section 8) a second PR on top of it, section 9 runs for each. Where a task says "test
first", the named test is written and seen failing before the code (TDD).

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: milestone M1 (sections 2 to 7) is one coordinator task and one pull request into `main`, milestone M2 (section
  8) a second one on top of it; the owner merges each. A numbered build task (a split task such as `2.1a` counts as its
  own task) is one `implementer` iteration (`base_task` = the coordinator task, `depends_on` the previous iteration with
  kind `done`), followed by a `reviewer` task; `security` runs once per milestone and for every iteration that touches
  authentication, tokens, logging of request data, configuration write-back, scripts or Dockerfiles; `a11y-reviewer` for
  every iteration that changes `web/console/src`.
- Preconditions: none; this is the first change of the 2.0 order, so M1 has no `depends_on`, and M2 depends on M1 with
  kind `done`.
- Final checks (section 9): `scripts/df-check.sh` (`scripts/df-check.sh --db` where a task names live database tests)
  and `scripts/safety-check.sh --only text --text <PR text file>` replace the by-hand list; each must report `0 fail` or
  only `ok` lines. Completion per role as in the `AGENTS.md` section: a PR owner reports `0 fail`, sets and checks the
  PR text and sees `ci-ok` green on the pushed head with `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main` (through the Git proxy); the
  coordinator repeats them on its own branch before it completes.
- Owner items: edits of guardrail paths (`.gitignore`, the API table of `AGENTS.md`) cannot be pushed by DF; they are in
  the Handoff and the `AGENTS.md` rows join the consolidated update of `release-2-0`.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (normative decisions D1 to D13, test plan, owner decisions Q1 to Q6, PR text), specs
  (`router-decision-api`, `log-privacy` delta) and tasks written; check: `openspec validate router-decision-api
  --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`
- [x] 1.3 Plan review round 1 and the owner's plan-gate answers folded in (design "Approval"); check: `openspec validate
  --all --strict` passes

## 2. M1 Configuration

- [ ] 2.1 Test first: `internal/config/router_profiles_test.go` (spec "Profiles file": valid example, invalid-file
  table), then `internal/config/router_profiles.go` with `config.ModelNamePattern` and `router-profiles.example.json`
  per design D3; check: `go test -short ./internal/config/...` passes
- [ ] 2.2 Test first: `internal/config/router_config_test.go` (spec "Router configuration at start" scenarios "Short
  token", "Missing profiles file", "Bad budget", "Router disabled"; spec "Reserved router names" via `ValidateKeyName`),
  then the four `Config` fields and `Load()` rules of D3 and the four `reservedNames` entries; check: the named tests
  pass

## 3. M1 Routing core

- [ ] 3.1 Test first: `internal/routing/classify_test.go` (D5 table, category names, 16 KiB cut on a UTF-8 boundary),
  then `internal/routing/input.go` and `classify.go`; check: `go test ./internal/routing/...` passes
- [ ] 3.2 Test first: `internal/routing/score_test.go` (D6 cases, spec scenarios "Benchmark evidence decides", "Weakness
  tag", "Stable result", 500-case property test), then `internal/routing/score.go`; check: `go test
  ./internal/routing/...` passes

## 4. M1 Authentication

- [ ] 4.1 Test first: `cmd/server/router_auth_test.go` (spec "Router service credential" all scenarios, vault scenario
  of "Reserved router names"), then the exact-path branch in `authMiddleware` (D2); check: the named tests pass and `go
  test -short ./cmd/server/...` passes

## 5. M1 Endpoint

- [ ] 5.1 `internal/models/router.go` request and response types (D4) and the route in `setupRoutes`; check:
  `go build ./...` passes
- [ ] 5.2a Test first: `cmd/server/router_handlers_test.go` (spec "Decision request" "Malformed body", "Body too
  large", "Content parts"; "Per-client candidate set" all scenarios), then `handleRoute` with D4 parsing, profile
  resolution and the `routeDecide` seam; check: the named tests pass
- [ ] 5.2b Test first: the "Budget and default answers" scenarios (all) in `cmd/server/router_handlers_test.go`, then
  the D8 budget handling in `handleRoute`; check: the named tests pass and the scenarios of 5.2a still pass
- [ ] 5.3 `DecideModelBasedOnCapabilitiesContext` in `internal/llm/model_selection.go` with the old method as a wrapper
  and the selector log lines of D7 that print a name only when it is in the given set, the optional `contextDecider`
  assertion and the tie-breaker in `handleRoute`; check: spec "Optional LLM tie-breaker" scenarios and the log-privacy
  scenario "Selector answer echoes the prompt" pass (`router_handlers_test.go`, `router_tiebreak_test.go`) and
  `go test -short ./internal/llm/...` passes with no `internal/llm` test file modified
- [ ] 5.4 Test first: `cmd/server/router_metrics_test.go`, then `cmd/server/router_metrics.go` with pre-initialised
  labels (D10) and the counter calls in middleware and handler; check: spec "Router metrics" scenario passes
- [ ] 5.5 Test first: `cmd/server/router_privacy_test.go` (log-privacy delta, both scenarios); check: passes with the
  handler, default and rejection paths of 5.2a to 5.4
- [ ] 5.6 `cmd/server/router_latency_test.go` `TestRouteDecisionLatency` (spec "Decision latency", workload of D8);
  check: `go test -short -run TestRouteDecisionLatency -v ./cmd/server/` passes with the `300ms` assertion unchanged,
  and the logged p50, p95 and max per body size are written into the SETUP section of task 6.1 with the CPU class of the
  sandbox node (not a workstation) and the Go version; the DF sandbox node is shared, so a failing run is repeated once
  before the failure counts

## 6. M1 Docs and contract

- [ ] 6.1 `docs/examples/agentgateway-callout.yaml` (D12), the `SETUP.md` section with that YAML verbatim and the
  explanations of D12, configuration reference rows, the `.env.example` block, `CHANGELOG.md` entry under
  `[Unreleased]`; check: `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes
- [ ] 6.2 `cmd/server/testdata/router/callout-request.json` and `cmd/server/router_contract_test.go` (spec "Spike-shaped
  request", "Response shape", "Reasoning effort", "Reason carries no prompt text", "Example matches the contract");
  check: the named tests pass
- [ ] 6.3 Swagger annotations on `handleRoute`, then `./scripts/generate-swagger.sh` and commit `docs/`; check:
  `GET /swagger/doc.json` lists `/v1/route` (Swagger test or `grep -c '"/v1/route"' docs/swagger.json` prints `1`)

## 7. M1 Proxy mode unchanged

- [ ] 7.1 Check spec "Proxy mode unchanged": `git fetch origin main`, then `git diff --name-only --diff-filter=MD
  origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/*_test.go'` prints nothing and `go test -short ./...`
  passes

## 8. M2 Decision log

- [ ] 8.1 Migration `00002_routing_decision_source.sql` (D9); update `internal/database/migrate_sqlmock_test.go` for
  latest version 2 and extend `migrate_live_test.go` with the default-values check; check: spec "Callout decision log"
  scenario "Migration" passes (`scripts/df-check.sh --db`, or `go test ./internal/database/...` with PostgreSQL through
  the `DATABASE_URL` that `--db` exports; the `-short` part also runs without)
- [ ] 8.2 `RoutingDecisionRow` fields, `SaveRoutingDecision` with `proxy` default, list queries with the new columns,
  `AND source = 'proxy'` in the ten aggregate functions (D9); check: `internal/database/analytics_live_test.go` (spec
  "Proxy analytics unchanged" "Mixed rows", "Callout decision log" "Decision list") passes under
  `scripts/df-check.sh --db` (with PostgreSQL)
- [ ] 8.3 `handleRoute` writes the callout row (D9) asynchronously; check: spec "Callout decision log" "Row content" and
  the log-privacy delta pass, and task 7.1 still holds

## 9. Final checks (each PR)

- [ ] 9.1 `scripts/df-check.sh` (with `--db` in M2) covers the `AGENTS.md` check list (console build, gofmt, vet, tests,
  `go mod tidy`, lint, markdownlint, `openspec validate --all --strict`, secret scan); `./scripts/generate-swagger.sh`
  leaves `docs/` unchanged; check: `scripts/df-check.sh` reports `0 fail`
- [ ] 9.2 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines

## Handoff

- Owner, optional before the release: run the example configuration against agentgateway v1.8.1 with the built image
  (as in the P0 spike) and confirm a `model: "auto"` request is answered by the chosen model, the fallback answers with
  PiPiMink stopped, explicit `llm.models` names with `stripPrefix` work, and a missing `reasoning_effort` in the answer
  does not break the callout when the transformation line is absent.
- Operators who enable the endpoint generate the router token themselves and keep it in their own secret store, set as
  `ROUTER_TOKEN` for PiPiMink and as the gateway's `PIPIMINK_ROUTER_TOKEN`; the value never enters this repository.
- Owner, optional: a guardrail change of his own adds `router-profiles.json` to `.gitignore`; DF cannot push it. The
  `POST /v1/route` row of the API table of `AGENTS.md` joins the consolidated update listed in the `release-2-0`
  Handoff.
- Release tag and release notes stay with the owner.
