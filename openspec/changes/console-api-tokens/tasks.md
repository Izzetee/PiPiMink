# Tasks: console-api-tokens (plan only, design first)

Section 1 is this planning change. The design step below is **not part of the DF build**: it is run by the orchestrator
with the owner through `design-iteration` and has no checkboxes. Sections 2 to 5 are the build tasks for the Dark
Factory project (section "Dark Factory execution"); they stay unticked here and are ticked by the build. The build is
one PR. "Test first" means the named test is written and seen failing first.

## Dark Factory execution

The build runs in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of the
`AGENTS.md` section "Dark Factory runs".

- Units: the build (sections 2 to 5) is one coordinator task and one pull request into `main`; the owner merges it. A
  numbered build task is one `implementer` iteration (`base_task` = the coordinator task, `depends_on` the previous
  iteration with kind `done`), followed by a `reviewer` task and an `a11y-reviewer` task (every iteration changes
  `web/console/src`); `security` runs once before completion.
- Preconditions: `user-token-expiry` merged, `console-2` M1 merged and the approved design merged into `main` (kind
  `done` for the two builds; the design by the gate of task 2.1).
- Final checks (section 5): `scripts/df-check.sh` and `scripts/safety-check.sh --only text --text <PR text file>`; each
  must report `0 fail` or only `ok` lines. The Playwright check of the page, `cd web/console && npx playwright test
  e2e/tokens.spec.ts` (stubbed API), is run by the iteration and named in its summary.
- Diff checks that compare with `origin/main` start with `git fetch origin main`.
- Owner items: none of the tasks touches a guardrail or DF-protected path.
- Design gate: the build depends on the Pi session of `design-iteration` (within the `console-2` series) and on the
  owner's approval commit being merged into `main`. The gate reads `origin/main`, never the working tree: after `git
  fetch origin main`, `git show origin/main:openspec/changes/console-api-tokens/design.md | grep -c '^design: approved
  '` prints `1`, and `git log origin/main --format='%ae%n%B' -G'^design: approved ' --
  openspec/changes/console-api-tokens/design.md` lists at least one commit and `grep -c '@dark-factory\.localhost'` on
  that output prints `0`; otherwise the coordinator asks the owner and stops. Agents never write the line.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (decisions D1 to D8, PR text), specs (`console-api-tokens`, `design-os` delta) and tasks
  written; check: `openspec validate console-api-tokens --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`

## Before the build: design step (owner-attended, no checkboxes)

- `/skill:design-iteration console-api-tokens` within the `console-2` series: frames for the list, the empty state, the
  "no signed-in user" notice, the "Create token" dialog with a field error, the show-once dialog and the revoke
  confirmation, in light and dark theme; `reviewer` and `a11y-reviewer` per round; at most 3 rounds; owner approval
  line with the frame ids.
- Update of this change: the approval line, the frame ids per screen, the `aria-modal` count of a
  `console-accessibility` delta ("All dialogs marked") and the section text; commit
  `docs(openspec): approved design for console-api-tokens`.

## 2. Gate and API client

- [ ] 2.1 Gate on `origin/main`; check: spec "Gate check" (`git fetch origin main`, the `git show` count prints `1`, the
  persona address count of the approval commit prints `0`), else stop with `BLOCKED: console-api-tokens design not
  approved`
- [ ] 2.2 Test first: `web/console/src/api/tokens.test.ts` (list, create with and without `expires_in`, revoke; spec
  "Session identity only" scenario "No admin key sent", including the `GET /auth/me` call), then `api/tokens.ts` and
  `types/tokens.ts`; check: `cd web/console && npm test` passes

## 3. Page

- [ ] 3.1 Test first: `web/console/src/pages/TokensPage.test.tsx` list cases (spec "Token list" "Statuses in words",
  "Session identity only" "No session") and the route map entry `tokens: 'api-tokens'` in `ROUTE_SECTIONS` of
  `web/console/src/design-os.test.ts`; then, in the same task so no test is red between tasks, the page, the route in
  `App.tsx`, the navigation item and the existing navigation test assertions that count items (`AppShell.test.tsx`,
  `App.test.tsx`; the PR lists each changed assertion), `product/shell/spec.md` naming the new item, and the complete
  section spec `product/sections/api-tokens/spec.md` per the approved frames (the six required headings: Purpose, User
  flows with list, create, show once and revoke, UI elements, States, API naming `web/console/src/types/tokens.ts`,
  Accessibility); check: the named tests pass and `cd web/console && npx vitest run src/design-os.test.ts` passes (route
  map, section headings, type file, console scan of the new page)
- [ ] 3.2 Test first: create cases (spec "Create a token" all scenarios, "The token value is shown once" "Cleared on
  close"), then the dialogs per the frames; check: the named tests pass and `npx vitest run src/design-os.test.ts`
  (console scan) stays green
- [ ] 3.3 Test first: revoke cases (spec "Revoke a token" "Confirm and cancel"), then the confirmation with
  `ConfirmDialog`; check: the named tests pass and `npx vitest run src/design-os.test.ts` stays green
- [ ] 3.4 Accessibility cases for every state (spec "Accessible page" "Keyboard flow", "Navigation for a user") in
  `TokensPage.test.tsx` and `a11y.test.tsx` and the Playwright check `e2e/tokens.spec.ts`; check: they pass and the
  existing contrast scan passes

## 4. Docs

- [ ] 4.1 `SETUP.md` pointing to the page and the `CHANGELOG.md` entry under `[Unreleased]` (the Design OS section spec
  and the route map came with task 3.1); check: `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes and `cd
  web/console && npx vitest run src/design-os.test.ts` still passes

## 5. Final checks

- [ ] 5.1 `scripts/df-check.sh` covers the `AGENTS.md` check list (console build, lint, types and tests, gofmt, vet,
  `go test -short ./...`, `go mod tidy`, markdownlint, `openspec validate --all --strict`, secret scan); check:
  `scripts/df-check.sh` reports `0 fail`
- [ ] 5.2 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines
- [ ] 5.3 Adds its example entries (`dev-seed` D9): none (a token is never an example); check: "Every stored kind"
  (`internal/entries/kinds_test.go`) passes

## Handoff

- Owner runs the Penpot design session with the Pi team within the `console-2` series and merges the approval commit
  himself; agents never write the approval line.
- Owner, in Penpot after approval: move the approved boards from `wip/console-api-tokens` into `main`.
- Archive order: `console-2` first, then this change (both modify "One section per console area").
- Release tag and release notes stay with the owner.
