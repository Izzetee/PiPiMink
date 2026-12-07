# console-accessibility Specification

## Purpose

Keeps the admin console readable and operable for people with low vision and for keyboard and screen-reader users:
contrast of the colour roles, of the text, field borders and switch tracks in the code, a visible focus indicator,
named toggle switches and a theme choice that applies, each checked by a test.

## Requirements

### Requirement: Colour roles meet contrast minimums

Each text colour role of `product/design-system/colors.json` (both themes; status text, placeholder and white action
text included) SHALL reach 4.5:1 against every background it is listed on in `product/design-system/contrast.md`. The
focus ring, field border and toggle track roles SHALL reach 3:1 against their listed backgrounds, the white toggle knob
3:1 against both track roles, with ratios computed from the Tailwind theme values the roles name (design D2).

#### Scenario: Current tokens pass

- **WHEN** the Design OS test runs (`cd web/console && npx vitest run src/design-os.test.ts`)
- **THEN** every row of the light and dark contrast tables reaches its minimum, computed from the token values

#### Scenario: Failing role

- **WHEN** `colors.json` sets the light `textFaint` role to `slate-400`
- **THEN** the test fails and names the role, the `page` background, the computed ratio 2.51 and the minimum 4.5

#### Scenario: Muted text listed on a muted surface

- **WHEN** `contrast.md` lists the light `textMuted` role on `surfaceMuted` (`slate-500 on slate-100`)
- **THEN** the test fails for that row with the computed ratio 4.35 and the minimum 4.5

#### Scenario: Filled action roles

- **WHEN** the Design OS test runs
- **THEN** `onAction` reaches 4.5 on `error.fill`, `error.fillHover`, `warning.fill` and `warning.fillHover` in both
  themes

#### Scenario: Table drift

- **WHEN** a row of `contrast.md` names colours that differ from `colors.json`, or states a ratio that differs from the
  computed one by more than 0.01
- **THEN** the test fails and names the row

### Requirement: Contrast table lists the required pairs

`product/design-system/contrast.md` SHALL list, for both themes, every text role on the page and surface roles, the
strong, body and secondary text roles on the muted surface and field roles, the placeholder role on the field role,
the white action text on every filled action role, and the focus ring, field border and toggle track roles on the
backgrounds of design D2.

#### Scenario: Role without a row

- **WHEN** a required pair has no row in `contrast.md` (for example `textSecondary` on `field`, `placeholder` on `field`,
  `focusRing` on `surfaceMuted` or `onAction` on `toggleOff`)
- **THEN** the test fails and names the role and the background

### Requirement: Console text colours meet contrast

Every text colour class in the console source (tests excluded) SHALL reach 4.5:1 against its background per theme and
state: a background class in the same class string, else the theme's reference background (light: page, dark:
surface). The dark theme inherits light text classes the string does not override. Only disabled-state variants,
elements marked `aria-hidden="true"`, white or black text without a background in the string and the inverse-surface
files listed in the test are exempt.

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src`
- **THEN** no text colour class falls below 4.5:1 against its background

#### Scenario: Failing class added

- **WHEN** a component uses `text-slate-400`, `text-amber-600`, `text-indigo-500` or `dark:text-slate-500` for text
- **THEN** the test fails and names the file and the class

#### Scenario: Meaningful faint text

- **WHEN** the scan runs on the fixtures `<span className="text-slate-300 italic">Not set</span>` and
  `<span className="font-mono text-slate-500 dark:text-slate-600">KEY</span>`
- **THEN** both fail (light and dark theme respectively), and the fixture
  `<X aria-hidden="true" className="text-slate-300" />` passes

#### Scenario: Background in the same class string

- **WHEN** the scan runs on the fixtures `bg-slate-100 text-slate-500`, `dark:bg-slate-700 dark:text-slate-400`,
  `bg-red-500 text-white` and `bg-amber-700 dark:bg-amber-500 text-white`
- **THEN** each fails with 4.35, 3.94, 3.82 and 2.15 (dark) respectively

#### Scenario: Missing dark override

- **WHEN** the scan runs on the fixture `text-slate-500` with no dark text class in the same string
- **THEN** it fails for the dark theme with 3.07

### Requirement: Field borders and switch tracks are distinguishable

The border of every text-like form control (`input` other than checkbox, radio and range, `select`, `textarea`) SHALL
reach 3:1 against the page, surface and muted surface roles of its theme. Every on/off toggle SHALL be an element with
the switch role whose track colours reach 3:1 against the page and surface roles of each theme, with the white knob at
3:1 against each track colour.

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src`
- **THEN** no form control border and no switch track falls below 3:1

