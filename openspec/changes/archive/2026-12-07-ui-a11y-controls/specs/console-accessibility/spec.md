# Spec Delta: console-accessibility

## ADDED Requirements

### Requirement: Form controls have a programmatic label

Every text field, select, text area, checkbox, radio button, date field and range control of the console SHALL have an
accessible name: its visible label tied to it, or, for a control without a visible label, a name given by an
`aria-label` or by a reference to visible text that names it. A placeholder or a `title` SHALL NOT count as a label.
Every `label` element SHALL be tied to a control or be referenced as the name of one; a caption that names no control
SHALL NOT be a `label` element.

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src` (`cd web/console && npx vitest run src/design-os.test.ts`)
- **THEN** no form control lacks a name and no `label` element is without a control

#### Scenario: Unlabelled control

- **WHEN** the scan runs on the fixtures `<input placeholder="Search" />`, `<input type="checkbox" />`,
  `<select title="Role"><option>a</option></select>` and `<><label>Name</label><input /></>`
- **THEN** each control fails as unlabelled and the last fixture also fails for its `label` without a control, while
  the fixtures `<><label htmlFor={id}>Name</label><input id={id} /></>`, `<label>Name <input /></label>`,
  `<input aria-label="Search models" />`, `<textarea aria-labelledby={h} />`, `<input type="hidden" />` and
  `<><label id={l}>Enabled</label><button role="switch" aria-checked="true" aria-labelledby={l} /></>` pass

#### Scenario: Visible label names its field

- **WHEN** the add provider dialog is open (`web/console/src/components/provider-management/ProviderModal.test.tsx`)
- **THEN** a text field named "Name", a select named "Type", text fields named "Base URL", "API Key Environment
  Variable" and "Timeout" and a number field named "Rate Limit (seconds)" are found by role and name

#### Scenario: Fields without a visible label

- **WHEN** the model table lists the model "gpt-4o" (`ModelDashboard.test.tsx`), the user table lists the user "Ada"
  (`UsersTab.test.tsx`) and the time range selector shows its custom range (`TimeRangeSelector.test.tsx`)
- **THEN** a text field "Search models or providers", the checkboxes "Select all models" and "Select gpt-4o", a text
  field "Search users" and the selects "Filter by role", "Filter by source" and "Role of Ada" are found by role and
  name, and the date fields "Start date" and "End date" (no implicit role) are found by their label text

### Requirement: Hints, errors and required fields are programmatic

A hint or an error text that the console shows for one field SHALL be part of that field's accessible description. A
field whose error text says that its value failed SHALL be marked invalid while the error shows. A field marked as
required with an asterisk SHALL be exposed as required, and the asterisk SHALL be hidden from assistive technology.

#### Scenario: Hint

- **WHEN** the add provider dialog is open (`ProviderModal.test.tsx`)
- **THEN** the field "API Key Environment Variable" has the description "Name of the environment variable holding the
  API key. Leave empty if none required."

#### Scenario: Setting description

- **WHEN** a number setting with the label "Benchmark concurrency" and a description is shown
  (`web/console/src/components/settings/SettingField.test.tsx`)
- **THEN** the number field named "Benchmark concurrency" has that description

#### Scenario: Error text

- **WHEN** the first setup step saves the admin key and the request fails with the message "boom"
  (`web/console/src/pages/SetupPage.test.tsx`)
- **THEN** the admin key field has the description "boom" and is marked invalid, and before the failure it had neither

#### Scenario: Required fields

- **WHEN** the add provider dialog is open (`ProviderModal.test.tsx`)
- **THEN** the fields "Name" and "Base URL" are required, the field "Timeout" is not, and no field name contains "*"

### Requirement: Tab bars follow the tabs pattern

The tab bars of the console SHALL each be a named tab list. Each tab SHALL expose whether it is selected; only the
selected tab SHALL be in the Tab order; the content shown SHALL be a tab panel named by its tab. ArrowRight and
ArrowLeft SHALL move focus to the next and previous tab and select it, wrapping at the ends; Home and End SHALL do the
same for the first and last tab. A click SHALL still select a tab.

#### Scenario: Roles and state

- **WHEN** a tab list with the tabs "One", "Two" and "Three" renders with "One" selected
  (`web/console/src/hooks/useTabs.test.tsx`)
- **THEN** "One" is selected with `tabIndex` 0, "Two" and "Three" are not selected with `tabIndex` -1, and one tab
  panel named "One" is shown

#### Scenario: Arrow keys, Home and End

- **WHEN** focus is on "One" and the user presses ArrowLeft, then Home, then End, then ArrowRight (`useTabs.test.tsx`)
- **THEN** "Three", "One", "Three" and "One" are in turn selected and focused, and the panel follows the selection

#### Scenario: Every tab bar

- **WHEN** each of the five tab bars (Config page, Settings page, Auth & Users page, model detail panel, Analytics
  latency views) renders with test data (`web/console/src/components/tab-bars.test.tsx`) and the user presses
  ArrowRight on its selected first tab
- **THEN** the tab list has its name ("Config sections", "Settings categories", "Auth & Users sections", "Model
  details", "Latency views") and its tab count, and the second tab is selected and names the shown panel

### Requirement: Tab bars recover a removed tab and name counts

When the selected tab is no longer offered, the first tab SHALL become selected and show its panel. A count shown in
a tab SHALL be read as text that says what it counts.

#### Scenario: Selected tab removed

- **WHEN** the tabs "One", "Two" and "Three" render with "Three" selected and rerender with only "One" and "Two"
  (`useTabs.test.tsx`), and the Auth & Users page with a connected external provider and "Groups" selected rerenders
  without one (`tab-bars.test.tsx`)
- **THEN** "One" and "Auth Provider" are selected with `tabIndex` 0 and each names the shown panel

#### Scenario: Unsaved changes in a tab name

- **WHEN** the Settings page renders with two pending changes of routing settings (`tab-bars.test.tsx`)
- **THEN** the tab is named "Routing (2 unsaved changes)"

### Requirement: Sortable table headers

Each sortable column header of the model table and the user table SHALL contain a button named by the column label
that sorts by that column. The header of the column the table is sorted by SHALL expose the direction
(`aria-sort` "ascending" or "descending"); the other headers SHALL expose none. A sort icon SHALL be hidden from
assistive technology.

#### Scenario: Model table

- **WHEN** the model table shows the models "b-model" and "a-model" (`ModelDashboard.test.tsx`), the user moves focus
  to the button "Provider" and presses Enter twice
- **THEN** before the first Enter the header "Model" is sorted ascending; after it the header "Provider" is sorted
  ascending and "Model" has no sort state; after the second Enter "Provider" is sorted descending

#### Scenario: User table

- **WHEN** the user table renders (`UsersTab.test.tsx`) and the user activates the button "Requests"
- **THEN** before, the header "User" is sorted ascending; after, the header "Requests" is sorted ascending and "User"
  has no sort state

### Requirement: Expandable rows and click targets are keyboard operable

Each row of the model table SHALL contain a button named by the model name that expands and collapses the row's
detail panel as a click on the row does; it SHALL expose whether the row is expanded and, while expanded, which
element it controls. Any other element that reacts to a click and is not itself a control SHALL offer the same action
through a button inside it or beside it, unless its click only stops propagation or it is a dialog backdrop.

#### Scenario: Keyboard expansion

- **WHEN** the model table lists "gpt-4o" (`ModelDashboard.test.tsx`), the user moves focus to the button "gpt-4o" and
  presses Enter, then Enter again
- **THEN** after the first Enter the button is expanded, the detail panel with the tab "Overview" is shown and the
  expand callback is called with the model's id; after the second the button is collapsed and the panel is gone

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src`
- **THEN** no element with a click handler lacks a keyboard-operable button for the same action

