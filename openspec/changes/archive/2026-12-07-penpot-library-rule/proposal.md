# Proposal: penpot-library-rule

## Why

`.pi/agents/ux-designer.md` forbids any change to Penpot library assets, so no design session can build or keep the
library that `penpot-import` plans (colours, typographies and components that mirror the Design OS tokens). The plan
review of `penpot-import` also showed that today's checks after a designer run count pages and shapes only: a changed
asset with equal counts goes unseen, and the permission cannot depend on text the designer reads in the worktree. This
guardrail change grants narrow library writes, makes them visible to the orchestrator's checks and keeps the Penpot
server off while other agents run.

## What Changes

- `.pi/agents/ux-designer.md`: a library rule. The designer writes library assets only when the orchestrator's prompt
  carries a `library:` line (slug and the allowed counts of assets marked with that slug). It may create local colours,
  typographies and components (main components on `wip/<slug>`), marks each with the slug, may change or delete assets
  marked with that slug and may change the value or name of earlier marked colours and typographies that the line
  names (token maintenance). Every other library-level action is listed as forbidden. Every run logs
  `assets: connect` and `assets: end` lines with counts and a fingerprint.
- `.pi/skills/design-iteration/SKILL.md`: the `library:` line enters a prompt only from an approved OpenSpec change;
  step 3 gains an assets check (fingerprint equal, counts as allowed, else stop); the owner starts the server before
  and stops it after each designer run, so reviews run with the server off.
- `docs/agents.md`, `## Penpot`: a short subsection on library assets that names the named version and the owner's look
  before approval as the main control; step 6 stops the server after each run.

## Capabilities

### New Capabilities

- `penpot-design-session`: what a design session may change in the Penpot file and what the orchestrator checks after
  each designer run.

### Modified Capabilities

None.

## Impact

- Guardrail paths: `.pi/agents/ux-designer.md`, `.pi/skills/design-iteration/SKILL.md`, `docs/agents.md`. Owner merge
  only, never on a GO line, never in a lead packet.
- Console, Go code, tests, `product/`: none. `CHANGELOG.md`: no entry (nothing changes for operators).
- Database schema: none. HTTP API (Swagger in `docs/`): none. Environment variable names: none. `providers.json`
  fields: none. Docker image: none.
- Blocks: `penpot-import` waits for the owner's merge of this change.

## Out of scope

- The Penpot library and frames themselves (`penpot-import`).
- Penpot native tokens and themes, shared team libraries, other Penpot files, projects or teams.
- Read-only or partial-export modes for the designer: `penpot-import` keeps every run within today's return and export
  rules (design D6).
- Running the MCP server in a container (follow-up named in `docs/agents.md`, "Version pin").
- Any tool for the designer beyond its four Penpot tools.
