# Tasks: ui-a11y-controls

Starts after the owner's plan OK with the answers to Q1 to Q3 and a `design: approved` line (or the waiver) in
design.md ("Design approval"). Branch `fix/ui-a11y-controls` from current `main`. Paths below are relative to
`web/console/src/` unless they start with `product/`, `openspec/` or `CHANGELOG.md`. Each test is written first and
fails before its code task. Run Vitest from `web/console` (`npx vitest run <file>`).

## 1. Preparation

- [x] 1.1 If `openspec/changes/ui-a11y-sections/` still exists on `main`, archive it in the first commit of the branch
  (`openspec archive ui-a11y-sections --yes`, AGENTS.md "Design OS, OpenSpec and Penpot"); check:
  `openspec validate --all --strict` passes and `ls openspec/changes | grep -c '^ui-a11y-sections$'` prints `0`

## 2. Static scan (tests first)

- [x] 2.1 Extend `design-os.test.ts` with the rules R1 to R7 of design D12 as part of `scanSource` and with the
  fixtures of the spec scenarios "Unlabelled control", "Click-only element", "Header and hidden text fixtures",
  "Opacity fixtures" and "Reflow fixtures"; check: the fixture tests pass, and "passes the console source" fails and
  names the 50 controls, the untied `label` elements, the "Reasoning" header, "Add User", the model row, the five sort `th` cells,
  the LDAP card, the API key button group and the benchmark log panel (design D12)

## 3. Form labels, descriptions and required fields

- [x] 3.1 Tests: extend `components/provider-management/ProviderModal.test.tsx` ("Visible label names its field",
  "Hint", "Required fields"), `components/settings/SettingField.test.tsx` ("Setting description"),
  `components/model-dashboard/ModelDashboard.test.tsx` and `components/auth/UsersTab.test.tsx` (the names of "Fields
  without a visible label"), `components/config-and-benchmarks/BenchmarksTab.test.tsx` (task form fields found by their
  labels); new `components/analytics/TimeRangeSelector.test.tsx` (date fields by label text); check: the new cases fail
- [x] 3.2 Tie labels and add names per the table of design D2 in `ProviderModal`, `ModelConfigTable`, `TaskForm`,
  `TaggingPromptsTab`, `UsersTab` (`AddLocalUserDialog` included), `ApiKeyVault` ("API Key Value", "Current Value" as a
  `p`), `SettingField`, `AuthProviderTab`, `GroupsTab`, `AuditLogTab`, `ModelDashboard`, `TimeRangeSelector`,
  `pages/{LoginPage,ConfigPage,ModelsPage,ProvidersPage,SettingsPage,SetupPage}.tsx`; check: the tests of 3.1 pass and
  `design-os.test.ts` reports no R1 or R2 problem except the environment variable picker of task 4
- [x] 3.3 Hints, error texts and required fields per design D3; check: "Hint", "Setting description" and "Required
  fields" pass and `grep -rc 'aria-required="true"' web/console/src --include=*.tsx | grep -v ':0' | wc -l` prints at
  least `3`
- [x] 3.4 Accessibility lines of `product/sections/{model-dashboard,auth,config-and-benchmarks,provider-management,settings,setup}/spec.md`
  describe the tied labels, the names of fields without a visible label, hints and required fields; check:
  `grep -c 'placeholder but no visible' product/sections/model-dashboard/spec.md` and
  `grep -c 'placeholders but$' product/sections/auth/spec.md` print `0`

## 4. Native selects (decision Q2 a)

- [x] 4.1 Tests: extend `SettingField.test.tsx` ("Provider select", "Model select without provider") and rewrite the
  picker test of `components/settings/ApiKeyVault.test.tsx` ("Environment variable select", focus return to the
  opening button after Escape); check: they fail
- [x] 4.2 Replace `SearchableSelect` in `SettingField.tsx` and the picker of `AddKeyModal` in `ApiKeyVault.tsx` with
  native selects (design D8); check: the tests of 4.1 pass, `grep -c 'SearchableSelect\|dropdownOpen'
  web/console/src/components/settings/SettingField.tsx web/console/src/components/settings/ApiKeyVault.tsx` prints `0`
  for both, and `design-os.test.ts` reports no R1 or R2 problem
- [x] 4.3 `product/sections/settings/spec.md` UI elements and Accessibility describe native selects without search;
  check: `grep -c 'custom controls built from buttons\|search "Search..."' product/sections/settings/spec.md` prints `0`

