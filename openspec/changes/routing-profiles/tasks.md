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

## 2. M1 Document and validation

- [ ] 2.1 Test first: `internal/routing/profile_test.go` and `document_test.go` (spec "Valid example document",
  "Invalid profiles", "Version 1 import"), then `internal/routing/profile.go`, `document.go` (D3) and
  `docs/examples/routing-profiles.example.json`; check: `go test ./internal/routing/...` passes
- [ ] 2.2 Test first: `internal/config/router_profiles_test.go` and `router_config_test.go` additions (spec "Valid
  examples", "Invalid files", "Missing explicit profiles file", "Missing default file"), then the file rules of D5;
  check: `go test -short ./internal/config/...` passes

## 3. M1 Store

- [ ] 3.1 Migration `00004_routing_profiles.sql` (D2), `migrate_sqlmock_test.go` latest version 4,
  `migrate_live_test.go` tables exist; check: `go test ./internal/database/...` passes with PostgreSQL
- [ ] 3.2 Test first: `internal/database/routing_store_sqlmock_test.go`, then `routing_store.go` (`LoadRouting`,
  `ApplyRouting` in one transaction); then `routing_store_live_test.go` (spec "Switch default", "Round trip"); check:
  the named tests pass with PostgreSQL

## 4. M1 API, seed, snapshot, audit

- [ ] 4.1 Test first: `cmd/server/routing_handlers_test.go` for profiles, default, subjects, costs, import, export
  (spec "Profile API", "Default profile", "Subjects", "Model cost tiers", "Import and export", "Audit of routing
  changes" scenarios), then `cmd/server/routing_handlers.go` and the routes (D4, D11); check: the named tests pass
- [ ] 4.2 Test first: `cmd/server/routing_seed_test.go` (spec "Seed once"), then the seed, snapshot and reloader of D5
  in `cmd/server/routing_snapshot.go` and `Run`; check: the named test passes
- [ ] 4.3 P2 integration: `s.catalogExclusions` with profile names, issues from the snapshot with
  `fallback_model_not_in_catalog`; check: spec "Profile names excluded" and "Profile validation" of the
  `gateway-catalog` delta pass (`cmd/server/gateway_catalog_test.go`)

## 5. M2 Decisions on the gateway path

- [ ] 5.1 Test first: `internal/routing/resolve_test.go` (D6 table) and `candidates_test.go` (spec "Candidate rules"),
  then `resolve.go` and `candidates.go`; check: `go test ./internal/routing/...` passes
- [ ] 5.2 Test first: `internal/routing/score_test.go` additions (spec "P1 equivalence", "Cost weight decides"), then
  the weighted score of D7; check: the named tests pass and all P1 scoring tests still pass unmodified
- [ ] 5.3 Test first: `cmd/server/router_profiles_test.go` (spec "Not allowed through the endpoint", "Immediate
  effect", "No database read per decision", "Never outside the allowlist", "Unlisted client" scenarios), then the
  `user` field, resolution and candidates in `handleRoute` and the `profile_not_allowed` counter label; check: the
  named tests and `cmd/server/router_metrics_test.go` pass

## 6. M2 Preview and privacy

- [ ] 6.1 Test first: preview cases in `routing_handlers_test.go` (spec "Preview a coding prompt", "Preview has no side
  effects", "Preview rejection"), then the handler of D8; check: the named tests pass
- [ ] 6.2 Test first: `cmd/server/routing_privacy_test.go` (both log-privacy scenarios); check: passes

## 7. M3 Snippet generator and proxy mode

- [ ] 7.1 Test first: `internal/routing/snippet_test.go` (spec "Matches the P1 example", "Options"), then
  `internal/routing/snippet.go` (D9) and the handler with parameter validation and warnings (spec "Invalid
  parameters", "Catalog warning" in `routing_handlers_test.go`); check: the named tests pass
- [ ] 7.2 Test first: `cmd/server/proxy_profiles_test.go` (spec "Profile as model name", "No profiles"), then D10;
  check: the named tests pass and `git diff --name-only --diff-filter=MD origin/main...HEAD -- 'cmd/server/*_test.go'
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
  and with `user=true` a key without `user` metadata still gets a decision (the guarded `has(apiKey.user)` expression).
- Operators who use per-user subjects give each gateway API key the metadata field `user` in their gateway
  configuration; identities never come from client headers.
- Release tag and release notes stay with the owner.
