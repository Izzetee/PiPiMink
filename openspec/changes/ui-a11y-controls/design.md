# Design: ui-a11y-controls

## Context

See proposal.md (Why). Facts from the code at planning time (`main` at `7da47bf`, after `ui-a11y-sections`):

- **Labels**: a TypeScript-AST count over `web/console/src/**/*.tsx` finds 57 `input` (not hidden), `select` and
  `textarea` elements; 50 have no `aria-label`, `aria-labelledby`, wrapping `label` or `label htmlFor`. The pattern is
  a sibling `<label>` without `htmlFor` above the field; 30 `label` elements have neither `htmlFor` nor a wrapped
  control (26 tie to nothing, 4 carry an `id` that names a switch or the picker). Five fields are already
  tied (`useId` and `htmlFor`). Hints and errors are plain `p` elements next to the field; the asterisk of required
  fields is text inside the label.
- **Tabs**: five tab bars render plain `button` elements and switch content with `useState`: `ConfigBenchmarks`
  (2 tabs), `Settings` (7), `AuthAndUsers` (3 or 4, "Groups" only with an external provider), `ModelDetailPanel` (2),
  `LatencySection` (3 views). Only the selected panel is rendered.
- **Model table** (`ModelDashboard.tsx`): sortable headers are `th` cells with `onClick` (no button, no `aria-sort`);
  a row expands on a click on its `tr` (`onClick`), and the row contains only the select checkbox and the enable switch
  as controls (both stop propagation). The "Reasoning" header holds only a `Brain` icon; the cell shows the icon alone.
  The house pattern for clickable rows already exists in `ModelConfigTable.tsx`: a row button without its own handler
  whose click bubbles to the row. The user table (`UsersTab.tsx`) has sort buttons inside its `th` but no `aria-sort`.
- **Toggle-like buttons** without state: Models status filter ("All", "Enabled", "Disabled") and `StatCards`,
  `TimeRangeSelector` presets and "Custom", `RoutingDecisionsList` rows, setup provider templates, the `TaskForm`
  "Status" button. `ProviderList` and the `ModelConfigTable` row button already use `aria-pressed` for a selection.
- **Custom selects**: `SearchableSelect` in `SettingField.tsx` (provider and model settings; a button, a popup of
  buttons and, above four options, a search field) and the environment variable picker of `AddKeyModal` in
  `ApiKeyVault.tsx` (a button and a popup of buttons, with its own Escape handling). Ten native selects elsewhere use
  the field classes `border border-slate-500 dark:border-slate-400 ...`.
