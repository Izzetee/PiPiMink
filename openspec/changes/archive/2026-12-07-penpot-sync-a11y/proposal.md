# Proposal: penpot-sync-a11y

## Why

The Penpot library and the twelve console frames of `penpot-import` were drawn from the console before
`ui-a11y-controls` (#139). Console v0.8.1 has tabs, sortable headers, pressed filters with a check icon, native selects,
required markers, field errors, dialogs, an "Admin access required" state and a 320 px layout that the library lacks or
draws wrongly (three components still mirror the removed custom select). Every later console design starts from these
frames, so they must match the code again. The code is the source: a frame that differs from it is a defect, not a
redesign.

## What Changes

- **Penpot library** (built by `ux-designer` on the page `wip/penpot-sync-a11y` under a `library:` grant, moved to
  `library` by the owner after approval): 19 new components marked `penpot-sync-a11y` (tabs, sort headers, a pressed
  filter, native selects, required field and legend, field error, dialog header, the admin access panel, the stored API
  key card with its keyboard-focus state). No new colour, typography or icon. The 35 `penpot-import` components stay
  untouched during the runs; after approval the owner replaces `Input/Select`, `Input/Disabled` and `Input/Error` by
  `Select/Default`, `Select/Disabled` and `Field/Error` and deletes the three (owner answer Q2 = a): 51 components.
- **Console frames**: the twelve existing frames rebuilt to v0.8.1 from library instances (check icon on the pressed
  filter, sort headers, native selects, tabs, the LDAP card at full opacity) plus six new ones: the mobile shell, Models
  and Settings at 320 px, the admin access state, the "Add Provider" dialog with its disabled submit, and the provider
  list with the banner "Failed to add provider" (owner answer Q1 = b). 18 frames in total, moved to `main` by the owner,
  who deletes the twelve old ones.
- **Four designer runs** (library, shell, screens, final check), each reviewed before the next, with exact count lines
  (design D7, D8).
- **Repository docs** (Markdown only): `product/design-system/penpot.md` gets the 51-component list, the replaced
  components and a frame list; `product/design-system/contrast.md` gets two light rows for the admin panel and one row
  per theme for the active navigation icon (design D6);
  `product/product-roadmap.md` updates its known gap about Penpot frames.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `design-os`: the component count of the library becomes 51 (replaced components count as drift), and the frame set
  becomes the 18 frames that `product/design-system/penpot.md` lists.

## Impact

- Repository files: `product/design-system/penpot.md`, `product/design-system/contrast.md` (4 rows: 3 light, 1 dark),
  `product/product-roadmap.md` (known gap). Markdown only. `openspec/project.md`: none (no roadmap row names a Penpot
  sync; `ui-a11y-sections` and `ui-a11y-controls` have no row either).
- Outside the repository: the owner's Penpot file `PiPiMink UI` (page `wip/penpot-sync-a11y`, its local library).
  Working files and PNG exports stay in the git-ignored `.plans/penpot-sync-a11y/design/`.
- Console code and tests (`web/console`): none. Go code: none. Section specs under `product/sections/`: none (no
  behaviour or look changes).
- Database schema: none. HTTP API (Swagger in `docs/`): none. Environment variable names: none. `providers.json`
  fields: none. Docker image: none.
- Guardrail paths: none. The library grant uses the existing rule of `.pi/agents/ux-designer.md` (`penpot-library-rule`,
  merged in #130) and the hosted Penpot flow of `docs/agents.md` (#137).
- `CHANGELOG.md`: no entry (nothing changes for operators).

## Out of scope

- Any change to the console's code, look or behaviour; a red inline field error in the dialog (owner answer Q1, option
  c, would need a console change first).
- Loading and empty states; tablet layouts; dark frames other than the shell and Models; frames of the API Keys tab, the
  model detail panel, the user table, the task form, setup steps 2 and 3, custom date range, run-benchmarks and
  confirmation dialogs; hover states beyond the existing ones; a segment component for the latency views and time range
  presets.
- Browser popups of native selects and date fields, and the browser's dimming of a disabled native select (a named gap,
  design D3); screen-reader-only text (annotated in the handoff, not drawn).
- New colours, typographies or icons; Penpot native tokens; prototypes.
- Changes to the pages `main` and `library` by an agent; the owner moves, swaps and deletes after approval.
- A read-only check run after the owner's clean-up (design D11).
