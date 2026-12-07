# Tasks: penpot-sync-a11y

Order: G0 (plan OK, "Start") first; group 1 lands before run 1, because the designer reads `penpot.md` and the
accessibility review of run 1 reads `contrast.md`. Prompts P1-P5, the count lines D7, the run table D8, the checks 1-6
and the gates G0-G4 are those of `design.md`.

## 1. Repository docs before the runs (implementer, branch `docs/penpot-sync-a11y`)

- [x] 1.1 Append the two rows of design D6 to the end of the light table of `product/design-system/contrast.md`;
  check: `cd web/console && npm ci && npx vitest run src/design-os.test.ts` passes,
  `awk '/^## Light theme$/{f=1;next} /^## /{f=0} f&&/[0-9] \|$/{n++} END{print n+0}' product/design-system/contrast.md`
  prints `81` (79 + 2), the same command with `Dark theme` prints `71`,
  `npx markdownlint-cli2 product/design-system/contrast.md` passes
- [x] 1.2 Edit `product/design-system/penpot.md` as design D9 lists (component table with 51 rows, the disabled
  sentence, the list "Replaced components", the section `## Frames` with 18 rows, `drift: components expected=51`);
  check:
  ``grep -cE '^\| `[A-Z][A-Za-z]*/' product/design-system/penpot.md`` prints `51`,
  ``grep -cE '^\| `Input/(Select|Disabled|Error)`' product/design-system/penpot.md`` prints `0`,
  ``grep -cE '^- `Input/(Select|Disabled|Error)`' product/design-system/penpot.md`` prints `3`,
  ``grep -cE '^\| `(shell|screen)/' product/design-system/penpot.md`` prints `18`,
  `grep -c 'drift: components expected=51' product/design-system/penpot.md` prints `1`,
  `grep -c 'expected=35' product/design-system/penpot.md` prints `0`,
  `grep -c 'disabled variants' product/design-system/penpot.md` prints `0`,
  `grep -c 'disabled buttons use' product/design-system/penpot.md` prints `1`,
  ``grep -E '^\| `Select/Disabled`' product/design-system/penpot.md | grep -c 'dimming'`` prints `1`,
  ``grep -E '^\| `Tab/Focus`' product/design-system/penpot.md | grep -c 'Settings.*Users'`` prints `1`,
  ``grep -cE '^```(js|javascript|ts)' product/design-system/penpot.md`` prints `0`,
  `npx markdownlint-cli2 product/design-system/penpot.md` passes, the design-os test of task 1.1 passes, and the
  disabled sentence, read against design D3, gives buttons 50 % opacity and `Select/Disabled` none
- [x] 1.3 Commit locally, explicit paths, `docs(design): Penpot component and frame list for console v0.8.1`; check:
  `git config user.email | grep -c '@users\.noreply\.github\.com$'` prints `1`, the staged secret grep of `AGENTS.md`
  prints `0`, the public text check of `AGENTS.md` prints `0`,
  `git diff --cached --name-only | grep -cvE '^product/design-system/(penpot|contrast)\.md$'` prints `0` before the
  commit

## 2. Design session preparation (orchestrator)

- [x] 2.1 Designer worktree: a checkout of `docs/penpot-sync-a11y` at the commit of task 1.3, without `.env` and
  `providers.json`, with `brief.md` and `plan.md` copied to its `.plans/penpot-sync-a11y/design/`; check:
  `git merge-base --is-ancestor <task 1.3 commit> HEAD && echo ok` prints `ok`,
  `git check-ignore -q .plans/penpot-sync-a11y/design/plan.md && echo ok` prints `ok`,
  `test ! -e .env && test ! -e providers.json && echo ok` prints `ok`
- [x] 2.2 `cd web/console && npm ci` in the designer worktree, before any launch time; check:
  `test -f web/console/node_modules/tailwindcss/theme.css && test -d web/console/node_modules/lucide-react/dist/esm/icons && echo ok`
  prints `ok`, the icon command of `penpot.md` prints `80`, its two `jq` commands print `64` and `40` (another number
  stops the session: design D4 needs a revised change)

## 3. Design runs (`ux-designer`, orchestrator)

Each run: the owner's G1, launch in the background with the run's prompt (the grant line of design D1 in runs 1 to 3
and their fix rounds, none in run 4), checks 1-6 with the run's numbers of D7 and D8 (check 6 is the owner's
disconnect), design review (section "Review") with at most three fix rounds (P5, each with G1 and checks 1-6), then
`arbiter`. On a failed check or a `SUSPICIOUS:` other than `none`: no export, the owner disconnects at once, restores
the named version and confirms before any other agent runs (design, "Checks after each Penpot run").

- [x] 3.1 Run 1 library (P1), then the owner's "library OK" (G2); check: checks 1-6 pass with the run 1 lines of D7,
  `marked=0/0/19` on the `assets: end` line and `1` new PNG, both review verdicts `OK` or `OK with notes`, every
  `pairs:` entry is a `contrast.md` row that meets its minimum, G2 given in the current session
- [x] 3.2 Run 2 shell (P2); check: checks 1-6 pass with
  `frames: expected=5 present=5 missing=0 extra=0 duplicate=0`, `reuse: expected=20 missing=0` and `6` new PNGs, both
  verdicts `OK` or `OK with notes`, every `pairs:` entry is a `contrast.md` row that meets its minimum