#### Scenario: Faint field border

- **WHEN** the scan runs on the fixture `<input className="border border-slate-200" />`
- **THEN** it fails with 1.23 against the light surface

#### Scenario: Faint switch track

- **WHEN** the scan runs on the fixture
  `<button role="switch" aria-checked="false" aria-label="x" className="bg-slate-200 dark:bg-slate-600" />`
- **THEN** it fails for both themes

### Requirement: Toggle switches expose role, state and name

Every on/off toggle of the console SHALL have the switch role, expose its state with `aria-checked` and have an
accessible name taken from its visible label where it has one.

#### Scenario: Setting toggle

- **WHEN** a toggle setting labelled "Selection cache" with the value `false` is rendered and the user activates its
  switch (`components/settings/SettingField.test.tsx`)
- **THEN** a switch named "Selection cache" has `aria-checked="false"` and `onChange` is called with the setting key and
  `true`

#### Scenario: Switch without state or name

- **WHEN** the scan runs on the fixture `<button role="switch" className="bg-slate-500" />`
- **THEN** it fails and names the missing `aria-checked` and name

#### Scenario: All toggles are switches

- **WHEN** `grep -rho 'role="switch"' web/console/src --include=*.tsx | wc -l` runs
- **THEN** it prints `8`

### Requirement: Visible focus indicator

Every focusable element of the console SHALL show a solid outline of at least 2 px in the focus ring role colour of
the active theme when it receives keyboard focus, `indigo-400` on the inverse surfaces, and no component SHALL suppress
that outline.

#### Scenario: Theme rule

- **WHEN** the Design OS test reads `web/console/src/app.css`
- **THEN** a `:focus-visible` rule draws a 2 px solid outline in the light `focusRing` colour with a dark-theme override
  in the dark `focusRing` colour, both equal to `colors.json`, and a `[data-inverse] :focus-visible` rule sets
  `indigo-400`

#### Scenario: Suppressed outline

- **WHEN** a component's class list contains `outline-none` in any variant
- **THEN** the Design OS test fails and names the file

### Requirement: Theme choice controls dark styles

The console's dark styles SHALL follow the theme chosen in the user menu (the stored choice, else the system
preference), not the system preference alone.

#### Scenario: Class-based dark variant

- **WHEN** the console is built (`cd web/console && npm run build`)
- **THEN** `cat dist/assets/*.css | grep -c 'prefers-color-scheme'` prints `0` and
  `cat dist/assets/*.css | grep -c '\.dark'` prints `1`

### Requirement: Labelled and keyboard-operable sidebar navigation

The navigation SHALL be a labelled landmark whose items are reachable with Tab, are named by their visible label and
mark the item of the current page with `aria-current="page"`. Keyboard focus inside the collapsed desktop sidebar SHALL
expand it as pointer hover does.

#### Scenario: Active item

- **WHEN** the shell renders with the current path `/console/providers` (`components/shell/AppShell.test.tsx`)
- **THEN** the item named "Providers" has `aria-current="page"` and no other item of the same navigation has it

#### Scenario: Names while collapsed

- **WHEN** the desktop sidebar is collapsed
- **THEN** each navigation item's accessible name equals its label (Models, Providers, Config, Settings, Analytics,
  Users) and the navigation landmark has the name "Main"

#### Scenario: Keyboard expands the sidebar