- **`penpot-import` close-out items** (state after #133): Models filter pressed state, open; LDAP card opacity
  (`opacity-75` on the card of `AuthProviderTab.tsx`), open; secret toggle target size, closed (the scan of #133
  measures 24 px); setup step indicator (coloured pills, no list or current step), open; input error text (setup errors
  are `role="alert"` but not tied to the field), open; icon-button names, closed for buttons by #133, open for the
  "Reasoning" header and for "Add User", whose text is `hidden sm:inline`. Found while counting: the update and delete
  buttons of a stored API key sit in `opacity-0 group-hover:opacity-100`, so they are invisible while focused.
- **Reflow**: the three tables that `product/` lists (models, score matrix, users) and the latency percentiles table
  sit in `overflow-x-auto` containers; the user table is hidden below `sm` in favour of cards. Fixed widths that likely
  overflow at 320 px (estimated from classes): `BenchmarkLog` `w-80` at `right-4`; `w-48 shrink-0` name columns in
  `LatencySection` and `TaskCard`; the `w-48 shrink-0` list beside the form in `ModelConfigTable`; the `w-40` name field
  beside a `flex-1` field in the `TaskForm` criteria row; the custom date row of `TimeRangeSelector` (two date fields,
  "to" and "Apply" without wrap); the admin key prompt rows of `ConfigPage`, `ModelsPage`, `ProvidersPage` and
  `SettingsPage` (`flex gap-2`: field, "Save" and "Skip" without wrap inside nested margins). Whole pages were not
  measured in a browser.
- **Tests**: `design-os.test.ts` parses every `.tsx` file with the TypeScript compiler API (`allOpeningElements`,
  `attrOf`, `attrText`, `iconsOf`, `classSizes`) and runs fixtures; Vitest, Testing Library and `user-event` are dev
  dependencies; jsdom has no layout and no media queries.
- `openspec/changes/ui-a11y-sections/` is not archived on `main`; its requirements are not yet in
  `openspec/specs/console-accessibility/spec.md`.

## Design approval

This change alters the look of `web/console` (native select lists, LDAP card opacity, API key buttons on focus, layout
below 640 px, focus outlines). The owner waived the design gate for it (decision Q3 a, 2026-12-07T07:43Z, as for
`ui-a11y`, `ui-a11y-tokens`, `ui-a11y-shell` and `ui-a11y-sections`): the owner waives the `design-iteration` for
exactly the visible changes below; the Penpot frames that show the result follow in the change `penpot-sync-a11y`.
Without the owner's waiver or approved frames this change needs a `design-iteration` first. The owner's line, once
given, is copied here.

Visible changes, nothing else (no new component style, spacing scale, typography or token):

- the provider and model selects of the settings and the environment variable select of "Add API Key" are native
  selects with the field classes of the console's other selects: closed they show the value and the browser's arrow,
  open they show the browser's list; the search field of the custom list goes; the option of the environment variable
  reads "OPENAI_API_KEY (openai)";
- the LDAP "Coming Soon" card is drawn at full opacity (the amber "Coming Soon" badge and the disabled fields stay);
- the update and delete buttons of a stored API key also appear while keyboard focus is inside the card;
- below 640 px: the latency and task result name columns are 96 px wide (192 px from 640 px), the model configuration
  list stacks above its form, the judge criteria name field is 112 px wide, the custom date row and the admin key
  prompt rows wrap, the benchmark log panel is at most the viewport width less 2 rem;
- a check icon on the pressed Models status filter button and, in place of the calendar icon, on the pressed "Custom"
  button of the Analytics time range (the stat cards keep their active dot);
- the focus outline of `ui-a11y-tokens` on the new sort header buttons, model name buttons, the latency tab panel and
  the routing decision detail heading (when focus moves there below 640 px).

Text for screen readers only (`sr-only`, `aria-*`) is not visible and needs no frame.

## Goals / Non-Goals

**Goals:** the requirements of `specs/console-accessibility/spec.md`, the Design OS files describing the result, and
static and behaviour tests that keep it from regressing.

**Non-Goals:** visible labels where the design has none, a searchable combobox, grid semantics for the tables, a
WCAG 2.2 AA conformance claim, layout tests in a browser.

## Decisions

- **D1 One change** (decision Q1, decided 2026-12-07, owner: a). About 30 code files, most of them attribute edits that the static
  scan checks; one new hook of about 40 lines; the custom selects shrink. This is the size of `ui-a11y-sections`, which
  went through one review. The task groups 2 to 5 and 6 to 8 of tasks.md are the split point if the owner prefers two
  PRs (Q1 b).
- **D2 Names of form controls**. `useId` per component, as in the five fields already tied.

  | Name source | Controls |
  | --- | --- |
  | visible label, `htmlFor`/`id` | `ProviderModal` Type, Base URL, API Key Environment Variable, Timeout, Rate Limit (seconds); `ModelConfigTable` Model Name, Type Override, Base URL, Chat Path, API Key Env; `TaskForm` Task Name, Category, Prompt, Scoring Method, Judge Strictness (1–5), Expected Answer; `TaggingPromptsTab` Model; `AddLocalUserDialog` Email, Role; `AddKeyModal` Environment Variable, API Key Value; `SettingField` text, number, secret and both selects (the switch keeps `aria-labelledby`); `AuthProviderTab` OAuth and LDAP edit fields; `LoginPage` Admin API Key; `SetupPage` provider key |
  | `aria-labelledby` visible text | `TaggingPromptsTab` prompt text areas (their heading); `SetupPage` admin key (the step heading "Set an admin API key"); `TaskForm` "Status" switch (its caption, D7); `TaskForm` criteria rows as a `role="group"` named by "Judge Criteria" |
  | `aria-label` | `ModelDashboard` "Search models or providers", "Select all models", "Select {model}"; `UsersTab` "Search users", "Filter by role", "Filter by source", "Role of {name}"; `GroupsTab` "Role of {group}", "Rule type", "Rule values", "Rule description"; `AuditLogTab` "Filter by action"; `TimeRangeSelector` "Start date", "End date"; `TaskForm` "Criterion {n} name", "Criterion {n} description"; key prompts of `ConfigPage`, `ModelsPage`, `ProvidersPage`, `SettingsPage` "Admin API key" |

  A caption that names no control becomes a `p` with the same classes (`EditKeyModal` "Current Value"); captions
  referenced by `aria-labelledby` keep their `label` element with an `id`. Search fields without a visible label get no
  new visible text (Out of scope).
- **D3 Descriptions, errors, required**. `aria-describedby` on: `ProviderModal` API key hint; `ModelConfigTable` Chat
  Path hint; `SettingField` description (every field type, the switch included); `TaskForm` scoring method description
  and strictness hint; `TaggingPromptsTab` prompt descriptions; `SetupPage` admin key and provider key error texts
  (only while shown). `aria-invalid` only on the setup admin key field while its save error shows (the provider error
  may come from the network, not the key). `aria-required="true"` on the fields with an asterisk (`ProviderModal` Name
  and Base URL, `ModelConfigTable` Model Name, required settings), and `aria-hidden="true"` on the asterisk; native
  `required` is not added, so the browser's submit validation does not change behaviour.
- **D4 Tabs hook** (`hooks/useTabs.ts`, new). `useTabs(ids, selected, onSelect, label)` returns `current` (`selected`
  while it is in `ids`, else the first id), `listProps` (`role="tablist"`, `aria-label`, one `onKeyDown`), `tabProps(id)`
  (`role="tab"`, `id`, `aria-selected`, `tabIndex` 0 for the current tab and -1 for the others, `aria-controls` on the
  current tab only because only its panel exists, `onClick`) and `panelProps` (`role="tabpanel"`, `id`,
  `aria-labelledby` of the current tab). Tab and panel `id`s are prefixed with one `useId()` per hook call, so a tab id
  such as "overview" cannot collide with another `id` of the page. Components render their panel content by `current`,
  so when "Groups" of `AuthAndUsers` disappears while selected, "Auth Provider" becomes selected with its panel and the
  tab list keeps one Tab stop. Automatic activation: an arrow key, Home or End calls `onSelect` and focuses the new tab
  by its `id`; every panel renders synchronously from data already loaded, so selection may follow focus. Only the
  latency views panel adds `tabIndex={0}` (it holds no focusable element, as in the WAI-ARIA example); the other panels
  hold controls and get no extra Tab stop. In `Settings` the unsaved-changes count badge gets `aria-hidden="true"` and
  a sibling `<span className="sr-only"> (2 unsaved changes)</span>` ("1 unsaved change" for one), so the tab reads
  "Routing (2 unsaved changes)" instead of "Routing2". Names: "Config sections", "Settings categories", "Auth & Users
  sections", "Model details", "Latency views". Alternatives: manual activation (an extra Enter for every tab, no benefit
  without loading delays); a `Tabs` component (would restyle five different bars).