## 5. Pressed states, setup and close-out items

- [x] 5.1 Tests: extend `ModelDashboard.test.tsx` ("Models filter", "Pressed state visible without colour",
  "Reasoning column"), `UsersTab.test.tsx` ("Add user below 640 px"), `BenchmarksTab.test.tsx` ("Task status"),
  `TimeRangeSelector.test.tsx` ("Time range", "Pressed state visible without colour"); new
  `components/analytics/RoutingDecisionsList.test.tsx` ("Routing decision rows", "Detail focus below 640 px", "Detail
  focus from 640 px"; `matchMedia` stubbed as in `components/shell/AppShell.test.tsx`) and `pages/SetupPage.test.tsx`
  (mocked `@/api`; "Error text", "Provider template", "Steps"); the group names of "Buttons with a pressed state" in
  these files; check: the new cases fail
- [x] 5.2 `aria-pressed`, group names, check icons, the `TaskForm` status switch and the decision detail focus per
  design D7 in `ModelDashboard`, `StatCards`, `TimeRangeSelector`, `RoutingDecisionsList`, `SetupPage` and `TaskForm`;
  check: "Buttons with a pressed state", "Pressed state visible without colour", "Models filter", "Time range", "Task
  status", "Provider template", "Routing decision rows" and both "Detail focus" scenarios pass
- [x] 5.3 Setup step list and error description per design D9 and D3; check: "Steps" and "Error text" pass
- [x] 5.4 LDAP card opacity, API key button group on focus, "Reasoning" header and cell text, "Add User" name per
  design D10 in `AuthProviderTab`, `ApiKeyVault`, `ModelDashboard` and `UsersTab`; check: "Reasoning column" and "Add
  user below 640 px" pass and `design-os.test.ts` reports no R3 or R5 problem
- [x] 5.5 Accessibility lines of `product/sections/{model-dashboard,analytics,setup,auth,settings}/spec.md` (pressed
  states, step list, LDAP card, key buttons on focus, Reasoning, Add User); check: `grep -c 'progress by icon, colour and
  label' product/sections/setup/spec.md` prints `0`

## 6. Tabs

- [x] 6.1 Tests: new `hooks/useTabs.test.tsx` ("Roles and state", "Arrow keys, Home and End", "Selected tab removed")
  and `components/tab-bars.test.tsx` ("Every tab bar" with the five bars rendered with minimal props, "Selected tab
  removed" for Auth & Users, "Unsaved changes in a tab name"); check: they fail
- [x] 6.2 New `hooks/useTabs.ts` (design D4: `current` fallback, `useId` prefix, no panel `tabIndex`); check:
  `useTabs.test.tsx` passes
- [x] 6.3 Wire `ConfigBenchmarks`, `Settings` (badge `aria-hidden` and hidden count text), `AuthAndUsers` (content by
  `current`), `ModelDetailPanel` and `LatencySection` (panel `tabIndex={0}`) with the tab list names of design D4;
  check: `tab-bars.test.tsx` and the unchanged `ModelDetailPanel.test.tsx` pass and
  `grep -rho 'useTabs(' web/console/src --include=*.tsx --exclude=*.test.tsx | wc -l` prints `5`
- [x] 6.4 Accessibility lines of `product/sections/{config-and-benchmarks,settings,auth,model-dashboard,analytics}/spec.md`
  describe the tabs; check: `grep -c 'plain buttons without tab roles\|no tablist roles' product/sections/*/spec.md`
  prints `0` for every file

## 7. Sortable headers and row keyboard

- [x] 7.1 Tests: extend `ModelDashboard.test.tsx` ("Model table" sort, "Keyboard expansion") and `UsersTab.test.tsx`
  ("User table"); check: they fail
- [x] 7.2 Sort header buttons and `aria-sort` in `ModelDashboard`, `aria-sort` and hidden icons in `UsersTab`
  (design D5); check: "Model table" and "User table" pass
- [x] 7.3 Row button with `aria-expanded` and `aria-controls`, detail row `id` in `ModelDetailPanel` (design D6);
  check: "Keyboard expansion" and `ModelDetailPanel.test.tsx` pass and `design-os.test.ts` reports no R4 problem
- [x] 7.4 `product/sections/model-dashboard/spec.md` and `product/sections/auth/spec.md` describe sort buttons,
  `aria-sort` and the row button; check: `grep -c 'clickable .th. cell' product/sections/model-dashboard/spec.md`
  prints `0`

## 8. Reflow at 320 CSS px

- [x] 8.1 Fixes of design D11 in `BenchmarkLog`, `LatencySection`, `TaskCard`, `ModelConfigTable`, `TaskForm`,
  `TimeRangeSelector` and `pages/{ConfigPage,ModelsPage,ProvidersPage,SettingsPage}.tsx`; check (scenario "Listed
  rows"; paths below `web/console/src/`): the whole `design-os.test.ts` passes (R6 and R7 included);
  `grep -cF 'max-w-[calc(100vw-2rem)]' components/model-dashboard/BenchmarkLog.tsx` prints `1`;
  `grep -c 'w-24 sm:w-48' components/analytics/LatencySection.tsx components/config-and-benchmarks/TaskCard.tsx`
  prints `1` for each; `grep -c 'flex-col sm:flex-row' components/provider-management/ModelConfigTable.tsx` and
  `grep -c 'w-28 sm:w-40' components/config-and-benchmarks/TaskForm.tsx` print `1`;
  `grep -c 'flex-wrap' components/analytics/TimeRangeSelector.tsx` prints `2`;
  `grep -c 'flex flex-wrap gap-2' pages/ConfigPage.tsx pages/ModelsPage.tsx pages/ProvidersPage.tsx pages/SettingsPage.tsx`
  prints `1` for each
- [x] 8.2 `product/shell/spec.md` "Reflow and zoom" names the table scroll containers, the static width rule, the fixes
  of design D11 and the remaining gap "whole-page reflow at 320 px and 200 % text are not checked in a browser";
  `product/sections/model-dashboard/spec.md` drops "no documented behaviour at 320 px"; check:
  `grep -c 'no documented behaviour at 320 px\|no spec or check covers 320 px' product/shell/spec.md
  product/sections/model-dashboard/spec.md` prints `0` for both and `grep -c 'not checked in a browser'
  product/shell/spec.md` prints `1`

## 9. Backlog, changelog and final checks

- [x] 9.1 The remaining-gap sentence of `product/shell/spec.md`, "Known gaps" of `product/product-roadmap.md` and
  `product/design-system/contrast.md`, and the backlog of `openspec/project.md` no longer name `ui-a11y-controls` and
  name the "browser layout check" (reflow at 320 px, 200 % text) instead (design D14); `CHANGELOG.md` line under
  `[Unreleased]` (labels, tabs, sort headers and rows, pressed states, native selects, setup steps, LDAP card, key
  buttons, fixed widths and narrow rows); check: `grep -c 'ui-a11y-controls' product/shell/spec.md
  product/product-roadmap.md product/design-system/contrast.md openspec/project.md` prints `0` for every file,
  `grep -c 'browser layout check' product/product-roadmap.md product/design-system/contrast.md openspec/project.md`
  prints `1` for every file and `npx markdownlint-cli2 "product/**/*.md" CHANGELOG.md openspec/project.md` passes
- [x] 9.2 `cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test && npm run build`, then
  `go build ./...` and `go test -short ./...` (the binary embeds `web/console/dist`); `npx markdownlint-cli2 "**/*.md"
  "#node_modules"`; the secret grep and the public text check of `AGENTS.md` print `0`; `openspec validate --all
  --strict` passes; the guardrail path count of `AGENTS.md` prints `0`

## Handoff

- Owner answers Q1 to Q3 at the plan gate and gives the design waiver (Q3 a) or orders Penpot frames; nothing is built
  before "Start".
- Owner merges or gives a GO line; the PR touches no guardrail path.
- Before the GO (decision Q2 a): owner opens "Add API Key" in Chrome, Firefox and Safari, chooses a variable, types a
  value, opens the select's list and presses Escape: the list closes and the dialog keeps both values; a second Escape
  closes the dialog with focus on the button that opened it. A browser that closes the dialog on the first Escape
  blocks the GO and returns the change to decision Q2.
- Optional before the next release: owner walks the five tab bars, the model and user tables, the native selects,
  the setup wizard, the task form and the routing decision detail with the keyboard only and with a screen reader, in
  both themes (pressed marks included); checks every page and the setup wizard at 320 px width and at 200 % text size,
  the Settings tab bar (sideways scroll) included; findings go to the backlog item "browser layout check".
- Next: `penpot-sync-a11y` draws the result in Penpot (ux-designer, owner approval).
