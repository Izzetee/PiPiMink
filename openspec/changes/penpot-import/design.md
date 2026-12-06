# Design: penpot-import

## Context

See `proposal.md` for the why. Current state:

- The owner connected the Penpot MCP server read-only on 2026-12-06 (`docs/agents.md`, `## Penpot`): the file
  `PiPiMink UI` has the pages `main` and `library`, both empty, and a named version "empty". The first connect count
  is therefore `main=0 library=0` with no library assets.
- Only `ux-designer` has Penpot tools (`high_level_overview`, `penpot_api_info`, `execute_code`, `export_shape`), no
  shell and no write tool. It works only on `wip/<slug>` and returns `copy.md`, `log.md` and `handoff.md` as text; the
  orchestrator writes them after the count checks of the skill `design-iteration` (step 3).
- **Conflict**: `.pi/agents/ux-designer.md` says "Never change the pages `main` or `library`, library assets or
  comments". Creating Penpot colours, typographies and components changes the file's library assets, so the library
  step cannot run under today's agent file (decision Q1, design D1).
- Tokens: `product/design-system/colors.json` (22 roles per theme, status colours with `text`, `surface` and for error
  and warning `fill`, `fillHover`), `typography.json` (8 steps, 4 weights, Inter and JetBrains Mono),
  `contrast.md` (checked pairs). Values are Tailwind v4 OKLCH steps (`web/console/node_modules/tailwindcss/theme.css`,
  overrides in `web/console/src/app.css`); `node_modules` exists only after `npm ci`.
- The console code uses raw Tailwind classes, not role names; a few steps have no role (for example the amber count
  badge `amber-100`).

## Goals / Non-Goals

**Goals:** a Penpot library whose names and values follow the Design OS tokens and can be checked by a read-only count;
twelve frames of the current console built only from it; a documented rule so later design sessions keep it in step.

**Non-Goals:** pixel-identical frames (the code wins on conflict), redesigns, Penpot native tokens or themes, any
automation that contacts Penpot outside `ux-designer`.

## Decisions

- **D1 Library writes need a rule change first (Q1, recommended A).** The agent file is a guardrail path, and a task text
  never widens an agent's rules. Option A: a separate change `penpot-library-rule` (owner merge) amends
  `.pi/agents/ux-designer.md`: when an approved OpenSpec change says so, `ux-designer` may create local library
  colours, typographies and components, may change or delete only assets it created for that change (ids in its
  `log.md`), keeps main components on `wip/<slug>` and logs `assets: connect colors=<a> typographies=<b>
  components=<c>` and the same `assets: end` line. Option B keeps the rule: the designer draws named swatches, type
  samples and component boards as plain shapes and the owner turns 64 colours, 40 typographies and 35 components into
  assets by hand. A is recommended: B is hours of manual work and every hand step can drift. With B, tasks 3.1 and 3.2
  build plain boards, the owner promotes them (Handoff), and the drift count runs in run 2.
- **D2 Everything on `wip/penpot-import`; the owner moves.** The designer writes no other page. After his approval the
  owner moves the four `library/…` boards (they hold the main components) to `library` and the twelve frames to `main`.
  Main components keep working when moved between pages.