- **D5 Sort headers**. `renderSortHeader` puts a `button type="button"` inside the `th` (text and icon classes move to
  the button, the `th` keeps padding); the `th` gets `aria-sort` only while it is the sorted column (`ascending` /
  `descending`), as in the WAI-ARIA sortable table example; the chevron and `UsersTab`'s `ArrowUpDown` get
  `aria-hidden`. No visible change.
- **D6 Row button**. The model name cell holds `button type="button"` without its own handler (the click bubbles to
  the `tr`, house pattern of `ModelConfigTable`), `aria-expanded`, and `aria-controls` pointing to the detail row,
  which `ModelDetailPanel` renders with an `id` passed in. The row keeps its pointer click. A static rule (D12 R4)
  requires a button for every other click-only element.
- **D7 Pressed states**. `aria-pressed` on the buttons listed in the spec; `role="group"` with `aria-label` "Status
  filter", "Time range" and "Provider template" on their containers. A mark that is not colour alone (WCAG 1.4.1,
  1.4.11): the pressed Models filter button shows a `Check` icon (`aria-hidden`, lucide, already used) before its text,
  the pressed "Custom" button shows `Check` in place of its `Calendar` icon, and the stat cards keep the dot they show
  only on the active card; the active borders alone are 1.21:1 and 1.62:1 apart. Presets (filled `bg-indigo-600`),
  setup templates (`border-indigo-500`) and decision rows (left bar) already differ by more than colour. The
  `TaskForm` "Status" button becomes `role="switch"` with `aria-checked`, named by its caption "Status"
  (`aria-labelledby`) like the console's other enable switches; its visible "Enabled"/"Disabled" text is the state, so
  the name does not change with it. Routing decision rows follow `ProviderList` (`aria-pressed` for the selected row).
  Below 640 px choosing a row hides the list (`hidden sm:block`), so `RoutingDecisionsList` then focuses the "Decision
  Detail" heading (`tabIndex={-1}`); the breakpoint is read with `window.matchMedia('(min-width: 640px)')` as
  `AppShell` does. "Close detail" returns focus to the row of the closed decision (a ref per row id) at every width.
