# Tasks: penpot-import

Order: G0 (plan OK for this change and `penpot-library-rule`, Q1-Q3 confirmed) first; group 3 starts only after the
owner merged `penpot-library-rule` (G1). Prompts P1-P6, the run table D8 and checks 1-5 are those of `design.md`.

## 1. Repository docs (implementer, branch `docs/penpot-import`)

- [x] 1.1 Write `product/design-system/penpot.md` (design D3, D4, D5 with one table row per component, D7 drift and
  unlinked lines, D9; no code block); check: the two `jq` commands of D3 print `64` and `40`, the icon command of D3
  prints `80`,
  ``grep -cE '^\| `(Button|Input|Switch|Badge|Card|NavItem|Alert|Shell)/' product/design-system/penpot.md`` prints
  `35`, ``grep -cE '^```(js|javascript|ts)' product/design-system/penpot.md`` prints `0`,
  `cd web/console && npm ci && npx vitest run src/design-os.test.ts` passes, markdownlint passes
- [x] 1.2 Rename roadmap row 11 of `openspec/project.md` to `penpot-import` (D9); check:
  `grep -c 'penpot-enable' openspec/project.md` prints `0`, `grep -c 'penpot-import' openspec/project.md` prints `1`,
  markdownlint passes
- [x] 1.3 Commit locally, explicit paths, `docs(design): Penpot library naming rule and drift count`; check:
  `git config user.email | grep -c '@users\.noreply\.github\.com$'` prints `1`, the staged secret grep of `AGENTS.md`
  prints `0`, the public text check prints `0`
- [x] 1.4 Extend task 1.1 (D9): the `unlinked` meaning in `product/design-system/penpot.md` states the `texts`
  substitute of D7 (font attributes family, size, weight, line height, letter spacing
  matching no library typography; the plugin API returns no typography reference on `Text` or `TextRange`; expected
  `0`; the owner spot-checks the real link in the Penpot UI before approval); commit locally, explicit paths,
  `docs(design): penpot.md unlinked texts substitute`; check:
  `grep -c 'TextRange' product/design-system/penpot.md` prints `1`,
  ``grep -cE '^```(js|javascript|ts)' product/design-system/penpot.md`` prints `0`, markdownlint passes, the staged
  secret grep of `AGENTS.md` prints `0`, the public text check prints `0`
- [x] 1.5 Add the 12 rows of D9 to `product/design-system/contrast.md` (9 at the end of the light table, 3 at the end
  of the dark table) and the method sentence of D9 (finding A23), before task 3.4 closes (its `pairs:` check reads
  this file); commit locally, explicit paths, `docs(design): contrast rows for Penpot frame pairs`; check:
  `cd web/console && npm ci && npx vitest run src/design-os.test.ts` passes, markdownlint passes,
  `awk '/^## Light theme$/{f=1;next} /^## /{f=0} f&&/[0-9] \|$/{n++} END{print n+0}' product/design-system/contrast.md`
  prints `79` (70 + 9) and the same command with `Dark theme` prints `71` (68 + 3), the staged secret grep of
  `AGENTS.md` prints `0`, the public text check prints `0`

## 2. Design session preparation (orchestrator)

- [ ] 2.1 Designer worktree: a checkout of `docs/penpot-import` at task 1.4 that contains the merge of
  `penpot-library-rule`; write `.plans/penpot-import/design/brief.md` and `plan.md`, both pointing to this change
  (D8); check: `git merge-base --is-ancestor <merge commit> HEAD && echo ok` prints `ok`,
  `git check-ignore -q .plans/penpot-import/design/brief.md && echo ok` prints `ok`
- [ ] 2.2 `cd web/console && npm ci` in the designer worktree, before any launch time, then the icon count `<i>` for
  the prompts; check:
  `test -f web/console/node_modules/tailwindcss/theme.css && test -d web/console/node_modules/lucide-react/dist/esm/icons && echo ok`
  prints `ok`, the icon command of D3 prints `80` (another number replaces `80` in D8 and the prompts and is named in
  the ledger)

## 3. Design runs (`ux-designer`, orchestrator)

