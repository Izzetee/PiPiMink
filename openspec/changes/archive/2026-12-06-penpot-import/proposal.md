# Proposal: penpot-import

## Why

The console has a reviewed Design OS source (`product/`) and accessible tokens (`ui-a11y-tokens`, `ui-a11y-shell`), but
the Penpot file `PiPiMink UI` is empty: every future console change must be designed in Penpot first (`AGENTS.md`), and
today `ux-designer` would have to redraw the shell, the components and the colours from the code each time. The Penpot
MCP connection works (owner session, 2026-12-06), so the roadmap step "penpot-enable" is reduced to the import itself:
a Penpot library that mirrors the Design OS tokens and the current console screens built from it.

## What Changes

- **Penpot library** (built by `ux-designer` on the page `wip/penpot-import`, moved to `library` by the owner): one
  Penpot colour per colour role and theme and per status colour of `product/design-system/colors.json` (64 today), one
  typography per type step and weight of `typography.json` plus one mono typography per step (40 today), a fixed list
  of 35 components (buttons, inputs, switch, badges, cards, navigation items, alerts, sidebar and mobile header, with
  focus, hover, error and disabled variants where the console has them) and one icon component per `lucide-react` icon
  the console imports (80 today). Names follow the tokens (design D3).
- **Console screens** (frames on `wip/penpot-import`, moved to `main` by the owner after his approval): the shell on
  desktop (sidebar) and mobile (open drawer) in light and dark, the main screen of each of the seven sections in the
  light theme and the model dashboard in the dark theme, all from library instances (design D6). Five designer runs
  (tokens, components, shell, sections, final check), each reviewed before the next (design D8).
- **Design OS stays the source of the tokens**: a new `product/design-system/penpot.md` states the naming rule, the
  component list, the icon rule, how values are derived and the read-only drift and unlinked counts that compare the
  Penpot library with `colors.json` and `typography.json` (count lines only, no code). Every later
  `design-iteration` can re-run them.
- **Roadmap**: row 11 of `openspec/project.md` is renamed from `penpot-enable` to `penpot-import`; the known gap in
  `product/product-roadmap.md` names this change.
- **Prerequisite**: the current `.pi/agents/ux-designer.md` forbids changing library assets. The separate guardrail
  change `penpot-library-rule` (owner merge) lets `ux-designer` create library assets when the orchestrator's prompt
  grants them, change or delete only assets marked with the change's slug, and checks a fingerprint of everything
  else after every run. This change waits for its merge.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `design-os`: adds requirements that the Penpot library mirrors the colour and type tokens by name and value, that
  the library components and console frames use only library assets, and that token changes flow from Design OS to
  Penpot, never back.

## Impact

- Repository files: new `product/design-system/penpot.md`; edited `openspec/project.md` (roadmap row 11),
  `product/product-roadmap.md` (known gap) and `product/design-system/contrast.md` (12 rows for pairs the frames use,
  one method sentence, D9). Markdown only.
- Outside the repository: the owner's Penpot file `PiPiMink UI` (page `wip/penpot-import`, its local library). Working
  files and PNG exports stay in the git-ignored `.plans/penpot-import/design/`.
- Console code and tests, `web/console`: none. Go code: none.
- Database schema: none. HTTP API (Swagger in `docs/`): none. Environment variable names: none. `providers.json`
  fields: none. Docker image: none.
- Guardrail paths: none in this change. The prerequisite `penpot-library-rule` edits `.pi/agents/ux-designer.md`,
  `.pi/skills/design-iteration/SKILL.md` and `docs/agents.md` (owner merge, its own PR).
- `CHANGELOG.md`: no entry (nothing changes for operators).

## Out of scope

- Any change to the console's code, look or behaviour; redesigns (each its own `design-iteration`).
- Mobile frames of the sections, empty, loading and error states, dialogs and side panels, the login screen and the
  later setup steps; dark frames beyond the shell and the model dashboard.
- Penpot's native design tokens and token themes, prototypes and interactions, comments.
- A script or CI job that contacts Penpot (only `ux-designer` reaches the Penpot MCP server).
- Self-hosted fonts, `ui-a11y-sections` gaps (the frames show the console as it is; a design must not copy the known
  gaps as intended behaviour, `product/shell/spec.md`).
- The guardrail edits themselves (`penpot-library-rule`).