#### Scenario: Click-only element

- **WHEN** the scan runs on the fixtures `<tr onClick={() => open(m)}><td>{m.name}</td></tr>` and
  `<tr onClick={() => open(m)}><td><button onClick={() => toggle(m)}>On</button></td></tr>`
- **THEN** both fail, while `<tr onClick={() => open(m)}><td><button aria-expanded={x}>{m.name}</button></td></tr>`,
  `<div><button aria-label="Details" onClick={onExpand}><X /></button><div onClick={onExpand}>Name</div></div>`,
  `<div className="fixed inset-0" onClick={onClose} />` and `<td onClick={(e) => e.stopPropagation()}>x</td>` pass

### Requirement: Toggle buttons expose their pressed state

A button that selects a filter, a time range, a provider template or a routing decision SHALL expose whether it is
pressed. A row of such buttons that offers one choice SHALL be a named group. The pressed state of the Models status
filter, the Models stat cards and the Analytics "Custom" button SHALL also be visible by a mark that is not colour
alone. The task form's status SHALL be a switch named "Status" that exposes whether it is on.

#### Scenario: Buttons with a pressed state

- **WHEN** the console renders its toggle-like buttons (`ModelDashboard.test.tsx`, `TimeRangeSelector.test.tsx`,
  `SetupPage.test.tsx`)
