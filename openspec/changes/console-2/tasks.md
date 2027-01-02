# Tasks: console-2 (plan only, design first)

Section 1 is this planning change. The design step is **not part of the DF build**: it is run by the orchestrator with
the owner through `design-iteration` and has no checkboxes. Sections 2 to 8 are the build tasks for the Dark Factory
project (section "Dark Factory execution"; one PR per milestone of design D1); they stay unticked here. Preconditions:
M0 needs P1 M3 merged; M1 to M5 need the approved design, `brand-2` and P3 merged; M4 also needs `release-2-0` M1. "Test
first" means the named test is written and seen failing first.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: each milestone M0 to M5 (design D1) is one coordinator task and one pull request into `main`; the owner merges
  each, in order, each on top of the previous one. A numbered build task (a split task such as `2.1a` counts as its own
  task) is one `implementer` iteration (`base_task` = the coordinator task, `depends_on` the previous iteration with
  kind `done`), followed by a `reviewer` task; `security` runs once per milestone and for every iteration that touches
  authentication, tokens, logging of request data, configuration write-back, scripts or Dockerfiles; `a11y-reviewer` for
  every iteration that changes `web/console/src`.
- Preconditions: M0 (section 2) `depends_on` `router-decision-api` M3 (source column, router heartbeats; kind `done`)
  only and may run before the design. M1 to M5 `depends_on` the approved design (gate of task 3.1), `brand-2` and
  `routing-profiles` M3 (kind `done`); M4 also `release-2-0` M1. The Playwright extension of the sandbox image (task
  3.0) is done and its digest pinned in the DF project before any M1 task starts.
- Final checks (section 8): `scripts/df-check.sh` (`scripts/df-check.sh --db` where a task names live database tests)
  and `scripts/safety-check.sh --only text --text <PR text file>` replace the by-hand list; each must report `0 fail` or
  only `ok` lines. Completion per role as in the `AGENTS.md` section: a PR owner reports `0 fail`, sets and checks the
  PR text and sees `ci-ok` green on the pushed head with `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main` (through the Git proxy); the
  coordinator repeats them on its own branch before it completes.
- Owner items: edits of guardrail paths cannot be pushed by DF. The `/admin/gateway/health` row of the API table in
  `AGENTS.md` goes to the consolidated update of `release-2-0`; see the Handoff. The image extension of task 3.0 is made
  by the Pi team or the owner (`df/sandbox/` and `docs/df/` are DF-protected).
- Design gate: M1 to M5 depend on the owner-attended Penpot session (Pi `design-iteration`, which also covers
  `console-api-tokens`) and on the owner's approval commit being merged into `main`. The gate reads `origin/main`, never
  the working tree: after `git fetch origin main`, `git show origin/main:openspec/changes/console-2/design.md | grep -c
  '^design: approved '` prints `1`, and `git log origin/main --format='%ae%n%B' -G'^design: approved ' --
  openspec/changes/console-2/design.md` lists at least one commit and `grep -c '@dark-factory\.localhost'` on that
  output prints `0`; otherwise the coordinator asks the owner and stops. Agents never write the line.
- UI acceptance: each UI task names a Playwright check, `cd web/console && npx playwright test e2e/<name>.spec.ts`, that
  runs the built console with the API stubbed (runner of task 3.2a) and asserts the visible outcome and the role names
  of its scenarios; `scripts/df-check.sh` does not run it, so the iteration runs it and its summary names the result.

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
  `GetRoutingDecisionsBySource` (D3, D4); check: `scripts/df-check.sh --db` (with PostgreSQL) passes
  for `go test ./internal/database/...`
- [ ] 2.2 Test first: `cmd/server/gateway_health_test.go` (spec "Silent gateway", "Router connection", "Bad window",
  source parameter, admin only), then the handler with the heartbeat values and the source parameter; Swagger
  annotations and `./scripts/generate-swagger.sh`; check: the named tests pass and `grep -c '"/admin/gateway/health"'
  docs/swagger.json` prints `1`

## 3. M1 Shell and Gateway page

- [ ] 3.0 First task of M1, before any UI task: extend the sandbox image `ghcr.io/izzetee/pipimink-df-sandbox` with
  Playwright and Chromium at pinned versions, with the extended version check, per the extension rule of
  `df-readiness` design D7 (`df/sandbox/` is DF-protected: the Pi team or the owner makes it in an owner-reviewed PR;
  the owner pins the new digest in the DF project before the DF tasks of M1 start; the browsers are installed at image
  build time, so the sandbox needs no new host); check: the `DF Sandbox Image` workflow of that PR builds and passes its
  smoke steps, and `npx playwright --version` in the new image prints the pinned version