- **D8 Native selects** (decision Q2, decided 2026-12-07, owner: a). `SearchableSelect` is replaced by a native `select` with the
  field classes of the console's other selects, a first `option value=""` that is `disabled` and shows the placeholder,
  and `value` set to `""` when the stored value is not among the options (the custom select showed its placeholder
  then too). The model select is `disabled` without a provider value. `AddKeyModal` gets a native `select` with
  `data-autofocus` and the options "{variable} ({provider})"; its dropdown state, trigger ref and Escape wrapper go.
  Alternatives: an ARIA 1.2 combobox with a filter field and a listbox (keeps the search; about 150 new lines, a keyboard
  model of its own and tests; Q2 b); a select-only combobox keeping the button look (no search either; Q2 c).
- **D9 Setup**. The step pills become `ol` (`aria-label="Setup progress"`) and `li`; the current step carries
  `aria-current="step"`; a completed step adds `<span className="sr-only"> (done)</span>` next to its check icon,
  which gets `aria-hidden`. Template buttons per D7, errors per D3.
- **D10 Other close-out items**. LDAP card: `opacity-75` removed; "Coming Soon" stays shown by the badge and the
  disabled fields. API key card buttons: `focus-within:opacity-100` next to `group-hover:opacity-100`. "Reasoning":
  the header gets `<span className="sr-only">Reasoning</span>` beside the `aria-hidden` icon; a cell with the icon adds
  `<span className="sr-only">Yes</span>`. "Add User": `aria-label="Add User"`.
- **D11 Reflow fixes** (estimated from classes; the requirement claims only these and the static rules):
  `BenchmarkLog` panel `max-w-[calc(100vw-2rem)]`; `LatencySection` and `TaskCard` name columns `w-24 sm:w-48`;
  `ModelConfigTable` split `flex-col sm:flex-row`, list `w-full sm:w-48` with a bottom border below `sm`; `TaskForm`
  criterion name `w-28 sm:w-40` and description `min-w-0`; `TimeRangeSelector` custom row `flex-wrap`; the admin key
  prompt row of `ConfigPage`, `ModelsPage`, `ProvidersPage` and `SettingsPage` `flex flex-wrap gap-2`, so "Save" and
  "Skip" move below the field when it does not fit. Tables keep their own scroll containers (1.4.10 exempts content
  that needs two dimensions). Whole-page reflow at 320 px and 200 % text are not claimed: jsdom has no layout, so they
  stay a known gap (`product/shell/spec.md`, roadmap, backlog "browser layout check") for the owner's manual pass.
