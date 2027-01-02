# Tasks: routing-profiles (plan only)

Section 1 is this planning change. Sections 2 to 9 are the build tasks for the Dark Factory project (section "Dark
Factory execution"); they stay unticked here and are ticked by the build. Preconditions: `router-decision-api` (P1) and
`gateway-catalog` (P2) are merged, and with them `dev-seed`. Milestone M1 is sections 2 to 4, M2 sections 5 and 6, M3 sections 7 and 8; each
milestone is one PR on top of the previous one; section 9 runs for each. "Test first" means the named test is written
and seen failing first.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: milestone M1 (sections 2 to 4), M2 (sections 5 and 6) and M3 (sections 7 and 8) are each one coordinator task
  and one pull request into `main` on top of the previous milestone; the owner merges each. A numbered build task (a
  split task such as `2.1a` counts as its own task) is one `implementer` iteration (`base_task` = the coordinator task,
  `depends_on` the previous iteration with kind `done`), followed by a `reviewer` task; `security` runs once per
  milestone and for every iteration that touches authentication, tokens, logging of request data, configuration
  write-back, scripts or Dockerfiles; `a11y-reviewer` for every iteration that changes `web/console/src`.
- Preconditions: `gateway-catalog` M2 merged (P2; the first coordinator task `depends_on` it with kind `done`); every
  later milestone depends on the previous one with kind `done`.
- Final checks (section 9): `scripts/df-check.sh` (`scripts/df-check.sh --db` where a task names live database tests)
  and `scripts/safety-check.sh --only text --text <PR text file>` replace the by-hand list; each must report `0 fail` or
  only `ok` lines. Completion per role as in the `AGENTS.md` section: a PR owner reports `0 fail`, sets and checks the
  PR text and sees `ci-ok` green on the pushed head with `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main` (through the Git proxy); the
  coordinator repeats them on its own branch before it completes.
- Owner items: edits of guardrail paths cannot be pushed by DF. The `/admin/routing/*` rows of the API table in
  `AGENTS.md` go to the consolidated update of `release-2-0`; see the Handoff.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (D1 to D12, test plan, owner decisions Q1 to Q5, PR text), specs (`routing-profiles`,
  deltas for `router-decision-api`, `gateway-catalog`, `log-privacy`) and tasks written; check:
  `openspec validate routing-profiles --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`
- [x] 1.3 Plan review round 1 folded in (design "Approval"); check: `openspec validate --all --strict` passes
- [x] 1.4 Re-plan for the Rust router (design D1a, D5, D7, D7a, D8, D10); check: `openspec validate --all --strict`
  passes
- [x] 1.5 Plan review round 2 and the owner's answers O3, O7, O8 folded in (D3, D5 to D7a, D9, D10); check: `openspec
  validate --all --strict` passes

## 2. M1 Document and validation

- [ ] 2.1 Test first: `internal/routingdoc/profile_test.go` and `document_test.go` (spec "Valid example document",
  "Invalid profiles", "Version 1 import", "Former P1 files", an empty document), then the leaf package
  `internal/routingdoc` (D1a, D3), `config.ModelNamePattern` as an alias of `routingdoc.ModelNamePattern`,
  `internal/routingdoc/categories_test.go` and `docs/examples/routing-profiles.example.json`; check:
  `go test ./internal/routingdoc/...` passes and
  `go list -f '{{join .Imports "\n"}}' ./internal/routingdoc | grep -c pipimink` prints `0`
- [ ] 2.2 Test first: `internal/config/router_profiles_test.go` and `router_config_test.go` additions (spec "Valid
  examples", "Invalid files", "Missing explicit profiles file", "Missing default file", "Unsafe sync tokens", "Bad
  budget or router address"), then the file, budget and `ROUTER_URL` rules of D5 and the reserved names; check: `go test
  -short ./internal/config/...` passes

## 3. M1 Store

- [ ] 3.1 Migration `00006_routing_profiles.sql` (D2), `migrate_sqlmock_test.go` latest version 6,
  `migrate_live_test.go` tables exist; check: `scripts/df-check.sh --db` (with PostgreSQL) passes
  for `go test ./internal/database/...`
- [ ] 3.2 Test first: `internal/database/routing_store_sqlmock_test.go` (advisory lock, read and replace in one
  transaction, rollback on a failing change), then `routing_store.go` (`LoadRouting`, `UpdateRouting`, D2); then
  `routing_store_live_test.go` (spec "Switch default", "Round trip", "Concurrent writes"); check: the named tests pass
  under `scripts/df-check.sh --db` (with PostgreSQL)

## 4. M1 API, seed, snapshot, audit

- [ ] 4.1a Test first: `cmd/server/routing_handlers_test.go` for profiles and the default profile (spec "Profile API"
  "Create, replace, delete", "Delete in use", "Not admin", "Wrong content type"; "Default profile" "Switch default"),
  then the profile and default handlers in `cmd/server/routing_handlers.go` and their routes (D4, D11); check: the named
  tests pass
- [ ] 4.1b Test first: `cmd/server/routing_handlers_test.go` for subjects and model cost tiers (spec "Subjects"
  "Subject lifecycle", "Invalid subjects"; "Model cost tiers" "Replace tiers", "Invalid tiers"), then the subject and
  cost handlers and their routes (D4, D11); check: the named tests pass
- [ ] 4.1c Test first: `cmd/server/routing_handlers_test.go` for import, export and audit (spec "Import and export"
  "Round trip", "Version 1 import", "Former P1 files", "Import at the size limit over HTTP", "Atomic failure", "Snapshot
  too large"; "Audit of routing changes" "Audit entry"), then the import, export and audit handlers and their routes
  (D4, D11); check: the named tests pass and the tests of 4.1a and 4.1b still pass
- [ ] 4.2 Test first: `cmd/server/routing_seed_test.go` (spec "Seed once"), then the seed, state and reloader of D5
  in `cmd/server/routing_state.go` and `Run`; check: the named test passes
- [ ] 4.3 P2 integration: `s.catalogExclusions` with profile names, issues from the state with
  `fallback_model_not_in_catalog`, `fallback_not_allowed` and `fallback_reachable_by_denied`
  (`routingdoc.FallbackIssues`, D9); check: spec "Profile names excluded", "Profile validation", "Disabled model is in
  the catalog" and "Fallback outside a caller's allowlist" of the `gateway-catalog` delta pass
  (`cmd/server/gateway_catalog_test.go`)
- [ ] 4.4a Test first: `internal/entries/routing_test.go` and the seed cases of `cmd/server/entries_routing_test.go`,
  then both sections, the binding, `UpdateRoutingTx`, their step in the seed and the examples (D13); check:
  "Placeholders are bound", "Example profiles arrive later", "Default profile arrives later" (private file), "Every
  stored kind" and, under `scripts/df-check.sh --db`, "Example profiles stay as a person left them" pass
- [ ] 4.4b Test first: the import and export cases there and in `cmd/server/entries_routing_live_test.go`, then the sections
  in the entries export and import, with Swagger and `docs/` regenerated (D13); check: "Add and overwrite", "Move
  without user subjects" and "Refused as a whole" pass under `scripts/df-check.sh --db`

## 5. M2 Decisions in the router

- [ ] 5.1 Test first: `snapshot-v2.json`, `router/core/tests/snapshot.rs` and `internal/routersync/snapshot_test.go`
  additions (spec "Contract files", "Direct-source model marked"), then schema 2 in the Rust loader and the Go builder
  (D5); check: both tests pass and the schema 1 file still loads unchanged
- [ ] 5.2 Test first: `router/core/tests/resolve.rs` (D6 table) and `candidates.rs` (spec "Candidate rules" all
  scenarios), then `resolve.rs` and `candidates.rs` in `core` (D6, D7); check: the named tests pass
- [ ] 5.3 Test first: `router/core/tests/score.rs` additions (spec "Default weights", "P1 equivalence", "Quality weight
  zero", "Cost after speed", "Cost weight decides", "Tags under own weights", "Unknown latency never
  helps", "Evidence before cost"), then the weighted score of D7; check: they
  pass and all P1 scoring tests still pass unmodified
- [ ] 5.4 Test first: `router/service/tests/profiles.rs` (spec "Requested profile not allowed", "Change reaches the
  router", "Never outside the allowlist", "Unlisted client", "Restricted client deleted", "Default model not served by
  the gateway", "Longest identity values"), then the `user` field and resolution in the handler,
  `pipimink_router_not_allowed_total` and its heartbeat counter; check: the named tests and `metrics.rs` pass
- [ ] 5.5 Test first: the mode cases of `profiles.rs` and `auth.rs` (spec "Modes need the sync token", "Proxy without a
  default profile", "No trace of a mode", "Same decision on both paths"), then D7a; check: the named tests pass

## 6. M2 Preview and privacy

- [ ] 6.1 Test first: preview cases in `routing_handlers_test.go` with a stub router (spec "Preview a coding prompt",
  "Preview has no side effects", "Preview rejection", "Preview without a router"), then the router client
  `cmd/server/router_client.go` (D7a) and the handler of D8; check: the named tests pass
- [ ] 6.2 Test first: `cmd/server/routing_privacy_test.go` and the `user` case of `router/service/tests/privacy.rs`
  (both log-privacy scenarios); check: both pass

## 7. M3 Snippet generator and proxy mode

- [ ] 7.1 Test first: `internal/routingdoc/snippet_test.go` (spec "Matches the P1 example", "Options", "Fallback outside
  a caller's allowlist", "Fallback reachable by a denied caller"; the comparison parses both YAML texts with
  `go.yaml.in/yaml/v3`, which becomes a direct dependency in `go.mod`), then `internal/routingdoc/snippet.go` (D9) and
  the handler with parameter validation and warnings (spec "Invalid parameters", "Catalog warning" in
  `routing_handlers_test.go`); check: the named tests pass
- [ ] 7.2 Test first: `cmd/server/proxy_profiles_test.go` (spec "Profile as model name", "No profiles", "No router",
  "Router fails") with a stub router, then D10; check: the named tests pass, spec "Proxy mode unchanged" of the
  `router-decision-api` delta holds, and after `git fetch origin main` `git diff --name-only --diff-filter=MD
  origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/*_test.go'` lists no file other than
  `cmd/server/gateway_catalog_test.go` and `cmd/server/router_sync_test.go` (the proxy tests stay unmodified)

## 8. M3 Docs

- [ ] 8.1 `SETUP.md` section "Routing profiles" (D12), configuration reference update for `ROUTER_PROFILES_FILE`,
  `CHANGELOG.md` entry under `[Unreleased]`; check: `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes
- [ ] 8.2 Swagger annotations on every new handler, `./scripts/generate-swagger.sh`, commit `docs/`; check:
  `grep -c '"/admin/routing/' docs/swagger.json` prints at least `10`

## 9. Final checks (each PR)

- [ ] 9.1 In M2 also `scripts/router-check.sh --eval` and `--http` without a `FAIL`. `scripts/df-check.sh` (with `--db`
  in M1, which has live database tests) covers the `AGENTS.md` check list (console build, gofmt, vet, tests, `go mod
  tidy`, lint, markdownlint, `openspec validate --all --strict`, secret scan); `./scripts/generate-swagger.sh` leaves
  `docs/` unchanged; check: `scripts/df-check.sh` reports `0 fail`
- [ ] 9.2 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines
- [ ] 9.3 Adds its example entries (`dev-seed` D9): built in 4.4a (M1); M2 and M3 add a field to them when they add one to
  a profile; check: "Every stored kind" (`internal/entries/kinds_test.go`) passes

## Handoff

- Owner: the CI job `Router` of `router-decision-api` (H2b) must run for M2, which changes Rust code; no new workflow
  part.
- Owner, **before the release, mandatory**: apply a generated snippet with two profiles to agentgateway v1.8.1 and
  confirm that a cached decision of one virtual model is not reused for the other one of the same client and session. If
  it is reused, the release waits: the snippet then needs a cache key with the virtual model or no cache. In the same
  run: both virtual models call the router, `reasoning_effort` reaches the provider, `fallback=false` refuses while the
  router is stopped, and, when `user=true` is offered, a key without `user` metadata still gets a decision and is not
  cached, while two users of one client get separate cache entries.
- Archive order: this change's deltas modify requirements of `router-decision-api` and `gateway-catalog`, so those two
  are archived first, in this order.
- Operators who use per-user subjects give each gateway API key the metadata field `user` in their gateway
  configuration; identities never come from client headers.
- Owner: the `/admin/routing/*` rows of the API table in `AGENTS.md` are a guardrail edit DF cannot push; they join the
  consolidated update listed in the `release-2-0` Handoff.
- Release tag and release notes stay with the owner.
