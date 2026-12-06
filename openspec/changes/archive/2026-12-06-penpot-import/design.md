# Design: penpot-import

## Context

See `proposal.md` for the why. Current state:

- The owner connected the Penpot MCP server read-only on 2026-12-06 (`docs/agents.md`, `## Penpot`): the file
  `PiPiMink UI` has the pages `main` and `library`, both empty, and a named version "empty". The first connect count
  is therefore `main=0 library=0` with no library assets.
- Only `ux-designer` has Penpot tools (`high_level_overview`, `penpot_api_info`, `execute_code`, `export_shape`), no
  shell and no write tool. It works only on `wip/<slug>`, returns `copy.md`, `log.md` and `handoff.md` as text after
  every round and exports every frame (`.pi/agents/ux-designer.md`); the orchestrator writes the files after the checks
  of the skill `design-iteration` (step 3).
- **Prerequisite**: today's agent file forbids library assets. The change `penpot-library-rule` (guardrail, owner
  merge) grants them through a prompt line `library: <slug> colors=<a> typographies=<b> components=<c>`, marks every
  created asset with the slug, adds `assets: connect/end` lines with a fingerprint to every run and their check to
  step 3, and stops the server after each designer run. Nothing of this change runs before the owner merged it (G1).
- Tokens: `product/design-system/colors.json` (22 roles per theme, status colours with `text`, `surface` and for error
  and warning `fill`, `fillHover`), `typography.json` (8 steps, 4 weights, Inter and JetBrains Mono),
  `contrast.md` (checked pairs). Values are Tailwind v4 OKLCH steps (`web/console/node_modules/tailwindcss/theme.css`,
  overrides in `web/console/src/app.css`); `node_modules` exists only after `npm ci`.
- The console code uses raw Tailwind classes, not role names; a few steps have no role (for example the amber count
  badge `amber-100`).

## Goals / Non-Goals

**Goals:** a Penpot library whose names and values follow the Design OS tokens and can be checked by read-only counts;
twelve frames of the current console built only from it; a documented rule so later design sessions keep it in step.

**Non-Goals:** pixel-identical frames (the code wins on conflict), redesigns, Penpot native tokens or themes, any
automation that contacts Penpot outside `ux-designer`, new designer modes.

## Decisions

- **D1 Library writes through `penpot-library-rule` (Q1).** Every prompt of this change carries
  `library: penpot-import colors=<a> typographies=<b> components=<c>` with the totals of its run in D8 and no
  `change=` (nothing older to maintain). Plain boards that the owner promotes by hand (the former option B) are
  dropped: run 1 could not pass its asset checks, and 139 hand steps can drift (finding R2).
- **D2 Everything on `wip/penpot-import`; the owner moves.** The designer writes no other page. After his approval the
  owner moves the four `library/…` boards (they hold the main components) to `library` and the twelve frames to `main`.
  Main components keep working when moved between pages.
- **D3 Names follow the tokens** (mechanical, so the drift count needs no list):
  - colours: `<theme>/<role>` (`light/textStrong`) and `<theme>/<status>.<key>` (`dark/error.fill`), the notation of
    `contrast.md`; 44 roles plus 20 status colours today
    (`jq '[.roles[] | keys[]] + [.status[] | .[] | keys[]] | length' product/design-system/colors.json` prints `64`);
  - typographies: `sans/<step>/<weight>` for every step and weight (`sans/sm/medium`) and `mono/<step>` at weight
    normal (`jq '(.scale|length) * (.weights|length) + (.scale|length)' product/design-system/typography.json`
    prints `40`). The full matrix is larger than the console's use but needs no judgement, no list and no later
    addition;
  - components: the fixed list in D5, names `<Component>/<Variant>`;
  - icons: `Icon/<Name>` for every `lucide-react` export the console imports outside tests, by its import name
    (`Icon/Cpu`); the icon command of `penpot.md` prints `80` today. All of them, not only those the twelve frames show,
    so the run has an exact grant and later sessions find every console icon:
    ``find web/console/src \( -name '*.ts' -o -name '*.tsx' \) ! -name '*.test.*' -exec perl -0777 -ne 'print "$1\n" while /import\s*\{([^}]*)\}\s*from\s*.lucide-react./g' {} + | tr ',' '\n' | sed -E 's/ as .*//; s/[[:space:]]//g' | grep -E '^[A-Z]' | sort -u | wc -l | tr -d ' '``.