- **WHEN** keyboard focus moves into the collapsed desktop sidebar
- **THEN** the sidebar is expanded and shows the labels, and it collapses again when focus leaves it and the pointer is
  not over it

### Requirement: Mobile navigation drawer

The mobile menu button SHALL have an accessible name and expose whether the drawer is open. Opening SHALL move focus
into the drawer and make the content behind it inert, and Tab and Shift+Tab SHALL keep focus inside the open drawer. A
closed drawer SHALL not be reachable.

#### Scenario: Open

- **WHEN** the user activates the button named "Menu" (`components/shell/AppShell.test.tsx`)
- **THEN** it has `aria-expanded="true"`, focus is on the first item of the drawer's navigation, and the header and
  `main` behind the drawer are inert

#### Scenario: Focus wraps

- **WHEN** the drawer is open, focus is on its last focusable element and the user presses Tab, then presses Shift+Tab
- **THEN** focus first moves to the drawer's first focusable element (the button named "Close navigation") and then
  back to its last focusable element

#### Scenario: Closed drawer unreachable

- **WHEN** the drawer is closed
- **THEN** the drawer is inert, so none of its controls can receive focus

### Requirement: Closing the mobile drawer

Escape, the drawer's close button and the backdrop SHALL close the drawer and return focus to the menu button. Choosing
an item SHALL close it and move focus to the page content. The drawer SHALL close when the viewport reaches the desktop
breakpoint and leave focus on the page content.

#### Scenario: Escape closes

- **WHEN** the drawer is open and the user presses Escape
- **THEN** the drawer is closed, the menu button has `aria-expanded="false"` and has focus

#### Scenario: Escape in the user menu of the drawer

- **WHEN** the drawer is open, the user menu inside it is open and the user presses Escape
- **THEN** the user menu is closed and its button has focus, and the drawer is still open

#### Scenario: Close button

- **WHEN** the drawer is open and the user activates the button named "Close navigation"
- **THEN** the drawer is closed and the menu button has focus

#### Scenario: Backdrop

- **WHEN** the drawer is open and the user clicks the backdrop
- **THEN** the drawer is closed and the menu button has focus

#### Scenario: Choosing an item

- **WHEN** the drawer is open and the user activates its item named "Settings"
- **THEN** the navigation callback receives the Settings path, the drawer is closed and `main` has focus

#### Scenario: Viewport grows to desktop

- **WHEN** the drawer is open and the viewport reaches the desktop breakpoint
- **THEN** the drawer closes, the page content is no longer inert and `main` has focus

### Requirement: User menu keyboard behaviour

The user menu button SHALL expose whether its panel is open, and Escape SHALL close the open panel and return focus to
the button.

#### Scenario: Open and close with the keyboard

- **WHEN** the user activates the user menu button and then presses Escape (`components/shell/AppShell.test.tsx`)
- **THEN** the button first has `aria-expanded="true"` with the panel's "Dark mode" or "Light mode" and "Log out"
  buttons present, and after Escape has `aria-expanded="false"`, the panel is gone and the button has focus

### Requirement: Focus not obscured by fixed bars

While the settings save bar, the model selection bar or the benchmark log is shown, the page content area SHALL reserve
bottom padding and bottom scroll padding at least as tall as the bar, so that a control receiving keyboard focus scrolls
clear of it, and the sidebar and the open drawer SHALL stack above the bars.

#### Scenario: Space for the bars

- **WHEN** the Design OS test reads `web/console/src/app.css`, `components/settings/SaveBar.tsx`,
  `components/model-dashboard/FloatingActionBar.tsx` and `components/model-dashboard/BenchmarkLog.tsx`
- **THEN** a `main:has([data-bottom-bar])` rule sets `padding-bottom` and `scroll-padding-bottom` of at least 7rem, a
  `main:has([data-bottom-bar="tall"])` rule sets both to at least 17rem, and each of the three components renders an
  element with `data-bottom-bar`

### Requirement: Status messages