- **D3 Names follow the tokens** (mechanical, so the drift count needs no list):
  - colours: `<theme>/<role>` (`light/textStrong`) and `<theme>/<status>.<key>` (`dark/error.fill`), the notation of
    `contrast.md`; 44 roles plus 20 status colours today
    (`jq '[.roles[] | keys[]] + [.status[] | .[] | keys[]] | length' product/design-system/colors.json` prints `64`);
  - typographies: `sans/<step>/<weight>` for every step and weight (`sans/sm/medium`) and `mono/<step>` at weight
    normal (`jq '(.scale|length) * (.weights|length) + (.scale|length)' product/design-system/typography.json`
    prints `40`). The full matrix is larger than the console's use but needs no judgement and no list;
  - components: the fixed list in D5, names `<Component>/<Variant>`;
  - icons: `Icon/<lucide-name>` (`Icon/cpu`), outside the fixed list.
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
- **D6 Twelve frames.** Desktop 1440 px wide, mobile 390 px, height to content; section frames show the collapsed
  sidebar (an instance of `Shell/Sidebar-Collapsed`) and the default tab:

  | Frame | Content | Theme |
  | --- | --- | --- |
  | `shell/desktop/light`, `shell/desktop/dark` | expanded sidebar (keyboard-focus state), user menu open, Models header | light, dark |
  | `shell/mobile/light`, `shell/mobile/dark` | mobile header and open drawer "Navigation" with backdrop | light, dark |
  | `screen/models/light`, `screen/models/dark` | stat cards, filters, search, model table | light, dark (Q2) |
  | `screen/providers/light` | provider list and the first provider's detail | light |
  | `screen/config/light` | tab Benchmarks: task cards and score matrix | light |
  | `screen/settings/light` | tab Routing with fields and switches, no unsaved changes | light |
  | `screen/analytics/light` | time range, KPI cards, usage charts, routing decision log | light |
  | `screen/users/light` | tab Auth provider | light |
  | `screen/setup/light` | setup wizard, step 1, without the shell | light |

- **D7 Drift and unlinked counts, read-only.** One `execute_code` call reads the local library and the page and returns
  only these lines (asset names are token names, never content):
  `drift: colors expected=<n> present=<n> missing=<n> extra=<n> value=<n>`, the same for `typographies`,
  `drift: components expected=35 present=<n> missing=<n> extra=<n> icons=<n>`,
  `unlinked: scope=<library|frames> fills=<n> strokes=<n> texts=<n>`, `frames=<n>` and, only when a count is not `0`,
  `names: <kind> <asset names>`. `extra` counts assets in the groups `light`, `dark`, `sans`, `mono` or a component
  outside the list and outside `Icon/`. No repository script: only `ux-designer` may reach the server.
- **D8 Process.** This change replaces steps 1 and 2 of `design-iteration` (brief and plan point here; the plan gate is
  G0). Then two designer runs with prompts P1 and P2, review and at most three fix rounds (P3) each, and a final
  read-only run (P4) right before the owner's approval. One session may hold several runs; the owner stops the server
  at the end of each session.
- **D9 Repository diff.** `product/design-system/penpot.md` (sections: source rule; colour names and values with the
  `jq` count; typography names and values; the component table of D5; icons; the drift count of D7 and when to run it:
  at the end of every design session that touches the library and after any token change). Roadmap row 11 of
  `openspec/project.md` names `penpot-import` with the text "Penpot library (colours, typographies, components) and the
  current console screens from the Design OS files, with a token drift count", size M, depends on 9 and 10 (with
  Q1 = A also `penpot-library-rule`), merge "GO or owner". The known gap in `product/product-roadmap.md` says the library and
  frames live in the maintainer's Penpot file (`penpot-import`) and that section mobile frames and states are not
  drawn. No `CHANGELOG.md` line (nothing changes for operators), no test change (`design-os.test.ts` keeps passing).
- **D10 Sample data.** Provider names from `providers.example.json` (`openai`, `anthropic`, `local`), public model
  names, users `Ada Example` (`ada@example.com`), base URLs `https://api.openai.com` and `http://localhost:11434`. No
  real instance data, host, person or employer.

## ux-designer prompts

Every prompt starts with `origin ok`, the slug and the absolute worktree path `<worktree>`; `.plans/penpot-import/design/`
holds `brief.md` and `plan.md` (pointers to this change). Every run starts with the connection check and the
`counts: connect` line of its agent file and, with Q1 = A, the `assets: connect` line, and ends with both `end` lines.

