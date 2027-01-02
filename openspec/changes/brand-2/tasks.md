# Tasks: brand-2 (plan only, design first)

Section 1 is this planning change. The design step below is **not part of the DF build**: it is run by the orchestrator
with the owner through `design-iteration` and has no checkboxes. Sections 2 to 6 are the build tasks for the Dark
Factory project (section "Dark Factory execution"); they stay unticked here and are ticked by the build. The build is
one PR. "Test first" means the named test is written and seen failing first.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: the build (sections 2 to 6) is one coordinator task and one pull request into `main`; the owner merges it. A
  numbered build task (a split task such as `2.1a` counts as its own task) is one `implementer` iteration (`base_task` =
  the coordinator task, `depends_on` the previous iteration with kind `done`), followed by a `reviewer` task; `security`
  runs once per milestone and for every iteration that touches authentication, tokens, logging of request data,
  configuration write-back, scripts or Dockerfiles; `a11y-reviewer` for every iteration that changes `web/console/src`.
- Preconditions: the owner-attended design step is done and the approval commit is merged into `main` (design gate; the
  first coordinator task starts only after the gate of task 2.1 passes on `origin/main`). The raster output of `npm run
  brand` depends on the platform: the DF sandbox (`linux/amd64`) is the reference platform for the spec scenario "Up to
  date"; a run on macOS may differ and is not committed.
- Final checks (section 6): `scripts/df-check.sh` (`scripts/df-check.sh --db` where a task names live database tests)
  and `scripts/safety-check.sh --only text --text <PR text file>` replace the by-hand list; each must report `0 fail` or
  only `ok` lines. Completion per role as in the `AGENTS.md` section: a PR owner reports `0 fail`, sets and checks the
  PR text and sees `ci-ok` green on the pushed head with `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main` (through the Git proxy); the
  coordinator repeats them on its own branch before it completes.
- Owner items: none of the build tasks touches a guardrail or DF-protected path; a task that finds one stops and lists
  the needed edit in the Handoff for the owner.
- Design gate: the UI build depends on the Pi session of `design-iteration` and on the owner's approval commit being
  merged into `main`. The gate reads `origin/main` and never the working tree, which an agent could write: after `git
  fetch origin main`, `git show origin/main:openspec/changes/brand-2/design.md | grep -c '^design: approved '` prints
  `1`, and `git log origin/main --format='%ae%n%B' -G'^design: approved ' -- openspec/changes/brand-2/design.md` lists at
  least one commit and `grep -c '@dark-factory\.localhost'` on that output prints `0` (a line that came in through a DF
  pull request carries persona trailers and fails the gate); otherwise the coordinator asks the owner and stops. Agents
  never write the line.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (D1 to D8, brief, library line, test plan, owner decisions Q1 to Q3, PR text), specs
  (`brand-assets`, `design-os` delta) and tasks written; check: `openspec validate brand-2 --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`
- [x] 1.3 Plan review round 1 folded in (design "Approval"), delta `console-accessibility` added; check:
  `openspec validate --all --strict` passes

## Before the build: design step (owner-attended, no checkboxes)

- `/skill:design-iteration brand-2` with the brief of design D2; the design plan confirms the library line of D1 (an
  update of this change when a count differs) before the owner's "Start".
- `ux-designer` runs on `wip/brand-2` with the library line of D1; exports by the orchestrator; `reviewer` and
  `a11y-reviewer` per round after the disconnect; at most 3 rounds; owner `design: approved <frame ids>`.
- Update of this change (`openspec-update-change`): the approval line under "Approval", the seven SVG sources under
  `openspec/changes/brand-2/assets/`, the palette name in D3; commit `docs(openspec): approved design for brand-2`.

## 2. Gate and tokens

- [ ] 2.1 Check the gate on `origin/main`; check: spec "Gate check" (`git fetch origin main`, then
  `git show origin/main:openspec/changes/brand-2/design.md | grep -c '^design: approved '` prints `1`, seven SVG sources
  exist on `origin/main`, and the persona address count of the approval commit prints `0`, all as in "Dark Factory
  execution"), else stop with `BLOCKED: brand-2 design not approved`
- [ ] 2.2 Test first: brand palette case in `web/console/src/design-os.test.ts` (spec "Brand palette drift") and the
  contrast scan fixtures of the `console-accessibility` delta ("Low brand step fails", "Resolved like its palette"),
  then `"brand"` in `colors.json`, the `--color-brand-*` steps in `app.css` and the palette mapping in `parseColour`
  (D3); check: `cd web/console && npm test` passes

## 3. Vector sources and checks

- [ ] 3.1 Test first: `web/console/src/brand.test.ts` with the fixtures (spec "Unsafe fixtures fail", "Off-token
  colour", "Failing pair named"), then sanitised copies of the sources in `assets/brand/` (D5); check: spec "Clean file
  passes", "Approved assets pass" pass

## 4. Raster set

- [ ] 4.1 `@resvg/resvg-js` as devDependency (`npm install -D`, lockfile committed),
  `web/console/scripts/render-brand.mjs` and the `brand` script (D7), then `npm run brand`; check: spec "Files and
  sizes" passes and spec "Up to date" holds on the reference platform, the DF sandbox (`linux/amd64`; a macOS run may
  render differently and is not committed): `git status --porcelain -- assets/brand web/console/public` prints nothing
  after a second run

## 5. Wiring and docs

- [ ] 5.1 `index.html` links and `AppShell.tsx` logos (D8), `AppShell.test.tsx` scenario; check: spec "Index links" and
  "Shell logo" pass; `npm run lint && npx tsc --noEmit && npm test` passes
- [ ] 5.2 README header, `.markdownlint.json`, `TRADEMARKS.md`, `penpot.md` brand section and six `Logo/` rows (D3),
  `CHANGELOG.md` entry; check: spec "README header" passes, ``grep -cE '^\| `[A-Z][A-Za-z]*/'
  product/design-system/penpot.md`` prints `57`, `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes
- [ ] 5.3 Delete the five old PNGs (Q2); check: spec "No stale references" (`git grep` prints nothing)

## 6. Final checks

- [ ] 6.1 `scripts/df-check.sh` covers the `AGENTS.md` check list (`cd web/console && npm ci && npm run build`, `go
  build ./...` with the embedded console, `go test -short ./...`, `npm run lint && npx tsc --noEmit && npm test`,
  markdownlint, `openspec validate --all --strict`, secret scan); check: `scripts/df-check.sh` reports `0 fail`
- [ ] 6.2 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines
- [ ] 6.3 Adds its example entries (`dev-seed` D9): none expected; check: when `internal/entries/kinds_test.go` is on
  `origin/main`, its "Every stored kind" passes; else n/a, because this change may come before `dev-seed`

## Handoff

- Owner, after the merge: upload `assets/brand/png/social-preview-1280x640.png` as the repository's social preview in
  the GitHub settings (a repository setting; agents never change settings).
- Owner, in Penpot after approval: move the approved boards from `wip/brand-2` into `main` (agents never move boards).
- Owner, before the 2.0 release: check in a browser that the shell shows the light symbol in the light theme and the
  dark symbol in the dark theme (jsdom cannot apply the Tailwind classes).
- Release tag and release notes stay with the owner.
