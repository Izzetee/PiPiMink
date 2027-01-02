# Tasks: gateway-catalog (plan only)

Section 1 is this planning change. Sections 2 to 8 are the build tasks for the Dark Factory project (section "Dark
Factory execution"); they stay unticked here and are ticked by the build. Precondition: `router-decision-api` (P1) is
merged with M0 to M4 (DF: `depends_on` its M4 coordinator task, kind `done`). Order is the dependency order;
milestone M1 (sections 2 to 5) is one PR, M2 (sections 6 and 7) a second PR on top of it, section 8 runs for each. "Test
first" means the named test is written and seen failing before the code.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: milestone M1 (sections 2 to 5) is one coordinator task and one pull request into `main`, milestone M2 (sections
  6 and 7) a second one on top of it; the owner merges each. A numbered build task (a split task such as `2.1a` counts
  as its own task) is one `implementer` iteration (`base_task` = the coordinator task, `depends_on` the previous
  iteration with kind `done`), followed by a `reviewer` task; `security` runs once per milestone and for every iteration
  that touches authentication, tokens, logging of request data, configuration write-back, scripts or Dockerfiles;
  `a11y-reviewer` for every iteration that changes `web/console/src`.
- Preconditions: `router-decision-api` M4 merged (P1; the first coordinator task of this change `depends_on` it with
  kind `done`); M2 of this change depends on M1 with kind `done`.
- Final checks (section 8): `scripts/df-check.sh` (`scripts/df-check.sh --db` where a task names live database tests)
  and `scripts/safety-check.sh --only text --text <PR text file>` replace the by-hand list; each must report `0 fail` or
  only `ok` lines. Completion per role as in the `AGENTS.md` section: a PR owner reports `0 fail`, sets and checks the
  PR text and sees `ci-ok` green on the pushed head with `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main` (through the Git proxy); the
  coordinator repeats them on its own branch before it completes.
- Owner items: edits of guardrail paths cannot be pushed by DF. The `type` row of the providers table in `AGENTS.md`
  (new type `agentgateway`) goes to the consolidated update of `release-2-0`; see the Handoff.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (D1 to D11, test plan, owner decisions Q1 to Q4, PR text), spec `gateway-catalog` and tasks
  written; check: `openspec validate gateway-catalog --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`
- [x] 1.3 Plan review round 1 folded in (design "Approval"), delta `router-decision-api` added; check:
  `openspec validate --all --strict` passes

## 2. M1 Configuration and type

- [ ] 2.1a Test first: `internal/config/gateway_config_test.go` (spec "Gateway provider type" "Valid example" and
  "Invalid gateway providers"), then `config.ProviderTypeAgentGateway`, `internal/config/gateway.go`
  (`ValidateGatewayProviders`, `GatewayProvider`) and `docs/examples/providers.agentgateway.json`; check: the named
  tests pass and `go test -short ./internal/config/...` passes
- [ ] 2.1b Test first: `internal/config/gateway_config_test.go` (spec "Catalog configuration" both scenarios; status
  line; "Anonymous chat warning"), then `gatewayCatalogWarnings`, the two `Config` fields and `Load()` rules of D3 and
  the two `reservedNames` entries; check: the named tests pass and `go test -short ./internal/config/...` passes
- [ ] 2.2 Provider API validation in `handleAddProvider`, `handleUpdateProvider`, `handleToggleProvider` (D2); check:
  spec "Second gateway through the API" passes (`cmd/server/gateway_catalog_test.go`)

## 3. M1 Fetch and availability

- [ ] 3.1 Test first: `internal/llm/gateway_catalog_test.go` (spec "Catalog fetch and classification" all scenarios),
  then `internal/llm/gateway_catalog.go` (D4); check: `go test -short ./internal/llm/...` passes with no existing
  `internal/llm` test file modified
- [ ] 3.2 Test first: `internal/models/available_test.go`, then `RemovedUpstreamAt`, `Available()`, the three filters
  and `FromDatabaseMap` (D6), the `ChatWithModelContext` check and the model filter of P1's snapshot builder with the
  gateway-source rule; check: spec "Collection filters", "Snapshot omits a removed model", "Direct-source model
  omitted" and "Default model removed or direct only" pass (`internal/routersync/gateway_source_test.go`; the last one
  also with a test-only case in `router/service/tests/route.rs`) and the contract file of P1 is unchanged

## 4. M1 Database