- **THEN** the Models status filter ("All", "Enabled", "Disabled") in a group "Status filter", the Models stat cards,
  the Analytics time range presets in a group "Time range" and "Custom", and the setup provider templates in a group
  "Provider template" each expose a pressed state

#### Scenario: Pressed state visible without colour

- **WHEN** the user activates the filter button "Disabled" (`ModelDashboard.test.tsx`) and "Custom"
  (`TimeRangeSelector.test.tsx`)
- **THEN** "Disabled" holds a check icon that "All" lacks, the stat card "Disabled" holds the active dot that "Total"
  lacks, and "Custom" holds a check icon in place of its calendar icon

#### Scenario: Routing decision rows

- **WHEN** the Analytics routing decision list shows two decisions and the user activates the first
  (`web/console/src/components/analytics/RoutingDecisionsList.test.tsx`)
- **THEN** the first row is pressed and the second is not

#### Scenario: Models filter

- **WHEN** the model dashboard renders (`ModelDashboard.test.tsx`) and the user activates the filter button "Disabled"
- **THEN** before, "All" and the stat card "Total" are pressed; after, "Disabled" and the stat card "Disabled" are
  pressed and "All" and "Total" are not

#### Scenario: Time range

- **WHEN** the time range selector renders (`TimeRangeSelector.test.tsx`), the user activates "7d" and then "Custom"
- **THEN** first "24h" is pressed, then "7d" alone, then "Custom" is pressed and no preset is

#### Scenario: Task status

- **WHEN** the benchmark task form is open for a new task (`BenchmarksTab.test.tsx`) and the user activates the switch
  "Status"
- **THEN** it is checked before and not checked after, and its visible text changes from "Enabled" to "Disabled"

#### Scenario: Provider template

- **WHEN** the second setup step shows (`SetupPage.test.tsx`) and the user activates "Anthropic"
- **THEN** "Anthropic" is pressed and "OpenAI" is not

### Requirement: Routing decision detail keeps keyboard focus

When choosing a routing decision hides the decision list (viewport below 640 CSS px), focus SHALL move to the heading
of the decision detail. Closing the detail SHALL return focus to the row of that decision at every width.

#### Scenario: Detail focus below 640 px

- **WHEN** the viewport is below 640 px (`matchMedia` stubbed, `RoutingDecisionsList.test.tsx`), the user activates
  the first decision and then "Close detail"
- **THEN** focus is first on the heading "Decision Detail" and then on the first decision's row

#### Scenario: Detail focus from 640 px

- **WHEN** the viewport is 640 px or wider (`matchMedia` stubbed, `RoutingDecisionsList.test.tsx`), the user
  activates the first decision and then "Close detail"
- **THEN** focus stays on the first decision's row after choosing it and is on that row after closing

### Requirement: Selects are native selects

Every select control of the console SHALL be a native select, the provider and model selects of the settings and the
environment variable select of the "Add API Key" dialog included, so that keyboard, type-ahead and screen readers work
as for any select. A value that is not among the options SHALL show the select's placeholder option; a model select
SHALL be disabled until its provider select has a value.

#### Scenario: Provider select

- **WHEN** a provider select setting with the label "Selection provider" and the options "OpenAI" and "Anthropic" is
  shown (`SettingField.test.tsx`) and the user chooses "Anthropic"
- **THEN** a select named "Selection provider" exists and the change callback is called with the setting key and the
  id of "Anthropic"

#### Scenario: Model select without provider

- **WHEN** a model select setting is shown without a provider value (`SettingField.test.tsx`)
- **THEN** its select is disabled and shows "Select a provider first"

#### Scenario: Environment variable select

- **WHEN** the "Add API Key" dialog opens (`web/console/src/components/settings/ApiKeyVault.test.tsx`)
- **THEN** focus is on a select named "Environment Variable" with one option per environment variable of the configured
  providers, each naming its provider ("OPENAI_API_KEY (openai)"), and Escape closes the dialog and returns focus to
  the button that opened it

