# Tasks: routing-profiles (plan only)

Section 1 is this planning change. Sections 2 to 9 are the build tasks for the later autonomous build project; they stay
unticked here and are ticked by the build. Preconditions: `router-decision-api` (P1) and `gateway-catalog` (P2) are
merged. Milestone M1 is sections 2 to 4, M2 sections 5 and 6, M3 sections 7 and 8; each milestone is one PR on top of
the previous one; section 9 runs for each. "Test first" means the named test is written and seen failing first.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (D1 to D12, test plan, owner decisions Q1 to Q5, PR text), specs (`routing-profiles`,
  deltas for `router-decision-api`, `gateway-catalog`, `log-privacy`) and tasks written; check:
  `openspec validate routing-profiles --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`
- [x] 1.3 Plan review round 1 folded in (design "Approval"); check: `openspec validate --all --strict` passes

## 2. M1 Document and validation

- [ ] 2.1 Test first: `internal/routingdoc/profile_test.go` and `document_test.go` (spec "Valid example document",
  "Invalid profiles", "Version 1 import", "Former P1 files", an empty document), then the leaf package
  `internal/routingdoc` (D1a, D3), `config.ModelNamePattern` as an alias of `routingdoc.ModelNamePattern`,
  `internal/routing/categories_test.go` and `docs/examples/routing-profiles.example.json`; check:
  `go test ./internal/routingdoc/... ./internal/routing/...` passes and
  `go list -f '{{join .Imports "\n"}}' ./internal/routingdoc | grep -c pipimink` prints `0`
- [ ] 2.2 Test first: `internal/config/router_profiles_test.go` and `router_config_test.go` additions (spec "Valid
  examples", "Invalid files", "Missing explicit profiles file", "Missing default file", "Bad budget" without
  `ROUTER_TOKEN`), then the file and budget rules of D5; check: `go test -short ./internal/config/...` passes

## 3. M1 Store

- [ ] 3.1 Migration `00004_routing_profiles.sql` (D2), `migrate_sqlmock_test.go` latest version 4,
  `migrate_live_test.go` tables exist; check: `go test ./internal/database/...` passes with PostgreSQL
- [ ] 3.2 Test first: `internal/database/routing_store_sqlmock_test.go` (advisory lock, read and replace in one
  transaction, rollback on a failing change), then `routing_store.go` (`LoadRouting`, `UpdateRouting`, D2); then
  `routing_store_live_test.go` (spec "Switch default", "Round trip", "Concurrent writes"); check: the named tests pass
  with PostgreSQL

## 4. M1 API, seed, snapshot, audit

- [ ] 4.1 Test first: `cmd/server/routing_handlers_test.go` for profiles, default, subjects, costs, import, export
  (spec "Profile API" incl. "Wrong content type", "Default profile", "Subjects", "Model cost tiers", "Import and
  export", "Audit of routing changes" scenarios), then `cmd/server/routing_handlers.go` and the routes (D4, D11);
  check: the named tests pass
- [ ] 4.2 Test first: `cmd/server/routing_seed_test.go` (spec "Seed once"), then the seed, snapshot and reloader of D5
  in `cmd/server/routing_snapshot.go` and `Run`; check: the named test passes
- [ ] 4.3 P2 integration: `s.catalogExclusions` with profile names, issues from the snapshot with
  `fallback_model_not_in_catalog` and `fallback_not_allowed` (`routing.FallbackIssues`, D9); check: spec "Profile names
  excluded", "Profile validation", "Disabled model is in the catalog" and "Fallback outside a caller's allowlist" of the
  `gateway-catalog` delta pass (`cmd/server/gateway_catalog_test.go`)

## 5. M2 Decisions on the gateway path

- [ ] 5.1 Test first: `internal/routing/resolve_test.go` (D6 table) and `candidates_test.go` (spec "Candidate rules"
  all scenarios), then `resolve.go` and `candidates.go` (D6, D7); check: `go test ./internal/routing/...` passes
- [ ] 5.2 Test first: `internal/routing/score_test.go` additions (spec "P1 equivalence", "Cost weight decides"), then
  the weighted score of D7; check: the named tests pass and all P1 scoring tests still pass unmodified
- [ ] 5.3 Test first: `cmd/server/router_profiles_test.go` (spec "Requested profile not allowed", "Immediate effect",
  "No database read per decision", "Never outside the allowlist", "Unlisted client" scenarios, "Direct-source model
  skipped"), then the `user` field, resolution and candidates in `handleRoute` and `pipimink_router_not_allowed_total`;
  check: the named tests and `cmd/server/router_metrics_test.go` (spec "Counters after decisions") pass

## 6. M2 Preview and privacy

- [ ] 6.1 Test first: preview cases in `routing_handlers_test.go` (spec "Preview a coding prompt", "Preview has no side
  effects", "Preview rejection"), then the handler of D8; check: the named tests pass
- [ ] 6.2 Test first: `cmd/server/routing_privacy_test.go` (both log-privacy scenarios); check: passes

## 7. M3 Snippet generator and proxy mode

- [ ] 7.1 Test first: `internal/routing/snippet_test.go` (spec "Matches the P1 example", "Options", "Fallback outside
  a caller's allowlist"), then `internal/routing/snippet.go` (D9) and the handler with parameter validation and
  warnings (spec "Invalid parameters", "Catalog warning" in `routing_handlers_test.go`); check: the named tests pass
- [ ] 7.2 Test first: `cmd/server/proxy_profiles_test.go` (spec "Profile as model name", "No profiles", "Same decision
  on both paths"), then D10; check: the named tests pass, spec "Proxy mode unchanged" of the `router-decision-api`
  delta holds, and `git diff --name-only --diff-filter=MD origin/main...HEAD -- 'cmd/server/*_test.go'
  'internal/llm/*_test.go'` lists no file other than `cmd/server/gateway_catalog_test.go`,
  `cmd/server/router_handlers_test.go` and `cmd/server/router_metrics_test.go` (the proxy tests stay unmodified)

## 8. M3 Docs

- [ ] 8.1 `SETUP.md` section "Routing profiles" (D12), configuration reference update for `ROUTER_PROFILES_FILE`,
  `CHANGELOG.md` entry under `[Unreleased]`; check: `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes
- [ ] 8.2 Swagger annotations on every new handler, `./scripts/generate-swagger.sh`, commit `docs/`; check:
  `grep -c '"/admin/routing/' docs/swagger.json` prints at least `10`

## 9. Final checks (each PR)

- [ ] 9.1 The AGENTS.md check list: console build first, `gofmt -l .` empty, `go vet ./...`, `go test -short ./...`,
  `go mod tidy` leaves `go.mod` and `go.sum` unchanged, `golangci-lint run`, markdownlint, Swagger committed,
  `openspec validate --all --strict`; check: each reports ok
- [ ] 9.2 Secret grep on the branch diff and the staged diff, public text check on diff, commit messages and PR text;
  check: each prints `0`

## Handoff

- Owner, optional before the release: apply a generated snippet with two profiles to agentgateway v1.8.1 (as in the
  P0 spike) and confirm both virtual models call PiPiMink, a profile with `reasoning_effort` passes it to the provider,
  and with `user=true` a key without `user` metadata still gets a decision (the guarded `has(apiKey.user)` expression)
  and is not cached, while two users of one client get separate cache entries; and that a cached decision of one
  virtual model is not reused for another virtual model of the same client and session.
- Operators who use per-user subjects give each gateway API key the metadata field `user` in their gateway
  configuration; identities never come from client headers.
- Release tag and release notes stay with the owner.
