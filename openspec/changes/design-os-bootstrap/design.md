# Design: design-os-bootstrap

## Context

See proposal.md. The console (`web/console/src/`) has pages `Models`, `Providers`, `Config`, `Settings`, `Analytics`,
`Users`, plus `SetupPage` and `LoginPage` rendered before the router; components live in folders named
`model-dashboard`, `provider-management`, `config-and-benchmarks`, `analytics`, `settings`, `auth`, `shell`, and the
`types/` files use the same names. `app.css` defines `--color-primary-*` (indigo values, comment "Primary (Indigo)"),
`--color-secondary-*` (amber), fonts Inter and JetBrains Mono, and the components use Tailwind's `slate` for neutrals.
`.gitignore` ignores `product-plan/` ("Design-OS Prompts"), the export of a local Design OS workspace. `AGENTS.md` and
`openspec/project.md` say Design OS is not in the repository yet and will become the console's product and design
source in a change of its own.

## Goals / Non-Goals

**Goals:** describe the console as it is, in Design OS's file layout, so that the owner can open the files in a local
Design OS app and the team can cite them; a drift test.

**Non-Goals:** redesign, screenshots, Design OS screen-design components, Penpot.

## Decisions

- **D1 Location `product/` at the repository root** (owner decision Q9; decided 2026-12-05). Design OS keeps its product files in
  `product/` (overview, roadmap, `data-model/`, `design-system/`, `shell/`, `sections/<id>/`), so copying the folder into a
  Design OS workspace and back needs no mapping. Alternative: `design/product/` or `docs/design-os/` (groups design
  material, but breaks the one-to-one copy). The export folder `product-plan/` stays ignored.
- **D2 Section ids = existing folder names** (decided): `model-dashboard`, `provider-management`,
  `config-and-benchmarks`, `analytics`, `settings`, `auth`, plus `setup` for the setup wizard and login. The route map
  in the test: `models → model-dashboard`, `providers → provider-management`, `config → config-and-benchmarks`,
  `settings → settings`, `analytics → analytics`, `users → auth`; setup and login → `setup`.
- **D3 Content source: the current code, reconciled with the owner's export if he provides it** (decided). The planner
  and implementer derive the files from the pages, components, `types/` and API clients; if the owner puts his local
  Design OS export into the git-ignored `.plans/design-os-bootstrap/` before "Start", the implementer reads it as data
  and keeps whatever still matches the code. Code wins on conflict, because the files describe the console as it is.
- **D4 No `types.ts` in `product/`** (decided). The console has six type files (`web/console/src/types/<id>.ts`) and none
  for `setup`, and `tsconfig.json` includes only `src`, so re-exports from `product/` would need a seventh source and a
  cross-directory include to be type-checked at all. Instead each section spec names its type file under `## API`
  (`setup` names none, its types stay inline in the pages), and the drift test checks that every named file exists. One
  definition, nothing unchecked. A Design OS workspace that wants `types.ts` files can generate them from the named
  files when the owner copies the folder.
- **D5 Drift test in Vitest** (decided). `web/console/src/design-os.test.ts` reads `../../product/**` and `app.css` with
  `node:fs`, extracts top-level route paths from `App.tsx` with a regular expression over `path="…"` inside the
  `AppLayout` routes, compares tokens with `node_modules/tailwindcss/theme.css` (`--color-<palette>-<step>`). It runs in
  the existing `Frontend` job; no new tool.
- **D6 Guardrail edit in the same change** (decided). The `AGENTS.md` paragraph must stop saying Design OS is absent;
  doing it here keeps the rule and the files in one review. Consequence: owner merge.

## Risks / Trade-offs

- [The files go stale as the console changes] → the drift test catches routes, sections, headings and tokens; prose
  drift is caught by the rule that a console change updates its section spec (`openspec/project.md`).
- [Design OS changes its layout] → the test asserts our layout, not Design OS's; a later change can move files.
- [Private content from the owner's export] → D3 treats the export as data; only text that describes the public console
  is written, and the public text check runs before the commit.

## Migration Plan

Docs-only plus one test; rollback by revert.

## PR text

Title: `docs(design): add Design OS product files for the console`

Body:

```markdown
## Description

OpenSpec change `design-os-bootstrap`: adds the console's product and design source in Design OS layout under
`product/` (overview, roadmap, data model, design tokens, shell and seven section specs) and a Vitest drift test that
checks routes, sections, required headings and design tokens against the console code and theme. `AGENTS.md` and
`openspec/project.md` now point to `product/`. Next: `penpot-enable` builds the Penpot library from these files.

Guardrail PR (`AGENTS.md`): owner merge only.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

cd web/console && npx tsc --noEmit && npm test (design-os.test.ts); markdownlint.
```

## Review round 1

| Finding | Resolution |
| --- | --- |
| R10 seven re-exports, six type files, re-exports not type-checked | fixed: no `types.ts` in `product/` (D4); scenario "Named type files exist"; task 2.4 |
| R1 reverse route-to-section check unchecked | fixed: the stray-section check derives its allowed sections from the routes in `App.tsx` |
| R2 neutral palette drift unnoticed | fixed: the test derives the console's most-used grey family and compares it with `colors.json` |
| R3-R6 inaccurate descriptions (model-config API, admin key input, groups tab, benchmark cardinality) | fixed in the section specs and the data model |
| A1 tokens only named palettes | fixed: `colors.json` has light and dark roles and status colours, `typography.json` a weight and size scale; the test checks every role and status colour against the Tailwind theme |
| A2 contrast failures unrecorded | fixed: `product/design-system/contrast.md` lists failing and passing pairs |
| A3, A7-A10 keyboard, focus, aria, live-region, reflow and motion gaps | recorded as known gaps in `shell/spec.md` and `model-dashboard/spec.md`; no UI change here |
| A4 non-admin states missing | fixed: every section describes the signed-in non-admin case as it is today |
| A5, A6 role vocabulary and nav order | fixed: role vocabulary stated in the shell and data model, roadmap order follows the sidebar, nav-to-section mapping added |

Backlog: a future `ui-a11y` change fixes the documented gaps in the console itself (focus rings and visible focus,
`aria-current`, names for icon buttons, Escape and focus handling on overlays, keyboard-operable sort headers, live
regions, faint-text and status contrast, reduced motion, reflow, a permission state for non-admin users).