Error banners of the console pages and of the setup wizard SHALL have the alert role. Page loading indicators SHALL be
status messages with text. The state of a running model operation and the number of unsaved settings changes SHALL be
announced through status elements that stay mounted while the page is shown, including the end state, and progress bars
SHALL expose their value.

#### Scenario: Error banner

- **WHEN** the model list fails to load on the Models page (`pages/ModelsPage.test.tsx`)
- **THEN** an element with the alert role contains the error message

#### Scenario: Every page error and loading state has a role

- **WHEN** `grep -c 'role="alert"'` runs on `web/console/src/pages/{ModelsPage,ProvidersPage,ConfigPage,SettingsPage,AnalyticsPage}.tsx`
  and on `web/console/src/pages/SetupPage.tsx`, and `grep -c 'role="status"'` on
  `web/console/src/pages/{ModelsPage,ProvidersPage,ConfigPage,SettingsPage,AnalyticsPage,UsersPage}.tsx`
- **THEN** it prints `1` for each of the five pages, `3` for `SetupPage.tsx`, and at least `1` for each of the six pages

#### Scenario: Operation progress

- **WHEN** a tagging operation runs with 3 of 10 models done (`components/model-dashboard/OperationProgress.test.tsx`)
- **THEN** a progress bar named "Models" has the value 30 with minimum 0 and maximum 100

#### Scenario: Operation status stays mounted

- **WHEN** the model dashboard is rendered without an operation, then with a running tagging operation, then with the
  same operation completed (`components/model-dashboard/ModelDashboard.test.tsx`)
- **THEN** the same status element is present throughout and contains nothing, then "Tagging models", then
  "Tagging models finished"

#### Scenario: Unsaved changes

- **WHEN** the save bar is rendered with two pending changes and then with none (`components/settings/SaveBar.test.tsx`)
- **THEN** the same status element contains "2 unsaved changes" and then "No unsaved changes"

#### Scenario: Page loading

- **WHEN** the session and the instance status are loading (`App.test.tsx`)
- **THEN** a status element with the text "Loading" is shown

### Requirement: Reduced motion

When the system asks for reduced motion, the console SHALL drop transitions and animations, except the loading spinners,
which keep indicating ongoing work.

#### Scenario: Reduced-motion rule

- **WHEN** the Design OS test reads `web/console/src/app.css`
- **THEN** a `prefers-reduced-motion: reduce` block sets the animation and transition durations of all elements except
  spinners to at most 0.01 ms

### Requirement: Users page errors are alerts

When loading the auth data or changing a provider, user, group or routing rule fails, the Users page SHALL show the
failure in an element with the alert role that can be dismissed; no failure SHALL be reported only to the browser
console.

#### Scenario: Loading fails

- **WHEN** the auth provider list fails to load with the error "GET /admin/auth/providers: 500"
  (`web/console/src/pages/UsersPage.test.tsx`, mocked `@/api/auth`)
- **THEN** an element with the alert role contains "GET /admin/auth/providers: 500"

#### Scenario: A change fails

- **WHEN** the data has loaded and changing a user's role rejects with the error "PUT /admin/auth/users/u1/role: 500"
- **THEN** an element with the alert role contains that message, and after "Dismiss" no alert is present

#### Scenario: Nothing only logged

- **WHEN** `grep -c 'console.error' web/console/src/pages/UsersPage.tsx` runs
- **THEN** it prints `0`

### Requirement: Section dialogs are named modal dialogs

Every dialog of the console sections (add and edit provider, delete provider, run benchmarks, add API key, update API
key, delete API key, add local user, delete user) SHALL have the dialog role, or the alert dialog role for a
confirmation without form fields (delete provider, delete API key), SHALL be marked modal and SHALL be named by its
visible title; an alert dialog SHALL be described by its message.

#### Scenario: Confirmation dialog

- **WHEN** the provider delete confirmation is rendered with the title "Delete provider" and the message "This removes
  openai." (`web/console/src/components/provider-management/ConfirmDialog.test.tsx`)