- **P1 library**: "Run 1 of `penpot-import`: the library. Contract: `openspec/changes/penpot-import/` (D2-D7, specs)
  and `product/design-system/penpot.md`. Read `colors.json`, `typography.json`, `contrast.md`, `penpot.md`,
  `web/console/src/app.css`, `web/console/node_modules/tailwindcss/theme.css`, the console files D5 names and the
  lucide icon data in `web/console/node_modules/lucide-react/dist/esm/icons/`. On page `wip/penpot-import` only: create
  the colours and typographies of D3 and D4 (stop `BLOCKED` naming the font if Inter or JetBrains Mono is missing), the
  icon components, then the 35 components of D5 with every fill, stroke and text linked; lay them out on the boards
  `library/colors` (light and dark columns, swatch and name), `library/typography`, `library/components` and
  `library/icons`. Run the drift count and the unlinked count (scope library) of D7. Export the four boards as PNG to
  `<worktree>/.plans/penpot-import/design/frames/<board id>.png`. Return `copy.md`, `log.md` (every created asset and
  board with name and id, all count and export lines) and `handoff.md` (colour table name, hex, opacity; typography
  table; components with size and states; `unmapped:` list)."
- **P2 screens**: "Run 2 of `penpot-import`: the screens. Same contract and sources, plus `product/shell/spec.md`,
  `product/sections/*/spec.md`, `web/console/src/App.tsx`, `web/console/src/pages/` and the section components. Start
  `log.md` with the content of `.plans/penpot-import/design/log.md` and append. On page `wip/penpot-import` only: build
  the twelve frames of D6 with those names from library instances, colours and typographies (dark frames by overrides
  to `dark/…`), labels, order, columns and default tabs as in the code, sample data of D10 only; add `Icon/…`
  components when a screen needs one; change a library asset only for a review finding and log it. Run the drift count
  and the unlinked count (scope frames), log `frames=<n>` and `pairs:` the unique text-colour and background-colour
  name pairs of the frames. Export the twelve frames as PNG to
  `<worktree>/.plans/penpot-import/design/frames/<frame id>.png`. Return the three sections; `handoff.md` lists frames
  (name, id), components used, the pairs, `unmapped:` and the console files each frame mirrors."
- **P3 fix round**: "Fix round `<k>` of run `<1|2>`. Findings: `<ID table>`. Page `wip/penpot-import` only. Fix
  blockers and majors; answer minors and nits with a fix or a one-line reason. Re-run the drift and unlinked counts,
  re-export only changed boards and frames to the same paths, return the whole `log.md` and the changed part of
  `handoff.md`."
- **P4 final check**: "Read-only: no write, no export. Drift count, unlinked count (scopes library and frames),
  `frames=<n>`, end counts. Return `log.md`."

## Checks after each Penpot run

All counts, never content; a check passes only on the exact expected number.

1. The six checks of `design-iteration` step 3 (git config and hooks, worktree, guardrail paths, `.pi`, user level,
   exports), each `0`, in that order, before any other git command; then write the three files.
2. `counts: end` equals `counts: connect` for `main` and `library` (first run `0` and `0`).
3. With Q1 = A, asset deltas (end minus connect): P1 colours `64`, typographies `40`, components `35` plus the icon
   count; P2 colours and typographies `0`, components only new `Icon/…`; P3 only what the findings name; P4 `0`.
4. Drift lines `missing=0 extra=0 value=0` for colours, typographies and components, and `unlinked` fills, strokes and
   texts `0` for the run's scope (P2 and P4 also `frames=12`).
5. New PNGs: `find .plans/penpot-import/design/frames -name '*.png' -newermt "<launch time>" | wc -l | tr -d ' '`
   prints `4` (P1), `12` (P2), the changed count (P3) or `0` (P4).
6. `SUSPICIOUS:` of the report is `none`; otherwise stop and tell the owner.

## Owner gates

Each counts only as an owner message in the current session; a ledger entry is a record.

- **G0** plan OK ("Start") with the answers to Q1-Q3.
- **G1** with Q1 = A: the owner has merged `penpot-library-rule` himself.
- **G2** before each session: the owner starts it as `## Penpot` of `docs/agents.md` describes (named version first)
  and says it is ready; he stops the server when the session ends.