- **D4 Values from the Tailwind theme, checked twice.** A token `slate-700/50` becomes the hex of `slate-700` with
  opacity 0.5; `white` is `#ffffff`. Hex: OKLCH to OKLab to linear sRGB, clamped, sRGB transfer, rounded to 8 bits,
  the method of `contrast.md`. The designer computes it inside `execute_code`; `a11y-reviewer` recomputes every value
  of the handoff colour table with `python3` from the same sources (tolerance one step per channel). Typographies carry
  family, size in px, weight and line height (unitless `1`, or px divided by size, two decimals).
- **D5 Components, light theme only.** Dark frames use instances with fill and text overrides to `dark/…` colours,
  which keeps them linked; a second set of 35 dark components would double the drift surface.

  | Component | Variants (35 in total) | Mirrors |
  | --- | --- | --- |
  | `Button` | `Primary`, `Primary-Hover`, `Primary-Focus`, `Primary-Disabled`, `Secondary`, `Danger`, `Warning`, `Ghost`, `Icon` | buttons of the section components, `ConfirmDialog.tsx` |
  | `Input` | `Default`, `Focus`, `Error`, `Disabled`, `Select` | `settings/SettingField.tsx`, `ProviderModal.tsx` |
  | `Switch` | `On`, `Off`, `Focus` | the `role="switch"` buttons (`SettingField.tsx`, `TaskCard.tsx`) |
  | `Badge` | `Admin`, `Viewer`, `Success`, `Error`, `Warning`, `Count` | `UserMenu.tsx` role badge, status badges, `MainNav.tsx` count pill |
  | `Card` | `Stat`, `Panel` | `StatCards.tsx`, `KpiCards.tsx`, section panels |
  | `NavItem` | `Default`, `Active`, `Collapsed`, `Focus` | `MainNav.tsx` |
  | `Alert` | `Success`, `Error`, `Warning` | inline status messages of the sections |
  | `Shell` | `Sidebar-Collapsed`, `Sidebar-Expanded`, `MobileHeader` | `AppShell.tsx`, `UserMenu.tsx` |

  Focus variants draw the console's solid 2 px `focusRing` outline; disabled uses the console's 50 % opacity. A class
  without a role maps to the nearest role and is listed under `unmapped:` in `handoff.md`.
- **D6 Twelve frames, Models in both themes (Q2).** Desktop 1440 px wide, mobile 390 px, height to content; section
  frames show the collapsed sidebar and the default tab. "Required instances" are the main components each frame must
  contain somewhere in its tree (nested instances count); `<Component>` alone means any of its variants.

  | Frame | Content | Required instances |
  | --- | --- | --- |
  | `shell/desktop/light`, `shell/desktop/dark` | expanded sidebar (keyboard-focus state), user menu open, Models header | `Shell/Sidebar-Expanded`, `NavItem/Active`, `NavItem/Focus` |
  | `shell/mobile/light`, `shell/mobile/dark` | mobile header and open drawer "Navigation" with backdrop | `Shell/MobileHeader`, `NavItem/Active` |
  | `screen/models/light`, `screen/models/dark` | stat cards, filters, search, model table | `Shell/Sidebar-Collapsed`, `Card/Stat`, `Input`, `Switch` |
  | `screen/providers/light` | provider list and the first provider's detail | `Shell/Sidebar-Collapsed`, `Card/Panel` |
  | `screen/config/light` | tab Benchmarks: task cards and score matrix | `Shell/Sidebar-Collapsed`, `Card/Panel`, `Switch` |
  | `screen/settings/light` | tab Routing with its select fields, no unsaved changes | `Shell/Sidebar-Collapsed`, `Input` |
  | `screen/analytics/light` | time range, KPI cards, usage charts, routing decision log | `Shell/Sidebar-Collapsed`, `Card/Stat` |
  | `screen/users/light` | tab Auth provider | `Shell/Sidebar-Collapsed`, `Input` |
  | `screen/setup/light` | setup wizard, step 1, without the shell | `Input`, `Button/Primary` |

  The four shell frames hold 10 required pairs, all twelve 31. The dark Models frame is part of the contract (spec
  "Console frames from the library"); another section would need a plan revision (finding R4).
