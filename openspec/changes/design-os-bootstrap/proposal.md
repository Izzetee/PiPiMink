# Proposal: design-os-bootstrap

## Why

The console has eight areas (models, providers, config and benchmarks, analytics, settings, users and auth, plus setup
and login) but no written product or design source: specs cannot cite what they refine, `ux-designer` and
`a11y-reviewer` have only the code to read, and the Penpot library has nothing to be built from. The console was shaped
with Design OS (the theme uses Design OS-style primary/secondary/neutral palettes and the component folders match
section ids), but that export is a git-ignored local folder. Committing the Design OS product files makes them the
reviewed source that `openspec/project.md` and `AGENTS.md` already anticipate, and it is the input for the follow-up
change `penpot-enable`.

## What Changes

- New directory `product/` in the Design OS layout (owner decision D1 on the location):
  - `product-overview.md` (what PiPiMink is, who uses the console, the problems it solves, the main flows);
  - `product-roadmap.md` (one entry per section, current state; no dates);
  - `data-model/data-model.md` (console-facing entities: model, provider, model config, benchmark task, benchmark
    result, routing decision, user, group, routing rule, audit entry, API token, setting);
  - `design-system/colors.json` (`primary`: indigo, `secondary`: amber, `neutral`: slate) and
    `design-system/typography.json` (Inter for headings and body, JetBrains Mono for code), exactly as the theme in
    `web/console/src/app.css`;
  - `shell/spec.md` (app shell, navigation, user menu, theme toggle);
  - `sections/<id>/spec.md` for the sections `model-dashboard`, `provider-management`, `config-and-benchmarks`,
    `analytics`, `settings`, `auth` and `setup` (setup wizard and login), each with purpose, user flows, UI elements,
    states (empty, loading, error, read-only where relevant), the API endpoints it uses and accessibility notes;
    `sections/<id>/types.ts` mirrors the console's existing types (re-export, no duplicate definitions).
- A Vitest test keeps the files in step with the code: every console route maps to a section, every section has a spec,
  and the design tokens match `app.css` and Tailwind's palette.
- `openspec/project.md` and `AGENTS.md` ("Design OS, OpenSpec and Penpot") say that Design OS now lives in `product/`
  and that console changes cite and update its section files. `product-plan/` (the Design OS export) stays git-ignored.
- Follow-up, named only: `penpot-enable` builds the Penpot library page of `PiPiMink Console` from
  `product/design-system/` and the section specs (needs the owner's Penpot session).

## Capabilities

### New Capabilities

- `design-os`: the committed product and design source of the console and how it stays consistent with the code.

### Modified Capabilities

None.

## Impact

- Files: new `product/**` (Markdown, JSON, `types.ts` re-exports), new `web/console/src/design-os.test.ts`,
  `web/console/tsconfig.json` only if the re-exports need an include, `openspec/project.md`, `AGENTS.md`, `CHANGELOG.md`.
- **Guardrail PR** because of `AGENTS.md`: owner merge only.
- Database schema, HTTP API, environment variable names, `providers.json` fields, Docker image: none. The console's look
  and behaviour do not change (no `design-iteration` needed; nothing is redesigned).

## Out of scope

- Any console UI change, new screens, screenshots or Design OS screen-design components (`src/sections/**` of the
  Design OS app).
- The Penpot library (`penpot-enable`) and redesigns (each a `design-iteration`).
- Self-hosting the web fonts the theme loads from a third-party CDN (backlog, a console change).
