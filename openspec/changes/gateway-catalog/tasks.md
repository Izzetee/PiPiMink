# Tasks: gateway-catalog (plan only)

Section 1 is this planning change. Sections 2 to 8 are the build tasks for the later autonomous build project; they stay
unticked here and are ticked by the build. Precondition: `router-decision-api` (P1) is merged with both milestones.
Order is the dependency order; milestone M1 (sections 2 to 5) is one PR, M2 (sections 6 and 7) a second PR on top of
it, section 8 runs for each. "Test first" means the named test is written and seen failing before the code.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (D1 to D11, test plan, owner decisions Q1 to Q4, PR text), spec `gateway-catalog` and tasks
  written; check: `openspec validate gateway-catalog --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`
- [x] 1.3 Plan review round 1 folded in (design "Approval"), delta `router-decision-api` added; check:
  `openspec validate --all --strict` passes

## 2. M1 Configuration and type

- [ ] 2.1 Test first: `internal/config/gateway_config_test.go` (spec "Gateway provider type" "Valid example" and
  "Invalid gateway providers"; "Catalog configuration" both scenarios; status line; "Anonymous chat warning"), then
  `config.ProviderTypeAgentGateway`, `internal/config/gateway.go` (`ValidateGatewayProviders`, `GatewayProvider`,
  `gatewayCatalogWarnings`), the two `Config` fields and `Load()` rules of D3, the two `reservedNames` entries and
  `docs/examples/providers.agentgateway.json`; check: `go test -short ./internal/config/...` passes
- [ ] 2.2 Provider API validation in `handleAddProvider`, `handleUpdateProvider`, `handleToggleProvider` (D2); check:
  spec "Second gateway through the API" passes (`cmd/server/gateway_catalog_test.go`)

## 3. M1 Fetch and availability

- [ ] 3.1 Test first: `internal/llm/gateway_catalog_test.go` (spec "Catalog fetch and classification" all scenarios),
  then `internal/llm/gateway_catalog.go` (D4); check: `go test -short ./internal/llm/...` passes with no existing
  `internal/llm` test file modified
- [ ] 3.2 Test first: `internal/models/available_test.go`, then `RemovedUpstreamAt`, `Available()`, the three filters
  and `FromDatabaseMap` (D6), the `ChatWithModelContext` check and the P1 candidate filter with the gateway-source rule;
  check: spec "Collection filters", "Decision endpoint skips a removed model" and "Direct-source model skipped"
  (`cmd/server/gateway_route_test.go`) pass

## 4. M1 Database

- [ ] 4.1 Migration `00003_models_removed_upstream.sql` (D5), `GetAllModels` column, updates of
  `database_sqlmock_test.go` and `migrate_sqlmock_test.go`, extension of `migrate_live_test.go`; check: spec
  "Migration" passes (`go test ./internal/database/...` with PostgreSQL; the `-short` part without)
- [ ] 4.2 Test first: `internal/database/gateway_catalog_sqlmock_test.go`, then `SyncGatewayCatalog` (D5); then
  `internal/database/gateway_catalog_live_test.go`; check: spec "Add, remove, restore" passes with PostgreSQL

## 5. M1 Refresher, status and metrics

- [ ] 5.1 Test first: `cmd/server/gateway_catalog_test.go` refresh cases (spec "Empty or failed refresh",
  "Serialised refreshes", "Discover triggers a refresh", "No gateway provider"), then `cmd/server/gateway_catalog.go`
  (D7: `refreshGatewayCatalog`, `gatewayCatalogStore`, refresher start in `Run`, `discoverModels` branch); check: the
  named tests pass
- [ ] 5.2 Test first: status cases (spec "Status after a refresh", "Not configured", "Admin only"), then
  `cmd/server/gateway_catalog_handlers.go` and the route (D8), `handleListModels` fields (spec "Model list fields");
  check: the named tests pass
- [ ] 5.3 Test first: spec "Metrics after refreshes", then the four metrics (D10); check: the named test passes
- [ ] 5.4 Check spec "Existing tests untouched": `git diff --name-only --diff-filter=MD origin/main...HEAD --
  'cmd/server/*_test.go' 'internal/llm/*_test.go'` prints nothing and `go test -short ./...` passes

## 6. M2 Through the gateway and issues

- [ ] 6.1 Test first: spec "Selection default" (`gateway_config_test.go`), then the default of D3; check: the named
  test passes
- [ ] 6.2 Test first: spec "Benchmark and tagging path" and "Non-chat model kept", then the `fetchAndTagModels`,
  `tagModels` (no deletion, removed targets skipped) and `handleTestProvider` branches (D7); check: the named tests pass
- [ ] 6.3 Test first: spec "Profile validation", "Disabled model is in the catalog" and "Judge and selection model",
  then the issues of D9 and the gauge; check: the named tests pass
- [ ] 6.4 Console: `agentgateway` in `ProviderType` and the `ProviderModal.tsx` select (D2), test
  `ProviderModal.test.tsx`; check: `cd web/console && npm run lint && npx tsc --noEmit && npm test` passes

## 7. M2 Docs

- [ ] 7.1 `SETUP.md` section "Model catalog from the gateway" (D11), configuration reference rows, `.env.example`
  block, `CHANGELOG.md` entry under `[Unreleased]`; check: `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes
- [ ] 7.2 Swagger annotations on the status handler and the changed handlers, `./scripts/generate-swagger.sh`, commit
  `docs/`; check: `grep -c '"/admin/gateway/catalog"' docs/swagger.json` prints `1`

## 8. Final checks (each PR)

- [ ] 8.1 The AGENTS.md check list: console build first, `gofmt -l .` empty, `go vet ./...`, `go test -short ./...`,
  `go mod tidy` leaves `go.mod` and `go.sum` unchanged, `golangci-lint run`, markdownlint, Swagger committed,
  `openspec validate --all --strict`; check: each reports ok
- [ ] 8.2 Secret grep on the branch diff and the staged diff, public text check on diff, commit messages and PR text;
  check: each prints `0`

## Handoff

- Owner, optional before the release: run agentgateway v1.8.1 with explicit `llm.models` entries and one wildcard
  entry, capture its `/v1/models` answer and confirm it has the `data[].id` shape of the test fixture; confirm the
  gateway lists the virtual model `auto` or not (either is handled).
- Operators who use the catalog create PiPiMink's own gateway key in the gateway and keep it in their secret store,
  set as the variable their `api_key_env` names (for example `PIPIMINK_GATEWAY_KEY`); the value never enters this
  repository.
- Release tag and release notes stay with the owner.
