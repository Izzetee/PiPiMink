# Tasks: release-2-0 (plan only)

Section 1 is this planning change. Sections 2 to 8 are the build tasks for the Dark Factory project (section "Dark
Factory execution"); they stay unticked here and are ticked by the build. Milestone M1 (sections 2 to 4) needs P1 to P3
merged and is built before `console-2` M4; milestone M2 (sections 5 to 7) needs every other 2.0 change merged. One PR
each; section 8 runs for each. "Test first" means the named test is written and seen failing first. The release itself
is in the Handoff.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: milestone M1 (sections 2 to 4) and milestone M2 (sections 5 to 7) are each one coordinator task and one pull
  request into `main`; the owner merges each. M1 is built before `console-2` M4. A numbered build task (a split task
  such as `2.1a` counts as its own task) is one `implementer` iteration (`base_task` = the coordinator task,
  `depends_on` the previous iteration with kind `done`), followed by a `reviewer` task; `security` runs once per
  milestone and for every iteration that touches authentication, tokens, logging of request data, configuration
  write-back, scripts or Dockerfiles; `a11y-reviewer` for every iteration that changes `web/console/src`.
- Preconditions: M1 `depends_on` `routing-profiles` M3 (kind `done`); M2 `depends_on` M1 and the merged build of every
  other 2.0 change (`benchmark-v2`, `router-decision-api`, `gateway-catalog`, `routing-profiles`, `brand-2`, `console-2`,
  `console-api-tokens`, `user-token-expiry`; kind `done`).
- Final checks (section 8): `scripts/df-check.sh` (`scripts/df-check.sh --db` where a task names live database tests)
  and `scripts/safety-check.sh --only text --text <PR text file>` replace the by-hand list; each must report `0 fail` or
  only `ok` lines. Completion per role as in the `AGENTS.md` section: a PR owner reports `0 fail`, sets and checks the
  PR text and sees `ci-ok` green on the pushed head with `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main` (through the Git proxy); the
  coordinator repeats them on its own branch before it completes.
- Owner items: edits of guardrail paths cannot be pushed by DF. One consolidated owner item, "`AGENTS.md` API surface,
  configuration defaults and provider types for 2.0", collects them (and the `.gitignore` entry for
  `router-profiles.json`); the owner makes it before the tag; see the Handoff.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (D1 to D9, release checklist, acceptance matrix, test plan, owner decisions Q1 to Q3, PR
  text), specs (`routing-mode`, deltas for `database-migrations` and `release-artifacts`) and tasks written; check:
  `openspec validate release-2-0 --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`
- [x] 1.3 Plan review round 1 and the owner's plan-gate answers folded in (design "Approval"); check:
  `openspec validate --all --strict` passes

## 2. M1 Configuration and setting