- [x] 3.3 Run 3 screens (P3); check: checks 1-6 pass with
  `frames: expected=18 present=18 missing=0 extra=0 duplicate=0`, `reuse: expected=68 missing=0` and `19` new PNGs,
  both verdicts `OK` or `OK with notes`, every `pairs:` entry is a `contrast.md` row that meets its minimum, no
  `Input/Select`, `Input/Disabled` or `Input/Error` among the components used in `handoff.md`
- [x] 3.4 Run 4 final (P4, without the grant line), right before the owner's approval; check: checks 1-6 pass with the
  run 4 lines of D7 (both `unlinked` scopes `0`), `assets: connect` and `assets: end` equal apart from
  `connect`/`end` with `marked=0/0/19` on both, and `19` new PNGs

## 4. Approval, clean-up and PR

- [x] 4.0 Append the light row of the active navigation icon of design D6 (`link` on `activeSurface`, 5.76) to the end
  of the light table of `product/design-system/contrast.md` and its dark row (`link` on `activeSurface`, 4.94) to the
  end of the dark table, then commit locally, explicit path,
  `docs(design): contrast rows for the active navigation icon`; check:
  `cd web/console && npm ci && npx vitest run src/design-os.test.ts` passes, the light `awk` command of task 1.1 prints
  `82`, the same command with `Dark theme` prints `72`, `npx markdownlint-cli2 product/design-system/contrast.md`
  passes, and before the commit `git diff --cached --name-only | grep -cvE '^product/design-system/contrast\.md$'`
  prints `0`, the staged secret grep and the public text check of `AGENTS.md` print `0`
- [x] 4.1 After the owner's `design: approved` in the current session (G3): replace the pending line under "Approval"
  in `design.md` with `design: approved library/components-a11y, <the 18 frame names of D5> (owner <UTC>)`; check:
  `grep -c '^design: approved ' openspec/changes/penpot-sync-a11y/design.md` prints `1`,
  `grep -c '^design: pending' openspec/changes/penpot-sync-a11y/design.md` prints `0`,
  `grep '^design: approved ' openspec/changes/penpot-sync-a11y/design.md | grep -oE '(library|shell|screen)/[a-z0-9/-]+' | wc -l | tr -d ' '`
  prints `19`,
  `grep '^design: approved ' openspec/changes/penpot-sync-a11y/design.md | grep -ciE 'https?://|[0-9a-f]{8}-[0-9a-f]{4}-'`
  prints `0`
- [x] 4.2 After the owner confirmed the clean-up (G4) in the current session: update the known gap of
  `product/product-roadmap.md` (design D9) and commit locally with task 4.1, explicit paths,
  `docs(design): record the approved Penpot sync`; check:
  `grep -c 'penpot-sync-a11y' product/product-roadmap.md` prints `1`, `npx markdownlint-cli2 product/product-roadmap.md`
  passes, the staged secret grep and the public text check of `AGENTS.md` print `0`
- [x] 4.3 Final checks on the branch; check: `cd web/console && npm ci && npx vitest run src/design-os.test.ts` passes,
  `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes, `openspec validate --all --strict` passes, the secret grep
  and the public text check of `AGENTS.md` print `0`, the guardrail path count of `AGENTS.md` (workflow step 7) prints
  `0`,
  `git diff --name-only origin/main...HEAD | grep -cvE '^(product/design-system/penpot\.md|product/design-system/contrast\.md|product/product-roadmap\.md|openspec/changes/penpot-sync-a11y/)'`
  prints `0` (done 2026-12-07 by the orchestrator after the rebase onto main a2f5c25: vitest 37 passed; markdownlint 0 issues on the 132 tracked Markdown files, SETUP.md MD022 fixed in #144; openspec 20 passed; secret, public text, guardrail and scope counts `0`)
- [x] 4.4 Push `docs/penpot-sync-a11y` and open the PR with the PR text of `design.md` (orchestrator); check: `ci-ok`
  is green on the reviewed head (done: #145 squash-merged 2026-12-07, `ci-ok` green on 2ee2980)

## Handoff

- Give "Start" for this change (G0); the grant line of design D1 is shown to you exactly.
- Before each designer run, fix rounds included: save a named version of `PiPiMink UI`, open it in one browser tab,
  use "Connect here" (`docs/agents.md`, `## Penpot`), keep the tab active and tell the orchestrator.
- Right after each run reports: run counts 1 and 5 of `design-iteration` step 3 outside the sandbox, with the launch
  time and the git directories the orchestrator gives you, and reply with the two numbers only.
- After the orchestrator's exports: disconnect the plugin (or close the tab) and confirm, before any review starts.
- If the orchestrator reports a failed check or a `SUSPICIOUS:` line other than `none`: disconnect at once, restore
  the named version saved before the run and confirm, before any other agent runs.
- Say "library OK" after the review of run 1 (G2).
- Before `design: approved`, spot-check the typography link of a sample of texts in the frames and the new components
  in the Penpot UI: the design panel shows a library typography name, not detached font values.
- Give `design: approved` after run 4 (G3), in the current session.
- Clean-up (G4): save a named version; delete the twelve old frames on `main`; move the 18 frames to `main` and the
  board `library/components-a11y` to `library`; delete `Input/Select`, `Input/Disabled` and `Input/Error`; check by
  name that the assets panel no longer lists the three and that `main` holds each of the 18 frame names once; save a
  named version and tell the orchestrator. Delete the page `wip/penpot-sync-a11y` yourself if you want (agents never
  do).
- Merge the PR or give the GO line `<UTC> #<n> @ <head>`. No release needed: nothing changes for operators.

## Workflow follow-up

- Archive the change after the merge (`openspec archive penpot-sync-a11y --yes`) in the next change or its own small
  PR.