### Requirement: Icon-only table headers and responsive button labels are named

A table header or cell whose content is only an icon SHALL carry text for assistive technology. A button whose text is
hidden at small viewport widths SHALL keep an accessible name at every width.

#### Scenario: Reasoning column

- **WHEN** the model table lists a model with reasoning (`ModelDashboard.test.tsx`)
- **THEN** a column header named "Reasoning" exists and the model's cell in that column reads "Yes"

#### Scenario: Header and hidden text fixtures

- **WHEN** the scan runs on the fixtures `<th><Brain className="w-4 h-4" /></th>` and
  `<button className="p-2"><Plus className="w-4 h-4" /><span className="hidden sm:inline">Add User</span></button>`
- **THEN** both fail for a missing name, while `<th><Brain aria-hidden="true" /><span className="sr-only">Reasoning</span></th>`
  and the same button with `aria-label="Add User"` pass

#### Scenario: Add user below 640 px

- **WHEN** the user table renders with "Add User" available (`UsersTab.test.tsx`)
- **THEN** a button named "Add User" exists

### Requirement: Setup progress is announced

The step indicators of the setup wizard SHALL be an ordered list named "Setup progress" in which the current step is
marked as the current step and each completed step says "done" in text.

#### Scenario: Steps

- **WHEN** the setup wizard renders (`SetupPage.test.tsx`) and the user activates "Skip for now"
- **THEN** before, the list "Setup progress" has three items and "Secure" is the current step; after, "Connect" is the
  current step and the item "Secure" contains the text "done"

### Requirement: Text keeps full opacity and hover-revealed controls appear on focus

No element that contains text SHALL be drawn with an opacity between 0 and 100 %, except in a disabled state and on
decorative icons. A group of controls that is invisible until the pointer hovers it SHALL become visible while
keyboard focus is inside it.

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src`
- **THEN** no element has a reduced opacity outside a disabled state, and every hover-revealed group of controls is
  revealed on focus too

#### Scenario: Opacity fixtures

- **WHEN** the scan runs on the fixtures `<div className="opacity-75"><p>LDAP</p></div>` and
  `<div className="opacity-0 group-hover:opacity-100"><button aria-label="Delete">x</button></div>`
- **THEN** both fail, while `<button className="disabled:opacity-50">Save</button>`,
  `<Maximize2 className="opacity-50" />` and
  `<div className="opacity-0 group-hover:opacity-100 focus-within:opacity-100"><button aria-label="Delete">x</button></div>`
  pass

### Requirement: Fixed widths fit a 320 CSS px viewport

Data tables SHALL scroll inside a container of their own. No element SHALL have a fixed width, arbitrary values
included, wider than a 320 CSS px viewport less 2 rem unless it is capped to the viewport or applies only from a larger
breakpoint. Reflow of whole pages at 320 CSS px and text at 200 % are not claimed: they stay a known gap until
checked in a browser.

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src`
- **THEN** every table sits in a horizontally scrolling container and no fixed width exceeds 288 px without a cap

#### Scenario: Reflow fixtures

- **WHEN** the scan runs on the fixtures `<div><table /></div>`, `<div className="fixed w-80">x</div>` and
  `<div className="min-w-[400px]">x</div>`
- **THEN** all three fail, while `<div className="overflow-x-auto"><table /></div>`,
  `<div className="fixed w-80 max-w-[calc(100vw-2rem)]">x</div>`, `<div className="md:w-80">x</div>`,
  `<div className="w-[200px]">x</div>` and `<div className="w-64">x</div>` pass

### Requirement: Listed narrow rows wrap below 640 CSS px

Below 640 CSS px the benchmark log panel SHALL be capped to the viewport, the latency and task result name columns and
the judge criteria name field SHALL narrow, and the model configuration list, the custom date range row and the admin
key prompt rows SHALL stack or wrap.

#### Scenario: Listed rows

- **WHEN** the checks of tasks.md 8.1 run (`grep -c` of the narrow-width classes of design D11 in `BenchmarkLog`,
  `LatencySection`, `TaskCard`, `ModelConfigTable`, `TaskForm`, `TimeRangeSelector` and the four pages with an admin
  key prompt)
- **THEN** each prints the count named there