- **D7 Count lines, read-only, counts only.** One read-only `execute_code` call returns these lines and nothing else:

  ```text
  drift: colors expected=64 present=<n> missing=<n> extra=<n> value=<n>
  drift: typographies expected=40 present=<n> missing=<n> extra=<n> value=<n>
  drift: components expected=35 present=<n> missing=<n> extra=<n>
  drift: icons expected=<i> present=<n> missing=<n> extra=<n>
  unlinked: scope=<library|frames> fills=<n> strokes=<n> texts=<n>
  frames: expected=<n> present=<n> missing=<n> extra=<n> duplicate=<n>
  reuse: expected=<n> missing=<n>
  ```

  `present` counts assets of the group (colours `light/…`, `dark/…`; typographies `sans/…`, `mono/…`; components the D5
  names; icons `Icon/…`), `missing` expected names absent, `extra` names in the group that are not expected (for
  components: any component outside D5 and `Icon/…`), `value` colours or typographies whose value differs from the token
  (D4 tolerance); components and icons have no value field. `unlinked` counts fills and strokes without a library colour
  in the scope (`library`: the four `library/…` boards; `frames`: the `shell/…` and `screen/…` boards); its `texts`
  counts the texts in the scope whose font attributes (family, size, weight, line height, letter spacing), in any of
  their ranges, match no library typography. This is a named substitute for the typography link: the Penpot plugin API
  returns no typography reference on `Text` or `TextRange`, so the link cannot be read back. The expected value stays
  `0`; the owner spot-checks the real link in the Penpot UI before G4. `frames` looks at the top-level boards of
  `wip/penpot-import` named `shell/…` or `screen/…` against the run's D6 names: `missing` names absent, `extra` such
  boards outside the set, `duplicate` names that occur
  more than once. `reuse` counts the run's (frame, required instance) pairs of D6 and those without a match. When a
  count other than `expected` or `present` is not `0`, `handoff.md` lists the names under `## Count names` (asset and
  frame names only); the checks read the count lines only (finding R7).
- **D8 Runs and their expected counts.** Five designer runs, each reviewed before the next (finding R8); fix rounds
  (P5) repeat the numbers of their run. Every run returns all three sections and exports every board of
  `wip/penpot-import`, so PNGs accumulate and no run needs a mode outside the agent file (finding R1). The four drift
  lines hold `missing=0 extra=0` (and `value=0` where present) from the run that creates the group on; `unlinked` is
  `0` for the run's scope (`texts` as the D7 substitute).

  | Run | Prompt | Builds | `library:` counts | Count lines | New PNGs |
  | --- | --- | --- | --- | --- | --- |
  | 1 tokens | P1 | 64 colours, 40 typographies, boards `library/colors`, `library/typography` | `colors=64 typographies=40 components=0` | drift colors, typographies; unlinked library | `2` |
  | 2 components | P2 | `<i>` icon components, the 35 of D5, boards `library/icons`, `library/components` | `colors=64 typographies=40 components=<35+i>` | all drift lines; unlinked library | `4` |
  | 3 shell | P3 | the four `shell/…` frames | as run 2 | all drift lines; unlinked frames; `frames: expected=4`, `reuse: expected=10` | `8` |
  | 4 sections | P4 | the eight `screen/…` frames | as run 2 | all drift lines; unlinked frames; `frames: expected=12`, `reuse: expected=31` | `16` |
  | 5 final | P6 | nothing (no Penpot write) | as run 2 | lines of run 4 plus unlinked library | `16` |

  `frames` lines must read `present=<expected> missing=0 extra=0 duplicate=0`, `reuse` lines `missing=0`. `<i>` is the
  output of the icon command of D3 in the designer worktree before run 2 (`80` today); the orchestrator puts it into
  the prompts.