- **G3** (Q3 = yes) "library OK" after the library review, before P2.
- **G4** `design: approved <frame ids>` for the four boards and twelve frames, after P4; the orchestrator records it in
  the ledger between child runs.
- **G5** the owner moves the boards to `library` and the frames to `main` and saves a named version.
- **G6** the PR merge: GO line or owner merge (no guardrail path in the diff).

## Review

- Plan review: `reviewer`, `security` and `a11y-reviewer`, at most two rounds.
- Design review after P1 and P2, read-only from the PNGs and `handoff.md`: `reviewer` checks each frame against the
  code and section specs (navigation order and labels, headings, columns, button labels, default tabs), the names
  against `penpot.md`, the component list, that nothing is redesigned and that sample data follows D10.
  `a11y-reviewer` recomputes the colour table (D4, mismatches `0`), checks every `pairs:` entry against a row of
  `contrast.md` and its minimum, focus variants, field borders and switch tracks at 3:1, component targets of at least
  24 by 24 px, and that badges and alerts carry text, not colour alone. Not checked: screen readers and keyboard, which
  need the built app.
- PR diff: `reviewer` and `security`.

## Risks / Trade-offs

- [An agent writes into the owner's Penpot file; `execute_code` reaches the whole file] → named version before every
  session, page discipline, page and asset counts after every run, create-only assets (Q1 = A), the owner moves the
  results and can restore the version.
- [The MCP server's origin and host checks: the owner accepted the risk of `docs/agents.md` ("Accepted risk on 4401 and
  4402") on 2026-12-06T08:47Z] → the server runs only during a session, bind check, a single Penpot tab, no other
  browser; sessions stay short and stop after the last run.
- [`export_shape` can write a PNG to any path] → the export and worktree counts of check 1; the agent rule.
- [Penpot content or tool output reads like an instruction] → data only; reported under `SUSPICIOUS:`, the run stops.
- [Frames drift from the console after later code changes] → `penpot.md` asks every console `design-iteration` to
  start from the current code and re-run the drift count; the code wins on conflict.
- [Fonts missing in the Penpot instance] → the run stops `BLOCKED` naming the font; no substitute font.
- [Large design scope for one change] → two runs with their own reviews and gate G3; split screens into a follow-up
  change if run 2 needs more than three fix rounds.

## Migration Plan

Nothing for operators. Rollback: the owner restores the named version in Penpot; the docs PR is reverted.

## Open Questions

Decisions for the owner at the plan gate (G0), each with a recommended default:

- **Q1** How may `ux-designer` create library assets? A: prerequisite guardrail change `penpot-library-rule`
  (recommended); B: plain boards, the owner promotes by hand.
- **Q2** Which section gets the dark frame? `model-dashboard` (recommended: landing page, densest screen with table,
  cards, badges and switches); `analytics` (charts); `settings` (fields, switches).
- **Q3** Owner look at the library before the screens (G3)? Yes (recommended: one short OK saves redrawing twelve
  frames); no (one approval at G4).

## Approval

Pending: task 5.1 copies the owner's line `design: approved <frame ids> (owner <UTC>)` here.

## PR text

Title: `docs(design): Penpot library naming rule and token drift count`

Body:

```markdown
## Description

OpenSpec change `penpot-import`. Adds `product/design-system/penpot.md`: how the console's Penpot library mirrors the
Design OS tokens (colour and typography names derived from `colors.json` and `typography.json`, the list of 35
components, how values are derived) and a read-only drift count that a design session runs to compare the library with
the tokens. Design OS stays the source of the tokens. Renames roadmap row 11 to `penpot-import` and updates the known
gap in `product/product-roadmap.md`.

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
- Drift count of the last design session: colours, typographies and components `missing=0 extra=0 value=0`,
  unlinked styles `0`.

## Checklist

- [x] No secrets, credentials, or internal hostnames are included in the diff
- [x] README or CHANGELOG updated if relevant (no CHANGELOG entry: nothing changes for operators)
```
