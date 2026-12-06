# Tasks: penpot-import

Order: G0 (plan OK, answers to Q1-Q3) first; with Q1 = A the change `penpot-library-rule` is merged before group 3
(design.md, "Owner gates"). Prompts P1-P4 and checks 1-6 are those of `design.md`.

## 1. Repository docs (implementer, branch `docs/penpot-import`)

- [ ] 1.1 Write `product/design-system/penpot.md` (design D3, D4, D5 with one table row per component, D7, D9); check:
  the two `jq` commands of D3 print `64` and `40`,
  ``grep -cE '^\| `(Button|Input|Switch|Badge|Card|NavItem|Alert|Shell)/' product/design-system/penpot.md`` prints
  `35`, `cd web/console && npm ci && npx vitest run src/design-os.test.ts` passes, markdownlint passes
- [ ] 1.2 Rename roadmap row 11 of `openspec/project.md` to `penpot-import` (D9); check:
  `grep -c 'penpot-enable' openspec/project.md` prints `0`, `grep -c 'penpot-import' openspec/project.md` prints `1`,
  markdownlint passes
- [ ] 1.3 Commit locally, explicit paths, `docs(design): Penpot library naming rule and drift count`; check:
  `git config user.email | grep -c '@users\.noreply\.github\.com$'` prints `1`, the staged secret grep of `AGENTS.md`
  prints `0`, the public text check prints `0`

## 2. Design session preparation (orchestrator)

- [ ] 2.1 Designer worktree: a checkout of `docs/penpot-import` at task 1.3; write `.plans/penpot-import/design/brief.md`
  and `plan.md`, both pointing to this change (D8); check:
  `git check-ignore -q .plans/penpot-import/design/brief.md && echo ok` prints `ok`
- [ ] 2.2 `cd web/console && npm ci` in the designer worktree, before any launch time; check:
  `test -f web/console/node_modules/tailwindcss/theme.css && test -d web/console/node_modules/lucide-react/dist/esm/icons && echo ok`
  prints `ok`
- [ ] 2.3 With Q1 = A: the worktree contains the merge of `penpot-library-rule`; check:
  `git merge-base --is-ancestor <merge commit> HEAD && echo ok` prints `ok` (with Q1 = B: skip, note it in the ledger)

## 3. Run 1: library (`ux-designer`, P1)

- [ ] 3.1 After the owner reports the session ready (G2), launch `ux-designer` with P1 in the background; check: the
  report says `STATUS: DONE` and `CONNECTED: PiPiMink UI` with the pages `main`, `library`, `wip/penpot-import`
- [ ] 3.2 Run checks 1-6, then write `copy.md`, `log.md`, `handoff.md`; check: every check prints its expected number
  (assets `64`, `40`, `35` plus icons; drift and unlinked `0`; `4` new PNGs)
- [ ] 3.3 Design review by `reviewer` and `a11y-reviewer` from the four PNGs and `handoff.md` (design.md, "Review");
  fix rounds with P3 and checks 1-6 after each, at most three, then `arbiter`; check: both verdicts `OK` or `OK with
  notes`, colour recompute mismatches `0`

## 4. Run 2: screens (`ux-designer`, P2)

- [ ] 4.1 After the owner's library OK (G3, with Q3 = yes) launch `ux-designer` with P2; check: `STATUS: DONE`
- [ ] 4.2 Run checks 1-6, then write the three files; check: colours and typographies delta `0`, drift and unlinked
  `0`, `frames=12`, `12` new PNGs
- [ ] 4.3 Design review as in 3.3 on the twelve PNGs and `handoff.md`; check: both verdicts `OK` or `OK with notes`,
  every `pairs:` entry is a `contrast.md` row that meets its minimum
- [ ] 4.4 Final read-only run with P4 in the session of the approval; check: checks 1-6 with all deltas `0`, drift and
  unlinked `0`, `frames=12`, `0` new PNGs

## 5. Approval and PR

- [ ] 5.1 After the owner's `design: approved <frame ids>` in the current session (G4): replace the pending line under
  "Approval" in `design.md` with it and update the known gap in `product/product-roadmap.md` (D9); check:
  `grep -c '^design: approved ' openspec/changes/penpot-import/design.md` prints `1`,
  `grep -c 'penpot-enable' product/product-roadmap.md` prints `0`, markdownlint passes
- [ ] 5.2 Final checks on the branch; check: `cd web/console && npm ci && npx vitest run src/design-os.test.ts`
  passes, `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes, `openspec validate --all --strict` passes, the
  secret grep and the public text check print `0`, the guardrail path count of `AGENTS.md` (workflow step 7) prints
  `0`, `git diff --name-only origin/main...HEAD | grep -cvE '^(product/design-system/penpot\.md|product/product-roadmap\.md|openspec/project\.md|openspec/changes/penpot-import/)'`
  prints `0`
- [ ] 5.3 Push `docs/penpot-import` and open the PR with the PR text of `design.md` (orchestrator); check: `ci-ok` is
  green on the reviewed head

## Handoff

- Answer Q1-Q3 and give "Start" (G0).
- With Q1 = A: approve the plan of `penpot-library-rule` and merge that guardrail PR yourself before run 1 (never on a
  GO line).
- With Q1 = B: after run 1 turn the swatches, type samples and component boards on `wip/penpot-import` into library
  colours, typographies and components, then tell the orchestrator; the drift count runs in run 2.
- Each design session: start it as `## Penpot` of `docs/agents.md` describes (named version first, pinned server, bind
  check, plugin, one Penpot tab only) and stop the server when it ends.
- Say "library OK" after the library review (G3) and `design: approved <frame ids>` after the final check (G4), each in
  the current session.
- Move the four `library/…` boards to the page `library` and the twelve frames to `main`, save a named version; delete
  the page `wip/penpot-import` yourself if you want (agents never do).
- Merge the PR or give the GO line `<UTC> #<n> @ <head>`. No release needed: nothing changes for operators.

## Workflow follow-up

- Archive the change after the merge (`openspec archive penpot-import --yes`) in the next change or its own small PR.
