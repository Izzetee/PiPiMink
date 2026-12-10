# Tasks: console-2 (plan only, design first)

Section 1 is this planning change. The design step is **not part of the autonomous build**: it is run by the
orchestrator with the owner through `design-iteration` and has no checkboxes. Sections 2 to 8 are the build tasks for
the later autonomous build project (one PR per milestone of design D1); they stay unticked here. Preconditions: P1 to P3
and `brand-2` merged; M4 also needs `release-2-0` M1. "Test first" means the named test is written and seen failing
first.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (D1 to D8, brief, frame table, test plan, owner decisions Q1 to Q4, PR text), specs
  (`console-2`, deltas for `design-os` and `console-accessibility`) and tasks written; check:
  `openspec validate console-2 --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`

## Before the build: design step (owner-attended, no checkboxes)

- The planner writes the design plan from D2 (task "design plan"); the planner updates this change with the exact
  `library: console-2 …` line; the owner says "Start".
- `ux-designer` runs on `wip/console-2` (several runs: shell and Gateway, Routing, Models and Analytics, Setup, other
  pages), each followed by exports, the owner's disconnect, `reviewer` and `a11y-reviewer`; at most 3 fix rounds per
  run; owner `design: approved <frame ids>`.
- Update of this change: approval line, frame ids per screen in D2, the counts `<components>`, `<frames>`, `<reuse>` in
  the `design-os` delta (and the `aria-modal` count when a dialog component is added), token changes if any; commit
  `docs(openspec): approved design for console-2`.
- [x] 1.3 Plan review round 1 folded in (design "Approval"), MODIFIED requirements in the `console-accessibility` and
  `design-os` deltas; check: `openspec validate --all --strict` passes

## 2. M0 Backend (no design gate)

- [ ] 2.1 Test first: `internal/database/gateway_health_live_test.go` (spec "Health from rows") and
  `analytics_live_test.go` source case (spec "Filter by source"), then `GetGatewayHealth` and
  `GetRoutingDecisionsBySource` (D3, D4); check: `go test ./internal/database/...` passes with PostgreSQL
- [ ] 2.2 Test first: `cmd/server/gateway_health_test.go` (spec "Silent gateway", "Bad window", source parameter, admin
  only), then the handler, the in-process counters and the source parameter; Swagger annotations and
  `./scripts/generate-swagger.sh`; check: the named tests pass and `grep -c '"/admin/gateway/health"' docs/swagger.json`
  prints `1`

## 3. M1 Shell and Gateway page

- [ ] 3.1 Gate; check: spec "Gate check" (`grep -c '^design: approved ' openspec/changes/console-2/design.md` prints
  `1` and `grep -cE '<(components|frames|reuse)>' openspec/changes/console-2/specs/design-os/spec.md` prints `0`), else
  stop with `BLOCKED: console-2 design not approved`
- [ ] 3.2 `axe-core` dev dependency and `web/console/src/a11y.test.tsx` with the helper and its fixtures (spec
  "Rule check catches a defect"); check: the fixture tests pass
- [ ] 3.3 Test first: `AppShell.test.tsx` navigation cases, `App.test.tsx` landing page, `design-os.test.ts` route map
  (spec "New items", "Landing page by mode", "Names while collapsed", "Current console"), then routes, `MainNav` items
  and `product/sections/gateway/spec.md`, `product/shell/spec.md` (D5, D7); check: `npm test` passes
- [ ] 3.4 Test first: `GatewayPage.test.tsx` and `SnippetGenerator.test.tsx` (spec "Not configured", "Error and
  hints", "Refresh", "After a restart", "Warning", "Values in a table", "Copy and window change announced", "Generate
  and copy", "Parameter error", "Snippet region", "Every page error and loading state has a role"), then the page per
  the approved frames (D5); check: the named tests and the `a11y.test.tsx` cases for the page pass

## 4. M2 Routing page

- [ ] 4.1 Test first: `components/routing-profiles/*.test.tsx` and `components/tab-bars.test.tsx` (spec "Edit and
  save", "Field error", "Delete in use", "Routing confirmation", "Preview", "Import replace needs confirmation", "Save
  announced", "Weight error", "Models group", "Every tab bar", "All dialogs marked"), then the page per the frames and
  `product/sections/routing-profiles/spec.md`; check: the named tests and its `a11y.test.tsx` cases pass

## 5. M3 Models and Routing decisions

- [ ] 5.1 Test first: `ModelDashboard.test.tsx` and `RoutingDecisionsList.test.tsx` additions (spec "Removed model",
  "Status badge text", "Callout row"), then the views per the frames and the section files; check: the named tests and
  their `a11y.test.tsx` cases pass

## 6. M4 Setup wizard

- [ ] 6.1 Precondition: `release-2-0` M1 merged; check: `grep -c '"ROUTING_MODE"' internal/config/settings_registry.go`
  prints `1`
- [ ] 6.2 Test first: `SetupPage.test.tsx` (spec "Gateway path requests", "Router token shown once", "Read-only
  configuration", "Steps", "Proxy path steps", "Setup step errors", "Copy and window change announced"), then D6 per
  the frames, a `main` element in the setup layout and `product/sections/setup/spec.md`; check: the named tests and
  the setup `a11y.test.tsx` cases pass

## 7. M5 Other sections

- [ ] 7.1 Providers, Config, Settings, Users, Login in the approved look, a `main` element in the login layout; check: spec "Existing tests" (`npm test`
  passes; the PR lists every changed test assertion with its reason) and the `a11y.test.tsx` cases for these pages pass

## 8. Final checks (each PR)

- [ ] 8.1 The AGENTS.md check list: `cd web/console && npm ci && npm run build`, `npm run lint && npx tsc --noEmit &&
  npm test`, `gofmt -l .` empty, `go vet ./...`, `go test -short ./...`, `golangci-lint run`, markdownlint, Swagger
  committed, `openspec validate --all --strict`; check: each reports ok
- [ ] 8.2 `CHANGELOG.md` entry under `[Unreleased]` per milestone; check: markdownlint passes
- [ ] 8.3 Secret grep on the branch diff and the staged diff, public text check on diff, commit messages and PR text;
  check: each prints `0`

## Handoff

- Owner, before the 2.0 release, manual accessibility checks of D8 on the built console: screen reader pass of the
  gateway setup path and the profile editor, reflow at 320 CSS px and 400 % zoom, keyboard-only walk with visible
  focus, touch target sizes, text spacing; findings become fix issues before the release tag.
- Owner, in Penpot after approval: move the approved boards from `wip/console-2` into `main`.
- Release tag and release notes stay with the owner.
