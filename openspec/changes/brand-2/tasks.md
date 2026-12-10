# Tasks: brand-2 (plan only, design first)

Section 1 is this planning change. The design step below is **not part of the autonomous build**: it is run by the
orchestrator with the owner through `design-iteration` and has no checkboxes. Sections 2 to 6 are the build tasks for
the later autonomous build project; they stay unticked here and are ticked by the build. The build is one PR. "Test
first" means the named test is written and seen failing first.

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

- [ ] 2.1 Check the gate; check: spec "Gate check" (`grep -c '^design: approved ' openspec/changes/brand-2/design.md`
  prints `1`, seven SVG sources exist), else stop with `BLOCKED: brand-2 design not approved`
- [ ] 2.2 Test first: brand palette case in `web/console/src/design-os.test.ts` (spec "Brand palette drift") and the
  contrast scan fixtures of the `console-accessibility` delta ("Low brand step fails", "Resolved like its palette"),
  then `"brand"` in `colors.json`, the `--color-brand-*` steps in `app.css` and the palette mapping in `parseColour`
  (D3); check: `cd web/console && npm test` passes

## 3. Vector sources and checks

- [ ] 3.1 Test first: `web/console/src/brand.test.ts` with the fixtures (spec "Unsafe fixtures fail", "Off-token
  colour", "Failing pair named"), then sanitised copies of the sources in `assets/brand/` (D5); check: spec "Clean file
  passes", "Approved assets pass" pass

## 4. Raster set

- [ ] 4.1 `@resvg/resvg-js` as devDependency (`npm install -D`, lockfile committed), `web/console/scripts/render-brand.mjs`
  and the `brand` script (D7), then `npm run brand`; check: spec "Files and sizes" passes and spec "Up to date" holds
  (`git status --porcelain -- assets/brand web/console/public` prints nothing after a second run)

## 5. Wiring and docs

- [ ] 5.1 `index.html` links and `AppShell.tsx` logos (D8), `AppShell.test.tsx` scenario; check: spec "Index links" and
  "Shell logo" pass; `npm run lint && npx tsc --noEmit && npm test` passes
- [ ] 5.2 README header, `.markdownlint.json`, `TRADEMARKS.md`, `penpot.md` brand section and six `Logo/` rows (D3),
  `CHANGELOG.md` entry; check: spec "README header" passes, ``grep -cE '^\| `[A-Z][A-Za-z]*/' product/design-system/penpot.md``
  prints `57`, `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes
- [ ] 5.3 Delete the five old PNGs (Q2); check: spec "No stale references" (`git grep` prints nothing)

## 6. Final checks

- [ ] 6.1 The AGENTS.md check list: `cd web/console && npm ci && npm run build`, `go build ./...` (embedded console),
  `go test -short ./...`, `npm run lint && npx tsc --noEmit && npm test`, markdownlint, `openspec validate --all
  --strict`; check: each reports ok
- [ ] 6.2 Secret grep on the branch diff and the staged diff, public text check on diff, commit messages and PR text;
  check: each prints `0`

## Handoff

- Owner, after the merge: upload `assets/brand/png/social-preview-1280x640.png` as the repository's social preview in
  the GitHub settings (a repository setting; agents never change settings).
- Owner, in Penpot after approval: move the approved boards from `wip/brand-2` into `main` (agents never move boards).
- Owner, before the 2.0 release: check in a browser that the shell shows the light symbol in the light theme and the
  dark symbol in the dark theme (jsdom cannot apply the Tailwind classes).
- Release tag and release notes stay with the owner.