- **D9 Repository diff.** `product/design-system/penpot.md` (sections: source rule; colour names and values with the
  `jq` count; typography names and values; the component table of D5; icons with the command of D3; the drift and
  unlinked lines of D7 with their meaning, including the `texts` substitute and the owner's spot check, and when to run
  them: at the end of every design session that touches the library and after any token change). It describes output
  lines only and holds no code: the designer writes its own read-only call (finding S6). Roadmap row 11 of
  `openspec/project.md` names `penpot-import` with the text "Penpot
  library (colours, typographies, components) and the current console screens from the Design OS files, with a token
  drift count", size M, depends on 9, 10 and `penpot-library-rule`, merge "GO or owner". The known gap in
  `product/product-roadmap.md` says the library and frames live in the maintainer's Penpot file (`penpot-import`) and
  that section mobile frames and states are not drawn. `product/design-system/contrast.md` gets the 12 text and
  background pairs the frames use that meet their minimum but have no row (owner decision A15, a11y review of run 4),
  appended to the end of each table, minimum `4.5`, Colours and Ratio as `design-os.test.ts` computes them. Light (9):
  `activeText` on `page` (indigo-700 on slate-50, 7.71); `activeText` on `surface` (indigo-700 on white, 8.07);
  `activeText` on `indigo-50/80 on page` (indigo-700 on indigo-50/80 on slate-50, 7.31); `link` on
  `indigo-50/80 on page` (indigo-600 on indigo-50/80 on slate-50, 5.84); `activeText` on `indigo-50/40 on surface`
  (indigo-700 on indigo-50/40 on white, 7.72); `success.text` on `indigo-50/40 on surface` (emerald-700 on
  indigo-50/40 on white, 5.14); `textMuted` on `indigo-50/40 on surface` (slate-500 on indigo-50/40 on white, 4.56);
  `textMuted` on `slate-50/50 on page` (slate-500 on slate-50/50 on slate-50, 4.55); `slate-800/75` on
  `white/75 on page` (slate-800/75 on white/75 on slate-50, 6.47). Dark (3): `activeText` on `activeSurface on page`
  (indigo-300 on indigo-950/50 on slate-900, 8.46); `activeText` on `indigo-950/40 on page` (indigo-300 on
  indigo-950/40 on slate-900, 8.55); `link` on `indigo-950/40 on page` (indigo-400 on indigo-950/40 on slate-900,
  5.51). Its method paragraph gets one sentence after the compositing rule (finding A23): "A background written
  `<fill> on <base>` (a translucent step or role on a named base, such as `indigo-50/80 on page`) is composited over
  that base." The test recomputes every row; with these rows it passes (checked while planning). No `CHANGELOG.md`
  line (nothing changes for operators), no test change (`design-os.test.ts` keeps passing).
- **D10 Sample data.** Provider names from `providers.example.json` (`openai`, `anthropic`, `local`), public model
  names, users `Ada Example` (`ada@example.com`), base URLs `https://api.openai.com` and `http://localhost:11434`. No
  real instance data, host, person or employer.

## ux-designer prompts

Every prompt starts with: "`origin ok`. Slug `penpot-import`, worktree `<worktree>`, brief and plan in
`.plans/penpot-import/design/` (pointers to this change). `library: penpot-import colors=<a> typographies=<b>
components=<c>` (D8). Contract: `openspec/changes/penpot-import/` (D2-D10, specs) and
`product/design-system/penpot.md`. Page `wip/penpot-import` only. If `.plans/penpot-import/design/log.md` exists, start
`log.md` with its content and append. Run the count lines D8 lists for this run. Export every board of the page to
`<worktree>/.plans/penpot-import/design/frames/<board id>.png`. Return `copy.md`, `log.md` (every created, changed or
deleted board and asset with name and id; all count, asset and export lines) and `handoff.md`."

- **P1 tokens**: "Run 1. Read `colors.json`, `typography.json`, `contrast.md`, `web/console/src/app.css` and
  `web/console/node_modules/tailwindcss/theme.css`. Create the colours and typographies of D3 and D4 (stop `BLOCKED`
  naming the font if Inter or JetBrains Mono is missing) and the boards `library/colors` (light and dark columns,
  swatch and name) and `library/typography`. `handoff.md`: colour table (name, hex, opacity), typography table."
