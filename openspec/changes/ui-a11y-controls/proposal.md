# Proposal: ui-a11y-controls

Follow-up of `ui-a11y-sections` (merged in #133). It closes the control-level accessibility gaps that the Design OS
files (`product/`) list for `ui-a11y-controls`, plus the console items of the `penpot-import` close-out that are still
open after #133.

## Why

Screen-reader and keyboard users still cannot use large parts of the console's controls. Measured on `main` at
planning time: 50 form controls (text fields, selects, text areas, checkboxes, date and range inputs) have no
programmatic label, and 26 visible `label` elements are tied to no control (4 more name a switch or a picker by `id`),
so a screen reader announces "edit text" without a name. The five tab bars are plain buttons without tab roles or arrow keys. The model table sorts on a
click on a `th` cell and expands a row on a click on the `tr`, so neither can be reached with the keyboard, and no
header says how the table is sorted. Filter, time range and template buttons show their state by colour only. The two
custom selects (settings provider and model, the environment variable of "Add API Key") are lists of buttons without
listbox semantics. Hints and errors next to a field are not read with it; the setup steps show progress by colour and
icon only; the LDAP card dims its text below the contrast minimum; the update and delete buttons of a stored API key
stay invisible while they have keyboard focus; the "Reasoning" column header and the "Add User" button below 640 px
have no name; some fixed widths overflow a 320 px wide viewport.

## What Changes

- **Form labels**: every text field, select, text area, checkbox, date and range control gets a programmatic name: the
  visible label is tied to its field (`htmlFor`/`id` from `useId`), fields without a visible label (search fields, table
  checkboxes, date range, row role selects, the admin key prompts of four pages) get an `aria-label`; a `label` that
  captions no control becomes a plain element. Hints and errors shown for one field are referenced by
  `aria-describedby`; a field whose value was rejected is `aria-invalid`; fields marked with an asterisk are
  `aria-required` and the asterisk is hidden from assistive technology.
- **Tabs**: the five tab bars (Config, Settings, Auth & Users, model detail panel, Analytics latency views) follow the
  WAI-ARIA tabs pattern through one small shared hook: named `tablist`, `tab` with `aria-selected`, roving `tabIndex`,
  `tabpanel` named by its tab, ArrowLeft/ArrowRight (wrapping), Home and End, selection follows focus; the first tab
  takes over when the selected one disappears ("Groups"); the Settings unsaved-changes count is read as text.
- **Sortable headers**: the model table's sortable headers become buttons inside the `th`; the sorted column carries
  `aria-sort` (model and user table).
- **Row keyboard access**: each model row gets a button with the model name (`aria-expanded`, `aria-controls`) that
  expands the row as a click on the row does; a static rule keeps every other click-only element paired with a button.
- **Pressed states**: Models status filter and stat cards, Analytics time range presets and "Custom", Analytics
  routing decision rows and setup provider templates expose `aria-pressed`; the button rows get a group name; the
  pressed Models filter and "Custom" get a check icon so the state is not shown by colour alone; the task form's
  "Status" button becomes a switch. Below 640 px the routing decision detail takes focus when it replaces the list,
  and closing it returns focus to the row.
- **Native selects**: the two custom selects become native `select` elements styled like the console's other selects
  (decision Q2); the in-list search of the settings selects goes, the browser's type-ahead stays.
- **Penpot close-out items still open after #133**: setup step indicators become an ordered list with
  `aria-current="step"` and a "done" text; the setup key field reads its error text; the LDAP "Coming Soon" card loses
  its 75 % opacity; the API key update and delete buttons appear on keyboard focus; the icon-only "Reasoning" header and
  its cells get text; "Add User" keeps its name below 640 px. The secret toggle target size and the icon-button names of
  #133 are closed and stay as they are.
- **Reflow at 320 CSS px** (fixed widths and listed rows only): the three listed data tables (models, score matrix,
  users) already scroll inside their own container and stay so; the benchmark log panel is capped to the viewport; the
  latency and task result name columns, the model configuration list, the judge criteria row, the custom date range
  and the admin key prompt rows of four pages wrap or narrow below 640 px. Whole-page reflow stays a named gap until a
  browser check.
- **Static scan** in `web/console/src/design-os.test.ts`: unlabelled controls and `label` elements without a control,
  icon-only table headers and buttons whose text is hidden at small widths, click-only elements without a button,
  reduced-opacity text and hover-only controls without focus, tables without a scroll container and fixed widths wider
  than a 320 px viewport.
- **Design OS**: `product/shell/spec.md`, the seven section specs, `product-roadmap.md` and
  `design-system/contrast.md` describe the result and list no `ui-a11y-controls` gap (the browser layout check stays a
  gap); `openspec/project.md` replaces the backlog item. `CHANGELOG.md` line.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `console-accessibility`: adds requirements for form control labels, hints, errors and required fields, tab bars,
  sortable headers, keyboard-operable rows, pressed states, routing decision detail focus, native selects, names of
  icon-only headers and responsive buttons, setup progress, opacity and hover-revealed controls, and fixed widths and
  listed rows at 320 CSS px.

## Impact

- Code (`web/console/src/`): new `hooks/useTabs.ts`; `components/analytics/{TimeRangeSelector,LatencySection,RoutingDecisionsList}.tsx`,
  `components/auth/{AuditLogTab,AuthProviderTab,AuthAndUsers,GroupsTab,UsersTab}.tsx`,
  `components/config-and-benchmarks/{ConfigBenchmarks,TaggingPromptsTab,TaskForm,TaskCard}.tsx`,
  `components/model-dashboard/{ModelDashboard,ModelDetailPanel,StatCards,BenchmarkLog}.tsx`,
  `components/provider-management/{ModelConfigTable,ProviderModal}.tsx`,
  `components/settings/{ApiKeyVault,SettingField,Settings}.tsx`,
  `pages/{ConfigPage,LoginPage,ModelsPage,ProvidersPage,SettingsPage,SetupPage}.tsx`. Tests: extended
  `design-os.test.ts`, `ModelDashboard.test.tsx`, `ModelDetailPanel.test.tsx`, `UsersTab.test.tsx`,
  `BenchmarksTab.test.tsx`, `ProviderModal.test.tsx`, `SettingField.test.tsx`, `ApiKeyVault.test.tsx`; new
  `hooks/useTabs.test.tsx`, `components/tab-bars.test.tsx`, `components/analytics/TimeRangeSelector.test.tsx`,
  `components/analytics/RoutingDecisionsList.test.tsx`, `pages/SetupPage.test.tsx`. Docs: `product/` files above, `openspec/project.md` (backlog), `CHANGELOG.md`.
- Database schema: none. HTTP API (Swagger in `docs/`): none. Environment variable names: none. `providers.json`
  fields: none. Docker image: none (same Dockerfile; the embedded console bundle changes). Browser storage: none.
- No new dependency. No guardrail path (`.pi/`, `AGENTS.md`, `.github/`, `openspec/config.yaml`, `docs/agents.md`,
  `.gitignore`).
- Look: native select lists instead of the custom lists (no search field), the LDAP card at full opacity, API key
  buttons visible on focus, a check icon on the pressed Models filter and "Custom", narrower or wrapping rows below
  640 px, focus outlines on the new buttons, the latency tab panel and the decision detail heading.
  Needs the owner's design waiver or Penpot frames first (design.md, "Design approval", decision Q3).
- Size: L (about 30 code files, most of them attribute edits; one new hook). One PR is planned (decision Q1 offers a
  split into two).
- Order: `ui-a11y-sections` is merged but its change directory is not archived on `main`; this delta only adds
  requirements, so the archive order does not matter (tasks.md 1.1).

## Out of scope

- A combobox with search (decision Q2 b), a custom listbox component, a component library, `eslint-plugin-jsx-a11y`,
  axe or screen-reader automation, a browser-based layout test.
- Whole-page reflow at 320 CSS px, text resize to 200 % and zoom to 400 % beyond the listed fixes: a named gap
  (backlog "browser layout check") and the owner's manual pass (Handoff).
- Grid or tree semantics for the model table, a sticky first column, a card layout of the tables below 640 px.
- Visible labels where the design has none (search fields, row selects, the key prompts): they get an accessible name
  only, no new visible text.
- The Groups "Sync Now" button without a handler, the read-only auto-provision switch, the visible setup admin key
  field: unchanged behaviour, not gaps of this change.
- Penpot frames for the result: follow in the change `penpot-sync-a11y`.