- [ ] 3.1 Gate on `origin/main`; check: spec "Gate check" (`git fetch origin main`, then `git show
  origin/main:openspec/changes/console-2/design.md | grep -c '^design: approved '` prints `1`, `git show
  origin/main:openspec/changes/console-2/specs/design-os/spec.md | grep -cE '<(components|frames|reuse)>'` prints `0`,
  and the persona address count of the approval commit prints `0`, as in "Dark Factory execution"), else stop with
  `BLOCKED: console-2 design not approved`
- [ ] 3.2 `axe-core` dev dependency and `web/console/src/a11y.test.tsx` with the helper and its fixtures (spec "Rule
  check catches a defect"); check: the fixture tests pass
- [ ] 3.2a Playwright runner (the image of task 3.0 provides the browser; this task sets up the repository side):
  `@playwright/test` as a dev dependency at exactly the version the image pins (`npm install -D
  @playwright/test@<version>`, `package-lock.json` committed, `npm ci` as everywhere),
  `web/console/playwright.config.ts` with `testDir` `e2e`, a `webServer` that serves the built console (`vite preview`,
  base `/console/`, on localhost) and the Chromium of the sandbox image (the browser path the image sets; no browser
  download, so no new network host), an `e2e` script, the helper `e2e/stub-api.ts` that stubs the API with `page.route`,
  `e2e/**` added to the Vitest `test.exclude` in `vite.config.ts` (the default excludes stay), and the stubbed smoke
  check `e2e/smoke.spec.ts` (the console shell loads with every API call stubbed); check: `cd web/console && npm test`
  collects no file under `e2e/`, `npm run build && npx playwright test e2e/smoke.spec.ts` passes in the sandbox image,
  `npm run lint` passes and `scripts/df-check.sh` reports `0 fail`
- [ ] 3.3 Test first: `AppShell.test.tsx` navigation cases, `App.test.tsx` landing page, `design-os.test.ts` route map
  (spec "New items", "Landing page by mode", "Names while collapsed", "Current console"), then routes, `MainNav` items
  and `product/sections/gateway/spec.md`, `product/shell/spec.md` (D5, D7); check: `npm test` passes
- [ ] 3.4 Test first: `GatewayPage.test.tsx` and `SnippetGenerator.test.tsx` (spec "Not configured", "Error and hints",
  "Refresh", "After a restart", "Warning", "Values in a table", "Copy and window change announced", "Generate and copy",
  "Parameter error", "Snippet region", "Every page error and loading state has a role"), then the page per the approved
  frames (D5); check: the named tests, `e2e/gateway.spec.ts` (Playwright) and the `a11y.test.tsx` cases for the page
  pass
- [ ] 3.5 Test first: `AppShell.test.tsx` marker case (spec "Development marker"), then the visible marker per the approved
  frame, from the status fields of `dev-seed` D8; the tab title stays; check: the named test passes

## 4. M2 Routing page

- [ ] 4.1a Profiles list and editor: test first `components/routing-profiles/ProfileList.test.tsx`,
  `ProfileEditor.test.tsx` and `components/tab-bars.test.tsx` (spec "Edit and save", "Field error", "Delete in use",
  "Routing confirmation", "Save announced", "Weight error", "Models group", "Every tab bar"), then the Routing page
  shell with the profile list and editor per the frames and `product/sections/routing-profiles/spec.md`; check: the
  named tests, `e2e/routing-profiles.spec.ts` (Playwright) and the `a11y.test.tsx` cases pass
- [ ] 4.1b Defaults and subjects: test first the default profile and subject (client and user defaults with allowed
  profiles) cases of requirement "Subjects, costs, preview, import and export views" in
  `components/routing-profiles/*.test.tsx`, then the views per the frames; check: the named tests,
  `e2e/routing-subjects.spec.ts` (Playwright) and the `a11y.test.tsx` cases pass
- [ ] 4.1c Cost tiers: test first the model cost tier editing (`PUT /admin/routing/model-costs`) cases of the same
  requirement in `components/routing-profiles/*.test.tsx`, then the view per the frames; check: the named tests,
  `e2e/routing-costs.spec.ts` (Playwright) and the `a11y.test.tsx` cases pass
- [ ] 4.1d Preview: test first `components/routing-profiles/Preview.test.tsx` (spec "Preview"), then the preview view
  per the frames; check: the named tests, `e2e/routing-preview.spec.ts` (Playwright) and the `a11y.test.tsx` cases pass
- [ ] 4.1e Import and export: test first the import and export cases in `components/routing-profiles/*.test.tsx` (spec
  "Import replace needs confirmation", "All dialogs marked"), then the views per the frames; check: the named tests,
  `e2e/routing-import.spec.ts` (Playwright) and the `a11y.test.tsx` cases pass

## 5. M3 Models and Routing decisions

- [ ] 5.1 Test first: `ModelDashboard.test.tsx` and `RoutingDecisionsList.test.tsx` additions (spec "Removed model",
  "Status badge text", "Callout row"), then the views per the frames and the section files; check: the named tests,
  `e2e/models-decisions.spec.ts` (Playwright) and their `a11y.test.tsx` cases pass

## 6. M4 Setup wizard

- [ ] 6.1 Precondition: `release-2-0` M1 merged; check: `grep -c '"ROUTING_MODE"' internal/config/settings_registry.go`
  prints `1`
- [ ] 6.2 Test first: `SetupPage.test.tsx` (spec "Gateway path requests", "Router tokens shown once", "Read-only
  configuration", "Steps", "Proxy path steps", "Setup step errors", "Copy and window change announced"), then D6 per
  the frames, a `main` element in the setup layout and `product/sections/setup/spec.md`; check: the named tests,
  `e2e/setup.spec.ts` (Playwright) and the setup `a11y.test.tsx` cases pass

## 7. M5 Other sections

- [ ] 7.1a Providers page in the approved look; check: spec "Existing tests" (`npm test` passes; the PR lists every
  changed test assertion with its reason), the `a11y.test.tsx` case for the page and `e2e/providers.spec.ts`
  (Playwright) pass
- [ ] 7.1b Config page in the approved look; check: spec "Existing tests" as in 7.1a, the `a11y.test.tsx` case for the
  page and `e2e/config.spec.ts` (Playwright) pass
- [ ] 7.1c Settings page in the approved look; check: spec "Existing tests" as in 7.1a, the `a11y.test.tsx` case for the
  page and `e2e/settings.spec.ts` (Playwright) pass
- [ ] 7.1d Users page (Auth & Users) in the approved look; check: spec "Existing tests" as in 7.1a, the `a11y.test.tsx`
  case for the page and `e2e/users.spec.ts` (Playwright) pass
- [ ] 7.1e Login page in the approved look, with a `main` element in the login layout; check: spec "Existing tests" as
  in 7.1a, the `a11y.test.tsx` case for the page and `e2e/login.spec.ts` (Playwright) pass

## 8. Final checks (each PR)

- [ ] 8.1 `scripts/df-check.sh` (with `--db` in M0) covers the `AGENTS.md` check list (`cd web/console && npm ci && npm
  run build`, `npm run lint && npx tsc --noEmit && npm test`, gofmt, vet, `go test -short ./...`, `go mod tidy`, lint,
  markdownlint, `openspec validate --all --strict`, secret scan); `./scripts/generate-swagger.sh` leaves `docs/`
  unchanged; for M1 to M5 the Playwright checks of the milestone pass; check: `scripts/df-check.sh` reports `0 fail`
- [ ] 8.2 `CHANGELOG.md` entry under `[Unreleased]` per milestone; check: markdownlint passes
- [ ] 8.3 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines
- [ ] 8.4 Adds its example entries (`dev-seed` D9): none expected (no new stored kind); check: "Every stored kind"
  (`internal/entries/kinds_test.go`) passes

## Handoff

- Owner, before the 2.0 release, manual accessibility checks of D8 on the built console: screen reader pass of the
  gateway setup path and the profile editor, reflow at 320 CSS px and 400 % zoom, keyboard-only walk with visible focus,
  touch target sizes, text spacing; findings become fix issues before the release tag.
- Owner, in Penpot after approval: move the approved boards from `wip/console-2` into `main`.
- Owner: the `/admin/gateway/health` row of the API table in `AGENTS.md` is a guardrail edit DF cannot push; it joins
  the consolidated update listed in the `release-2-0` Handoff.
- Owner, before M1: review and merge the sandbox image extension of task 3.0 and pin the new digest in the DF project.
- Release tag and release notes stay with the owner.