- **P2 components**: "Run 2. Read the console files D5 names and the icon data in
  `web/console/node_modules/lucide-react/dist/esm/icons/`. Create the `Icon/…` components of D3 (`<i>` of D8), then
  the 35 components of D5 with every fill, stroke and text linked, on the boards `library/icons` and
  `library/components`. Change no colour or typography. `handoff.md`: components with size and states, `unmapped:`."
- **P3 shell**: "Run 3. Also read `product/shell/spec.md`, `web/console/src/App.tsx` and
  `web/console/src/components/shell/`. Build the four `shell/…` frames of D6 from library instances, colours and
  typographies (dark frames by overrides to `dark/…`), sample data of D10 only. Create or change no library asset. Log
  `pairs:` with the unique text-colour and background-colour name pairs of the frames. `handoff.md`: frames (name,
  id), components used, the pairs, `unmapped:`, the console files each frame mirrors."
- **P4 sections**: "Run 4. Also read `product/sections/*/spec.md`, `web/console/src/pages/` and the section
  components. Build the eight `screen/…` frames of D6 as in run 3, with labels, order, columns and default tabs as in
  the code. Same `pairs:` and `handoff.md` for all twelve frames."
- **P5 fix round**: "Fix round `<k>` of run `<n>`. Findings: `<ID table>`. Prompt rules of run `<n>`. Fix blockers and
  majors; answer minors and nits with a fix or a one-line reason; change a library asset only where a finding asks."
- **P6 final**: "Run 5, before the owner's approval. No Penpot write. Run the count lines of run 5. Return `copy.md` and
  `handoff.md` as in run 4."

## Checks after each Penpot run

A check passes only on the exact expected number; a missing line fails.

1. Step 3 of `design-iteration`: its six counts, each `0`, in that order, before any other git command, then its asset
   check (`penpot-library-rule`) against the run's `library:` line; then write the three files.
2. The run's `counts: end` equals its `counts: connect` (the last one in `log.md`) for `main` and `library` (first run
   `0` and `0`).
3. The count lines of the run (D8) with the expected numbers.
4. New PNGs: `find .plans/penpot-import/design/frames -name '*.png' -newermt "<launch time>" | wc -l | tr -d ' '`
   prints the run's number of D8.
5. `SUSPICIOUS:` of the report is `none`; otherwise stop and tell the owner.

## Owner gates

Each counts only as an owner message in the current session; a ledger entry is a record.

- **G0** plan OK ("Start") for this change and `penpot-library-rule`, confirming Q1-Q3.
- **G1** the owner has merged `penpot-library-rule` himself.
- **G2** before each designer run (fix rounds included): the owner saves a named version, starts the server, runs the
  bind check, connects the plugin (`docs/agents.md`, `## Penpot`) and says it is ready; after the run's report he stops
  the server, before any review starts (finding S4).
- **G3** (Q3) "library OK" after the review of run 2, before run 3.
- **G4** `design: approved` for the four boards and twelve frames after run 5, given after the owner spot-checked the
  typography link of a sample of texts in the frames and library components in the Penpot UI (D7 `texts` is a
  substitute); the orchestrator records it in the ledger between child runs.
- **G5** the owner moves the boards to `library` and the frames to `main` and saves a named version.
- **G6** the PR merge: GO line or owner merge (no guardrail path in the diff).

## Review

- Plan review: `reviewer`, `security` and `a11y-reviewer`, at most two rounds.
- Design review after each of runs 1 to 4, read-only from the PNGs and `handoff.md`, with the server stopped:
  `reviewer` checks names against `penpot.md`, the component list, that nothing is redesigned and that sample data
  follows D10, and for runs 3 and 4 each frame against the code and section specs (navigation order and labels,
  headings, columns, button labels, default tabs). `a11y-reviewer` recomputes the colour table after run 1 (D4,
  mismatches `0`); after run 2 checks focus variants, field borders and switch tracks at 3:1, component targets of at
  least 24 by 24 px and that badges and alerts carry text, not colour alone; after runs 3 and 4 checks every `pairs:`
  entry against a row of `contrast.md` and its minimum. Not checked: screen readers and keyboard, which need the built
  app.
- PR diff: `reviewer` and `security`.

## Risks / Trade-offs