- **THEN** an element with the alert dialog role named "Delete provider" has `aria-modal="true"` and the description
  "This removes openai."

#### Scenario: Form dialog

- **WHEN** the add provider dialog is rendered (`web/console/src/components/provider-management/ProviderModal.test.tsx`)
- **THEN** an element with the dialog role named "Add Provider" has `aria-modal="true"`

#### Scenario: All dialogs marked

- **WHEN** `grep -rho 'aria-modal="true"' web/console/src --include=*.tsx --exclude=*.test.tsx | wc -l` runs
- **THEN** it prints `9` (eight section dialogs and the mobile navigation drawer)

### Requirement: Keyboard focus in section dialogs

Opening a section dialog SHALL move keyboard focus into it, to the first control after its title and close button
(the first form field, or the Cancel button of a confirmation). While it is open, Tab and Shift+Tab SHALL keep focus
inside it, and Escape SHALL close it as its cancel action does, unless an element inside it has already handled the
key. Closing SHALL return focus to the control that opened it, or to the page content when that control is no longer
in the page.

#### Scenario: Focus moves in

- **WHEN** the user activates the button that opens the add provider dialog (`ProviderModal.test.tsx`) or the provider
  delete confirmation (`ConfirmDialog.test.tsx`)
- **THEN** focus is on the dialog's first text field, respectively on its "Cancel" button

#### Scenario: Focus stays inside

- **WHEN** focus is on the last focusable element of an open dialog and the user presses Tab, then Shift+Tab
  (`web/console/src/hooks/useDialog.test.tsx`)
- **THEN** focus first moves to the dialog's first focusable element and then back to its last one

#### Scenario: Escape cancels

- **WHEN** the provider delete confirmation is open and the user presses Escape
- **THEN** the cancel callback is called once and the confirm callback is not called

#### Scenario: Escape handled inside

- **WHEN** a dialog is open and an element inside it handles Escape and prevents its default (`useDialog.test.tsx`)
- **THEN** the dialog stays open

#### Scenario: Focus returns

- **WHEN** a dialog opened from a button is closed with Escape (`useDialog.test.tsx`)
- **THEN** that button has focus

#### Scenario: Opener gone

- **WHEN** a dialog closes after the button that opened it was removed from the page (`useDialog.test.tsx`, rendered
  inside a `main` element with `tabIndex={-1}`)
- **THEN** the `main` element has focus

### Requirement: Focus in inline confirmations

Inline confirmations (reset model, delete model, delete benchmark task) SHALL be groups named by their question and
SHALL move focus to their Cancel button when they appear. Cancel SHALL return focus to the button that asked, and a
confirmed deletion SHALL move focus to the page content.

#### Scenario: Reset confirmation

- **WHEN** the user activates "Reset Model" in the model detail panel and then "Cancel"
  (`web/console/src/components/model-dashboard/ModelDetailPanel.test.tsx`)
- **THEN** focus first is on "Cancel" inside a group named "Reset all data?", and after "Cancel" on "Reset Model"

#### Scenario: Confirmed deletion

- **WHEN** the user activates "Delete Model" and then "Confirm" (`ModelDetailPanel.test.tsx`, panel rendered inside a
  `main` element with `tabIndex={-1}`)
- **THEN** the delete callback receives the model id and the `main` element has focus

#### Scenario: Task delete confirmation

- **WHEN** the user activates the button named "Delete Summarize" of a custom task card and then "Cancel"
  (`web/console/src/components/config-and-benchmarks/TaskCard.test.tsx`)
- **THEN** focus first is on "Cancel" inside a group named "Delete Summarize?" and then on "Delete Summarize"

### Requirement: Focus of the inline benchmark task form

The inline benchmark task form SHALL take focus on its first field when it opens and SHALL return focus to the button
that opened it when it closes.

#### Scenario: Inline task form

- **WHEN** the user activates "New Task" on the benchmarks tab and then the form's "Cancel"
  (`web/console/src/components/config-and-benchmarks/BenchmarksTab.test.tsx`)