- **D12 Static scan** in `design-os.test.ts`, as rules of `scanSource`, each with the fixtures of the spec:
  - R1 controls: `input` (not `type="hidden"`), `select` and `textarea` need `aria-label`, `aria-labelledby`, a `label`
    ancestor, or an `id` whose expression text equals the `htmlFor` expression text of a `label` in the same file;
    `placeholder` and `title` do not count.
  - R2 labels: a `label` needs an `htmlFor` that equals a control's `id` in the file, a wrapped control, or an `id`
    whose expression text occurs in an `aria-labelledby` of the file.
  - R3 names: a `th` whose content is only icons fails like an unnamed icon button; in `iconsOf`, a lowercase element
    whose class strings hold an unprefixed `hidden` counts as no content, so a button whose text is hidden below a
    breakpoint is icon-only there.
  - R4 click-only: an element other than `button`, `a`, `input`, `select`, `textarea`, `label` and `summary` with
    `onClick` passes when the handler only calls `stopPropagation()`, when its class has `inset-0` (backdrop), or when
    its subtree or its parent's subtree holds a `button` without `onClick` or with an `onClick` whose text contains the
    element's handler call (`onExpand`, `setEditingKey(apiKey)`).
  - R5 opacity: an unprefixed `opacity-N` with 0 < N < 100 on a lowercase element fails (icons and `disabled:`,
    `hover:` and other variants are exempt); an element with `opacity-0` and `group-hover:opacity-100` that contains a
    control needs `focus-within:opacity-100` or `group-focus-within:opacity-100`.
  - R6 tables: a `table` needs an ancestor in the same file with `overflow-x-auto` or `overflow-auto`.
  - R7 widths: an unprefixed `w-`, `min-w-` or `size-` above 288 px (320 px less 2 rem), arbitrary `px` and `rem`
    values (`w-[400px]`, `min-w-[20rem]`) included, fails unless the class string has a `max-w-` class.

  Before the fixes the scan names the 50 controls, the untied `label` elements, the "Reasoning" header, "Add User", the model row and the
  five sort `th` cells, the LDAP card, the API key button group and the benchmark log. Rules read JSX and classes only;
  props spread into an element (`{...tabProps(id)}`) are not seen, so tabs are covered by behaviour tests.
- **D13 Tests** (Testing Library and `user-event`): `hooks/useTabs.test.tsx` (a small test component, removed
  selected tab); one table-driven `components/tab-bars.test.tsx` for the five bars (plus the removed "Groups" tab and
  the Settings unsaved-changes name); extended `ModelDashboard.test.tsx` (names, sort, row button, filter and stat card
  state and marks, Reasoning), `ModelDetailPanel.test.tsx` (panel `id`), `UsersTab.test.tsx` (names, `aria-sort`, Add
  User), `BenchmarksTab.test.tsx` (task form labels, Status switch), `ProviderModal.test.tsx` (labels, hint,
  required), `SettingField.test.tsx` (selects, description), `ApiKeyVault.test.tsx` (the existing picker test rewritten
  for the native select, focus return after Escape); new `TimeRangeSelector.test.tsx` (date fields by label text),
  `RoutingDecisionsList.test.tsx` (`matchMedia` stubbed as in `AppShell.test.tsx`) and `pages/SetupPage.test.tsx`
  (mocked `@/api`). jsdom has no native select popup: the consumed-Escape case stays covered by `useDialog.test.tsx`
  ("Escape handled inside", `ui-a11y-sections`) and by the owner's browser check (Handoff). No new dependency.
- **D14 Design OS in the same change** (project rule). `product/shell/spec.md` Accessibility: tabs, forms, tables,
  pressed states, selects, reflow; no `ui-a11y-controls` gap, but the remaining gap "whole-page reflow at 320 px and
  200 % text are not checked in a browser". Section specs: the Accessibility lines of all seven sections; `settings`
  UI elements say native selects without search; `setup` step indicators. `product-roadmap.md` and
  `design-system/contrast.md` "Known gaps" replace the item with that browser layout check; `openspec/project.md`
  backlog replaces `ui-a11y-controls` with "browser layout check (reflow at 320 px, 200 % text)".

## Owner decisions (plan gate)

- **Q1 Scope**: (a) one change and one PR as planned (decided 2026-12-07 (owner, a)); (b) two changes: this one keeps the task groups 2
  to 5 of tasks.md (labels, descriptions, native selects, pressed states, setup and the close-out items; scan rules R1
  to R3 and R5), a follow-up `ui-a11y-widgets` takes the groups 6 to 8 (tabs, sort headers, row keyboard, reflow;
  rules R4, R6 and R7).