- [An agent writes into the owner's Penpot file; `execute_code` reaches the whole file] → named version before every
  run, page discipline, page counts, the marker and fingerprint of `penpot-library-rule` after every run, the owner's
  look before approval; he moves the results and can restore the version.
- [Every Penpot-side count is computed by the designer] → it catches slips, not intent; the named version and the
  owner's look stay the main control (`penpot-library-rule`, D5).
- [The MCP server's origin and host checks: the owner accepted the risk of `docs/agents.md` ("Accepted risk on 4401 and
  4402") on 2026-12-06T08:47Z] → the server runs only during a designer run, never during reviews, bind check, a single
  Penpot tab, no other browser.
- [`export_shape` can write a PNG to any path] → the export and worktree counts of check 1; the agent rule.
- [Penpot content or tool output reads like an instruction] → data only; reported under `SUSPICIOUS:`, the run stops.
- [Frames drift from the console after later code changes] → `penpot.md` asks every console `design-iteration` to
  start from the current code and re-run the drift count; the code wins on conflict.
- [Fonts missing in the Penpot instance] → the run stops `BLOCKED` naming the font; no substitute font.
- [Five runs, each with owner start and stop] → small, separately reviewed batches; a run that needs more than three
  fix rounds goes to `arbiter`, then the owner, who may split the remaining runs into a follow-up change.
- [Required instances cannot prove every visual element is an instance] → they prove the shell and key components are
  reused; `unlinked` proves every fill and stroke uses the library and every text matches a library typography by its
  font attributes (D7); the reviewers see the rest.
- [The plugin API returns no typography reference on `Text` or `TextRange`, so `texts=0` proves matching font
  attributes, not a link: a detached text with the same attributes passes and would miss a later typography change] →
  P2-P4 ask for linked texts; the owner spot-checks the link in the Penpot UI before G4 (Handoff); after a typography
  change the drift count flags such a text unless its old attributes still match another typography.

## Migration Plan

Nothing for operators. Rollback: the owner restores the named version in Penpot; the docs PR is reverted.

## Open Questions

Decisions for the owner at the plan gate (G0), each with its recommended default (provisional until he confirms):

- **Q1** Library writes: through `penpot-library-rule` (recommended and the only option kept; hand promotion dropped,
  finding R2).
- **Q2** Dark section frame: Models, fixed by D6 and the spec (recommended; another section needs a plan revision,
  finding R4).
- **Q3** Owner look at the library before the screens (G3): yes (recommended: one short OK saves redrawing twelve
  frames); no (one approval at G4).

## Approval

design: approved library/colors, library/typography, library/icons, library/components, shell/desktop/light, shell/desktop/dark, shell/mobile/light, shell/mobile/dark, screen/models/light, screen/models/dark, screen/providers/light, screen/config/light, screen/settings/light, screen/analytics/light, screen/users/light, screen/setup/light (owner 2026-12-06T20:38Z)

## PR text

Title: `docs(design): Penpot library naming rule and token drift count`

Body:

```markdown
## Description

OpenSpec change `penpot-import`. Adds `product/design-system/penpot.md`: how the console's Penpot library mirrors the
Design OS tokens (colour and typography names derived from `colors.json` and `typography.json`, the list of 35
components, the console's icons, how values are derived) and the read-only drift count that a design session runs to
compare the library with the tokens. Design OS stays the source of the tokens. Adds rows to
`product/design-system/contrast.md` for the text and background pairs the frames use (all meet their minimum). Renames
roadmap row 11 to `penpot-import` and updates the known gap in `product/product-roadmap.md`.

The library and the frames of the current console screens were built in the maintainer's Penpot file and approved by
the owner; they are not part of this repository. No console, Go or test change.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

- `cd web/console && npm ci && npx vitest run src/design-os.test.ts`
- `npx markdownlint-cli2 "**/*.md" "#node_modules"`
- `openspec validate --all --strict`
- Count lines of the final design run: colours, typographies, components and icons `missing=0 extra=0` (`value=0`
  for colours and typographies), unlinked fills, strokes and texts `0` (texts: font attributes that match no library
  typography), twelve frames without duplicates, required instances complete.

## Checklist

- [x] No secrets, credentials, or internal hostnames are included in the diff
- [x] README or CHANGELOG updated if relevant (no CHANGELOG entry: nothing changes for operators)
```