- **THEN** focus first is on the form's first text field and after "Cancel" on "New Task"

### Requirement: User row actions menu

The actions button of a user row SHALL be named after the user, expose whether its menu is open, close the open menu on
Escape with focus back on the button, and receive focus when the delete user dialog it led to closes. The delete user
dialog SHALL start with an empty reason each time it opens.

#### Scenario: User row actions

- **WHEN** the user activates "Actions for Ada", presses Escape, activates it again, chooses "Delete User"
  (`web/console/src/components/auth/UsersTab.test.tsx`)
- **THEN** the button first has `aria-expanded="true"`, after Escape `aria-expanded="false"` with focus on it, and then
  the dialog named "Delete User — GDPR Data Purge" has focus on its reason field

#### Scenario: Delete user dialog closes and reopens

- **WHEN** the delete user dialog for "Ada" is open, the user types "test" into the reason field and presses Escape,
  then opens it again through "Actions for Ada" and "Delete User" and activates "Cancel" (`UsersTab.test.tsx`)
- **THEN** after Escape and after "Cancel" the dialog is gone and "Actions for Ada" has focus, and on the second
  opening the reason field has focus and is empty

### Requirement: Icon-only buttons are named

Every button of the console whose content is only icons SHALL have an accessible name from `aria-label` or
`aria-labelledby`; a `title` alone SHALL not count. A button that shows or hides a secret SHALL expose its state with
`aria-pressed`, and a button that expands content SHALL expose it with `aria-expanded`.

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src` (`cd web/console && npx vitest run src/design-os.test.ts`)
- **THEN** no icon-only button lacks a name

#### Scenario: Unnamed icon button

- **WHEN** the scan runs on the fixtures `<button className="p-1"><X className="w-4 h-4" /></button>`,
  `<button title="Close" className="p-1"><X className="w-4 h-4" /></button>` and
  `<button className="p-1">{open ? <ChevronUp className="w-4 h-4" /> : <ChevronDown className="w-4 h-4" />}</button>`
- **THEN** each fails and names the missing name, and the fixture
  `<button aria-label="Close" className="p-1"><X className="w-4 h-4" /></button>` passes

#### Scenario: Named log control

- **WHEN** the benchmark log panel is open (`web/console/src/components/model-dashboard/BenchmarkLog.test.tsx`)
- **THEN** a button named "Minimize benchmark log" is present and activating it shows the minimised log

### Requirement: Minimum target size

Every icon-only button of the console, switches excepted, SHALL measure at least 24 by 24 CSS px. The small model
configuration switch SHALL have a hit area at least 24 px tall. Every other control smaller than 24 px SHALL keep the
spacing of WCAG 2.2 success criterion 2.5.8, as listed in `product/shell/spec.md`.

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src`
- **THEN** no icon-only button measures less than 24 px in width or height, computed from its width and height classes
  when present (its padding lies inside them), else from its icon size plus its padding

#### Scenario: Small icon button

- **WHEN** the scan runs on the fixtures `<button aria-label="x" className="p-0.5"><Minus className="w-3 h-3" /></button>`,
  `<button aria-label="x"><Eye className="w-4 h-4" /></button>` and
  `<button aria-label="x" className="w-4 h-4 p-1"><X className="w-4 h-4" /></button>`
- **THEN** each fails with the computed sizes 16 and 16, and the fixtures
  `<button aria-label="x" className="p-1"><X className="w-4 h-4" /></button>`,
  `<button aria-label="x" className="p-[5px]"><X className="w-3.5 h-3.5" /></button>` and
  `<button aria-label="x" className="w-6 h-6"><X className="w-4 h-4" /></button>` pass with 24

#### Scenario: Model configuration switch

- **WHEN** the Design OS test reads `web/console/src/components/provider-management/ModelConfigTable.tsx`
- **THEN** the switch named "Enable {config name}" has a class string that extends its hit area to at least 24 px in
  height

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