- **Q2 Custom selects**: (a) native `select` for the settings provider and model selects and the environment variable
  picker; the in-list search goes, type-ahead stays (recommended: least code, the browser's keyboard and screen-reader
  support, same look as the other ten selects); (b) an ARIA combobox with a filter field and a listbox that keeps the
  search (larger, a keyboard model of its own); (c) a select-only combobox that keeps the button look, no search.
- **Q3 Design gate**: (a) waiver as for `ui-a11y`, limited to the visible changes under "Design approval", Penpot
  frames follow in `penpot-sync-a11y` (recommended); (b) Penpot frames for the native selects and the LDAP card first
  (`design-iteration`), the rest waived; (c) a full `design-iteration` for every visible change.

## Risks / Trade-offs

- [Long model lists lose the search of the custom select] → type-ahead of the native select; decision Q2.
- [Escape on an open native select inside "Add API Key" may close the dialog in a browser that passes the key to the
  page] → the `useDialog` contract of `ui-a11y-sections` (an element that handles Escape keeps the dialog open) then
  relies on the browser consuming Escape in its open list, which jsdom cannot show. If a browser passes it on, the
  dialog unmounts and the chosen variable and the typed key value are lost. The owner's browser check before the GO
  (Handoff: Chrome, Firefox, Safari, filled form, open list, Escape, then focus return to the opening button) decides; a
  failure blocks the GO and returns to decision Q2 (b or c).
- [The decision detail focus depends on the breakpoint] → `matchMedia` as in `AppShell`, stubbed in the test; closing
  returns focus to the row at every width.
- [Automatic tab activation re-renders the panel on every arrow key] → panels render from loaded data; the Settings
  pending changes live in the page, not in the panel.
- [Static rules read JSX and classes only] → behaviour tests cover tabs, sorting, rows, pressed states and selects;
  R4 and R5 match handler and class text, so an unusual pattern needs a fixture.
- [Reflow fixes are estimated from classes] → the requirement claims only the static rules and the listed rows;
  whole-page reflow at 320 px and 200 % text stay a named gap for the owner's manual pass.
- [`penpot-import` frames show the custom selects and the dimmed LDAP card] → `penpot-sync-a11y`.
- [`ui-a11y-sections` is not archived] → this delta only adds requirements with new names; tasks.md 1.1 archives it
  first when it is still open.

## Migration Plan

Console only; nothing to configure, no data change, no browser storage change. Rollback: revert the PR.

## PR text

Title: `fix(console): form labels, tabs, sort headers, pressed states and native selects`

Body:

```markdown
## Description

OpenSpec change `ui-a11y-controls`: the control-level accessibility gaps of the console after `ui-a11y-sections`.

- Every form control has a programmatic label; hints and errors are read with their field; required fields are
  exposed as required.
- The five tab bars follow the WAI-ARIA tabs pattern (arrow keys, Home, End, selected state, named panels).
- The model table sorts through header buttons and exposes `aria-sort` (the user table too); each model row has a
  button that expands it with the keyboard.
- Filter, time range, template and decision buttons expose their pressed state; the pressed Models filter and
  "Custom" show a check mark; the task form's status is a switch.
- Below 640 px the routing decision detail takes focus and closing it returns focus to its row.
- The settings provider and model selects and the environment variable picker of "Add API Key" are native selects.
- Setup steps are an ordered list with the current step; the LDAP card is no longer dimmed; API key buttons appear on
  keyboard focus; the "Reasoning" column and "Add User" are named; tab names read unsaved-change counts as text.
- Fixed widths fit a 320 px viewport and the listed narrow rows wrap; tables scroll inside their own container.
  Whole-page reflow is not verified in a browser (known gap).
- A static scan in the Design OS test keeps labels, click targets, opacity and widths from regressing.

## Type of Change

- [x] Bug fix

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none (the embedded console bundle changes)

## How Was This Tested?

cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test (useTabs, tab bars, ModelDashboard,
ModelDetailPanel, UsersTab, BenchmarksTab, ProviderModal, SettingField, ApiKeyVault, TimeRangeSelector,
RoutingDecisionsList, SetupPage tests and the Design OS scans) && npm run build; go build ./...
```