- [ ] 4.1 Migration `00005_models_removed_upstream.sql` (D5), `GetAllModels` column, updates of
  `database_sqlmock_test.go` and `migrate_sqlmock_test.go`, extension of `migrate_live_test.go`; check: spec
  "Migration" passes (`scripts/df-check.sh --db`, or `go test ./internal/database/...` with PostgreSQL through the
  `DATABASE_URL` that `--db` exports; the `-short` part also runs without)
- [ ] 4.2 Test first: `internal/database/gateway_catalog_sqlmock_test.go`, then `SyncGatewayCatalog` (D5); then
  `internal/database/gateway_catalog_live_test.go`; check: spec "Add, remove, restore" passes under
  `scripts/df-check.sh --db` (with PostgreSQL)

## 5. M1 Refresher, status and metrics

- [ ] 5.1 Test first: `cmd/server/gateway_catalog_test.go` refresh cases (spec "Empty or failed refresh", "Serialised
  refreshes", "Discover triggers a refresh", "No gateway provider"), then `cmd/server/gateway_catalog.go` (D7:
  `refreshGatewayCatalog`, `gatewayCatalogStore`, refresher start in `Run`, `discoverModels` branch); check: the named
  tests pass
- [ ] 5.2 Test first: status cases (spec "Status after a refresh", "Not configured", "Admin only"), then
  `cmd/server/gateway_catalog_handlers.go` and the route (D8), `handleListModels` fields (spec "Model list fields");
  check: the named tests pass
- [ ] 5.3 Test first: spec "Metrics after refreshes", then the four metrics (D10); check: the named test passes
- [ ] 5.4 Check spec "Existing tests untouched": `git fetch origin main`, then `git diff --name-only --diff-filter=MD
  origin/main...HEAD -- 'cmd/server/*_test.go' 'internal/llm/*_test.go'` prints nothing and `go test -short ./...`
  passes

## 6. M2 Through the gateway and issues

- [ ] 6.1 Test first: spec "Selection default" (`gateway_config_test.go`), then the default of D3; check: the named test
  passes
- [ ] 6.2 Test first: spec "Benchmark and tagging path", "Measured model without tags" and "Non-chat
  model kept", then the `fetchAndTagModels`,
  `tagModels` (no deletion, removed targets skipped) and `handleTestProvider` branches (D7); check: the named tests pass
- [ ] 6.3 Test first: spec "Profile validation", "Disabled model is in the catalog", "Judge and selection model"
  and "Judges of a panel",
  then the issues of D9 and the gauge; check: the named tests pass
- [ ] 6.4 Console: `agentgateway` in `ProviderType` and the `ProviderModal.tsx` select (D2), test
  `ProviderModal.test.tsx` (this adds one option to an existing select, so no design gate applies); check: `cd
  web/console && npm run lint && npx tsc --noEmit && npm test` passes

## 7. M2 Docs

- [ ] 7.1 `SETUP.md` section "Model catalog from the gateway" (D11), configuration reference rows, `.env.example`
  block, `CHANGELOG.md` entry under `[Unreleased]`; check: `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes
- [ ] 7.2 Swagger annotations on the status handler and the changed handlers, `./scripts/generate-swagger.sh`, commit
  `docs/`; check: `grep -c '"/admin/gateway/catalog"' docs/swagger.json` prints `1`

## 8. Final checks (each PR)

- [ ] 8.1 `scripts/df-check.sh` (with `--db` where the milestone has live database tests, M1) covers the `AGENTS.md`
  check list (console build, gofmt, vet, tests, `go mod tidy`, lint, markdownlint, `openspec validate --all --strict`,
  secret scan); `./scripts/generate-swagger.sh` leaves `docs/` unchanged; check: `scripts/df-check.sh` reports `0 fail`
- [ ] 8.2 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines
- [ ] 8.3 Adds its example entries (`dev-seed` D9): none expected (the catalog comes from the gateway); check: "Every
  stored kind" (`internal/entries/kinds_test.go`) passes

## Handoff

- Owner, optional before the release: run agentgateway v1.8.1 with explicit `llm.models` entries and one wildcard
  entry, capture its `/v1/models` answer and confirm it has the `data[].id` shape of the test fixture; confirm the
  gateway lists the virtual model `auto` or not (either is handled).
- Operators who use the catalog create PiPiMink's own gateway key in the gateway and keep it in their secret store,
  set as the variable their `api_key_env` names (for example `PIPIMINK_GATEWAY_KEY`); the value never enters this
  repository.
- Owner: the `type` row of the providers table in `AGENTS.md` (new type `agentgateway`) is a guardrail edit DF cannot
  push; it joins the consolidated update listed in the `release-2-0` Handoff.
- Release tag and release notes stay with the owner.