- [ ] 2.1 Test first: `internal/config/routing_mode_test.go` (spec "Invalid value" of "Routing mode values", "Reserved
  name"), then `Config.RoutingMode`, the registry entry and the setter (D2); check: `go test -short
  ./internal/config/...` passes

## 3. M1 Resolution, notice, endpoints

- [ ] 3.1 Test first: `cmd/server/routing_mode_test.go` (spec "Default table", "Gateway instance stays in gateway mode",
  "Existing installation notice", "Gateway warnings"), then `resolveRoutingMode`, the atomic state and the start-up
  lines (D2, D3) in `Run`; check: the named tests pass
- [ ] 3.2 Test first: spec "Chat in gateway mode", "Other endpoints" (D4: no route reads the mode); check: the named
  tests pass and spec "Proxy mode unchanged" holds
- [ ] 3.3 Test first: spec "Switch to proxy" and the invalid patch, then the settings hook; check: `go test -race -run
  RoutingMode ./cmd/server/` passes

## 4. M1 Status

- [ ] 4.1 Test first: `cmd/server/status_handler_routing_test.go` (spec "Status fields"), then D5, Swagger annotations
  and `./scripts/generate-swagger.sh`; check: the named test passes and `docs/` is committed; `.env.example` lists
  `ROUTING_MODE`; `CHANGELOG.md` entry under `[Unreleased]`

## 5. M2 Guards

- [ ] 5.1 Test first with fixtures: `internal/database/migrations/forward_only_test.go` (spec "Destructive fixture
  fails"), then run it on the real migrations; check: spec "Current migrations pass"
- [ ] 5.2 `internal/routingdoc/version.go` constant used by the snippet generator (D6); check: `go test
  ./internal/routingdoc/...` passes with the P3 snippet tests unmodified

## 6. M2 Documentation

- [ ] 6.1a Test first: `cmd/server/docs_consistency_test.go` with the version assertion only (spec "Sections and
  version", version part: the section "Supported agentgateway versions" of `SETUP.md` contains `agentgateway v1.8.1`,
  equal to `routingdoc.AgentgatewayReferenceVersion`), seen failing against the current `SETUP.md`, then that section
  (D6); check: the test passes and `go test -short ./cmd/server/...` passes
- [ ] 6.1b Add the section-heading assertions of spec "Sections and version" ("Choose a mode", "Gateway mode
  (recommended)", "Supported agentgateway versions", "Upgrading to 2.0", "Proxy mode") to the test, seen failing, then
  the `SETUP.md` restructuring and the new sections (D7); check: the full scenario passes and `npx markdownlint-cli2
  "**/*.md" "#node_modules"` passes
- [ ] 6.1c `README.md` changes of D7 ("The Core Idea", "How It Works", "Exposed APIs", "Quick Start"); check: `grep -c
  'Choose a mode' README.md` prints at least `1`, the test of 6.1a and 6.1b still passes and markdownlint passes

## 7. M2 Version and changelog

- [ ] 7.1 Test first: `cmd/server/version_consistency_test.go` with the drift fixture (spec "Drift"), then the version
  2.0.0 in `web/console/package.json` and its lockfile, `main.go`, `router/Cargo.toml` and `Cargo.lock`,
  `./scripts/generate-swagger.sh`, and the `CHANGELOG.md` section of D7, all in one commit; a `package.json` at the root
  is never touched (owner step "version manifest" in the Handoff); check: spec "Version 2.0.0" and
  `scripts/router-check.sh` pass; `cd web/console && npm ci && npm run build` passes

## 8. Final checks (each PR)

- [ ] 8.1 `scripts/df-check.sh` covers the `AGENTS.md` check list (console build first, gofmt, vet, `go test -short
  ./...`, `go mod tidy`, lint, console lint, types and tests, markdownlint, `openspec validate --all --strict`, secret
  scan); `./scripts/generate-swagger.sh` leaves `docs/` unchanged; check: `scripts/df-check.sh` reports `0 fail`
- [ ] 8.2 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines
- [ ] 8.3 Adds its example entries (`dev-seed` D9): none expected; `ROUTING_MODE` is not portable, because it decides
  how an instance works; check: "Every stored kind" (`internal/entries/kinds_test.go`) passes

## Handoff

- Owner, before the 2.0 tag: the consolidated `AGENTS.md` update, "`AGENTS.md` API surface, configuration defaults and
  provider types for 2.0" (a guardrail edit DF cannot push, a PR of his own): the API table gains `GET
  /router/snapshot`, `POST /router/decisions` and, as the router's own endpoint, `POST /v1/route`, the
  `/admin/routing/*` rows, `GET /admin/gateway/catalog`, `GET /admin/gateway/health` and the routing fields of `GET
  /admin/status`; the defaults table gains `ROUTING_MODE`, `ROUTER_SYNC_TOKEN`, `ROUTER_SYNC_TOKEN_PREVIOUS`,
  `ROUTER_PROFILES_FILE`, `ROUTER_DECISION_BUDGET`, `ROUTER_URL` and the router's own variables (`ROUTER_TOKEN`,
  `ROUTER_MANAGEMENT_URL` and the rest of `router-decision-api` D3), `GATEWAY_CATALOG_REFRESH_INTERVAL`,
  `GATEWAY_CATALOG_EXCLUDE`, `USER_TOKEN_DEFAULT_TTL` and `USER_TOKEN_MAX_TTL`; the `type` row of the providers table
  gains `agentgateway`; the sections "How routing works" and "What NOT to assume" say that the router decides by
  benchmark scores without an LLM and that the LLM selector remains for proxy mode without a router; key files and test
  commands gain `router/` and `scripts/router-check.sh`; `.gitignore` gains `router-profiles.json`. The sub-items
  collected from the other changes' Handoffs are covered here.
- Owner, step "version manifest", before task 7.1: a `package.json` at the repository root is a guardrail path that DF
  cannot push. Today none exists and `web/console/package.json` is not one. Before M2 the owner confirms with the test
  push of `docs/df/project.md` that the console manifest is accepted. If it is rejected, or if a root manifest exists by
  then, he merges the version 2.0.0 of that manifest with its lockfile as a small PR of his own **before** 7.1. No check
  fails in between, because the version test arrives only with 7.1, which then changes the remaining files.
- Owner: the release checklist of design D8 (upgrade check on a copy of a 0.8.x database, gateway end-to-end check with
  agentgateway v1.8.1, manual accessibility checks of `console-2`), then the tag `v2.0.0` on the merge commit of M2.
- Owner, before the tag: the router part of `release.yml` (`router-decision-api` Handoff H3) is merged.
- Owner, after the tag: verify both release images with `cosign verify` (identity of `release.yml`) and `docker buildx
  imagetools inspect` (SBOM and provenance for `linux/amd64` and `linux/arm64`), and that the GitHub release notes equal
  the `## [2.0.0]` section.
- Operators upgrading from 0.8.x set `ROUTING_MODE` explicitly; values for `ROUTER_TOKEN`, `ROUTER_SYNC_TOKEN` and the
  gateway keys come from their own secret stores and never enter this repository.