Each run: the owner's G2, launch in the background with the run's prompt, checks 1-5 with the run's numbers of D8,
the owner stops the server, design review ("Review") with at most three fix rounds (P5, each with G2 and checks 1-5),
then `arbiter`.

- [ ] 3.1 Run 1 tokens (P1); check: checks 1-5 pass with `library: penpot-import colors=64 typographies=40
  components=0` and `2` new PNGs, both review verdicts `OK` or `OK with notes`, colour recompute mismatches `0`
- [ ] 3.2 Run 2 components (P2), then the owner's "library OK" (G3); check: checks 1-5 pass with
  `components=<35+i>` and `4` new PNGs, both verdicts `OK` or `OK with notes`, G3 given in the current session
- [ ] 3.3 Run 3 shell (P3); check: checks 1-5 pass with `frames: expected=4 present=4 missing=0 extra=0 duplicate=0`,
  `reuse: expected=10 missing=0` and `8` new PNGs, both verdicts `OK` or `OK with notes`, every `pairs:` entry is a
  `contrast.md` row that meets its minimum
- [ ] 3.4 Run 4 sections (P4); check: checks 1-5 pass with `frames: expected=12 present=12 missing=0 extra=0
  duplicate=0`, `reuse: expected=31 missing=0` and `16` new PNGs, both verdicts `OK` or `OK with notes`, every
  `pairs:` entry is a `contrast.md` row that meets its minimum
- [ ] 3.5 Run 5 final (P6), right before the owner's approval; check: checks 1-5 pass with the counts of run 4, both
  `unlinked` scopes `0` and `16` new PNGs

## 4. Approval and PR

- [ ] 4.1 After the owner's `design: approved` in the current session (G4): replace the pending line under "Approval"
  in `design.md` with `design: approved <D6 frame and board names> (owner <UTC>)` and update the known gap in
  `product/product-roadmap.md` (D9); check: `grep -c '^design: approved ' openspec/changes/penpot-import/design.md`
  prints `1`,
  `grep '^design: approved ' openspec/changes/penpot-import/design.md | grep -ciE 'https?://|[0-9a-f]{8}-[0-9a-f]{4}-'`
  prints `0`, `grep -c 'penpot-enable' product/product-roadmap.md` prints `0`, markdownlint passes
- [ ] 4.2 Final checks on the branch; check: `cd web/console && npm ci && npx vitest run src/design-os.test.ts`
  passes, `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes, `openspec validate --all --strict` passes, the
  secret grep and the public text check print `0`, the guardrail path count of `AGENTS.md` (workflow step 7) prints
  `0`, `git diff --name-only origin/main...HEAD | grep -cvE '^(product/design-system/penpot\.md|product/design-system/contrast\.md|product/product-roadmap\.md|openspec/project\.md|openspec/changes/penpot-import/)'`
  prints `0`
- [ ] 4.3 Push `docs/penpot-import` and open the PR with the PR text of `design.md` (orchestrator); check: `ci-ok` is
  green on the reviewed head

## Handoff

- Confirm Q1-Q3 and give "Start" for this change and `penpot-library-rule` (G0).
- Review and merge the `penpot-library-rule` PR yourself before run 1 (guardrail, never on a GO line).
- Before each designer run, fix rounds included: save a named version, start the server, run the bind check and connect
  the plugin as `## Penpot` of `docs/agents.md` describes (one Penpot tab only); stop the server as soon as the run
  reports, before the reviews.
- Say "library OK" after the review of run 2 (G3) and `design: approved` after run 5 (G4), each in the current session.
- Before `design: approved` (G4), spot-check the typography link of a sample of texts in the frames and the library
  components in the Penpot UI: the design panel shows a library typography name, not detached font values. The count
  `texts=0` only proves matching font attributes, because the plugin API returns no typography reference.
- Move the four `library/…` boards to the page `library` and the twelve frames to `main`, save a named version; delete
  the page `wip/penpot-import` yourself if you want (agents never do).
- Merge the PR or give the GO line `<UTC> #<n> @ <head>`. No release needed: nothing changes for operators.

## Workflow follow-up

- Archive the change after the merge (`openspec archive penpot-import --yes`) in the next change or its own small PR.
