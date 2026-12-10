# Spec Delta: console-accessibility

## MODIFIED Requirements

### Requirement: Labelled and keyboard-operable sidebar navigation

The navigation SHALL be a labelled landmark whose items are reachable with Tab, are named by their visible label and
mark the item of the current page with `aria-current="page"`. Keyboard focus inside the collapsed desktop sidebar SHALL
expand it as pointer hover does.

#### Scenario: Active item

- **WHEN** the shell renders with the current path `/console/providers` (`components/shell/AppShell.test.tsx`)
- **THEN** the item named "Providers" has `aria-current="page"` and no other item of the same navigation has it

#### Scenario: Names while collapsed

- **WHEN** the desktop sidebar is collapsed
- **THEN** the navigation items' accessible names equal their labels, exactly Models, Gateway, Routing, Providers,
  Config, Settings, Analytics and Users in the order of the approved frames, and the navigation landmark has the name
  "Main"

#### Scenario: Keyboard expands the sidebar

- **WHEN** keyboard focus moves into the collapsed desktop sidebar
- **THEN** the sidebar is expanded and shows the labels, and it collapses again when focus leaves it and the pointer is
  not over it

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
  and on `web/console/src/pages/{GatewayPage,RoutingPage,SetupPage}.tsx`, and `grep -c 'role="status"'` on
  `web/console/src/pages/{ModelsPage,ProvidersPage,ConfigPage,SettingsPage,AnalyticsPage,UsersPage,GatewayPage,RoutingPage}.tsx`
- **THEN** it prints `1` for each of the five pages, at least `1` for each of the three pages, and at least `1` for
  each of the eight pages

#### Scenario: Setup step errors

- **WHEN** each setup wizard step that sends a request gets an error answer (`pages/SetupPage.test.tsx`)
- **THEN** an element with the alert role contains that step's error message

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

### Requirement: Section dialogs are named modal dialogs

Every dialog of the console sections (add and edit provider, delete provider, run benchmarks, add, update and delete
API key, add local user, delete user, delete routing profile, replace routing data) SHALL have the dialog role, or the
alert dialog role for a confirmation without form fields (delete provider, delete API key, delete routing profile,
replace routing data), SHALL be marked modal and SHALL be named by its visible title; an alert dialog SHALL be
described by its message.

#### Scenario: Confirmation dialog

- **WHEN** the provider delete confirmation is rendered with the title "Delete provider" and the message "This removes
  openai." (`web/console/src/components/provider-management/ConfirmDialog.test.tsx`)
- **THEN** an element with the alert dialog role named "Delete provider" has `aria-modal="true"` and the description
  "This removes openai."

#### Scenario: Form dialog

- **WHEN** the add provider dialog is rendered (`web/console/src/components/provider-management/ProviderModal.test.tsx`)
- **THEN** an element with the dialog role named "Add Provider" has `aria-modal="true"`

#### Scenario: Routing confirmation

- **WHEN** the admin activates "Delete auto" in the profile list, then presses Escape
  (`web/console/src/components/routing-profiles/ProfileList.test.tsx`)
- **THEN** an alert dialog named "Delete profile" with `aria-modal="true"` had focus on its "Cancel" button, no request
  was sent, and focus is back on "Delete auto"

#### Scenario: All dialogs marked

- **WHEN** `grep -rho 'aria-modal="true"' web/console/src --include=*.tsx --exclude=*.test.tsx | wc -l` runs
- **THEN** it prints `9` (the section dialogs and the mobile navigation drawer; the routing confirmations reuse
  `ConfirmDialog`)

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

- **WHEN** each of the six tab bars (Config page, Settings page, Auth & Users page, model detail panel, Analytics
  latency views, Routing page) renders with test data (`web/console/src/components/tab-bars.test.tsx`) and the user
  presses ArrowRight on its selected first tab
- **THEN** the tab list has its name ("Config sections", "Settings categories", "Auth & Users sections", "Model
  details", "Latency views", "Routing sections") and its tab count (the Routing page: Profiles, Clients and users,
  Costs, Preview, Import and export), and the second tab is selected and names the shown panel

### Requirement: Setup progress is announced

The step indicators of the setup wizard SHALL be an ordered list named "Setup progress" in which the current step is
marked as the current step and each completed step says "done" in text.

#### Scenario: Steps

- **WHEN** the setup wizard renders for a status with `routingMode` `gateway` or without it (`SetupPage.test.tsx`) and
  the user activates "Skip for now"
- **THEN** before, the list "Setup progress" has eight items (Secure, Mode, Connect gateway, Catalog, Router token, Tag
  models, First profile, Snippet) and "Secure" is the current step; after, "Mode" is the current step and the item
  "Secure" contains the text "done"

#### Scenario: Proxy path steps

- **WHEN** the user then chooses "Proxy" in the Mode step and continues
- **THEN** the list has four items (Secure, Mode, Connect, Discover) and "Connect" is the current step

## ADDED Requirements

### Requirement: Automated rule check of the 2.0 screens

Each page of console 2.0 (Gateway, Routing, Models, Analytics, Setup steps, restyled pages) SHALL render in Vitest in
the light and the dark theme, inside the shell (setup and login in their own layout), without an `axe-core` violation
of the tags `wcag2a`, `wcag2aa`, `wcag21a`, `wcag21aa`, `wcag22aa` and the rules `heading-order`,
`page-has-heading-one`, `landmark-one-main` and `region`; `color-contrast` is off (jsdom has no colours; the Design OS
scan checks it).

#### Scenario: Pages pass

- **WHEN** `web/console/src/a11y.test.tsx` renders each page with mocked API answers for its loaded, empty and error
  state
- **THEN** `axe` reports no violation

#### Scenario: Rule check catches a defect

- **WHEN** the same helper renders a fixture with an unnamed button and an input without a label, and a fixture page
  without `h1` and `main`
- **THEN** it reports the rules `button-name` and `label`, and `page-has-heading-one` and `landmark-one-main`

### Requirement: Status messages of gateway and routing actions

The results of refresh, save, delete, generate, copy, preview, import and export on the Gateway and Routing pages, of
copying the router token in the setup wizard and of changing the health window SHALL be announced by a status element
that stays mounted while the page is shown; their failures SHALL be shown in an element with the alert role; the
no-decisions warning SHALL be a status message with text.

#### Scenario: Save announced

- **WHEN** a profile save succeeds and then one fails
- **THEN** the status element contains the success text, then an element with the alert role contains the error
  (`web/console/src/components/routing-profiles/ProfileEditor.test.tsx`)

#### Scenario: Copy and window change announced

- **WHEN** the router token is copied in the setup wizard, and the health window is changed to `24h` on the Gateway page
- **THEN** a status element contains "Router token copied" (`pages/SetupPage.test.tsx`), and one contains "Showing the
  last 24 hours" after the new values have loaded (`pages/GatewayPage.test.tsx`)

### Requirement: Keyboard-reachable snippet

The generated YAML SHALL be in a region with an accessible name that is focusable (`tabindex="0"`), wraps no line, and
the copy button SHALL be reachable by keyboard right after it.

#### Scenario: Snippet region

- **WHEN** a snippet is shown
- **THEN** a region named "Gateway configuration" holds it, has `tabindex="0"`, and the next tab stop is the copy
  button (`web/console/src/components/gateway/SnippetGenerator.test.tsx`)

### Requirement: State in words

Model status, catalog state, decision source, default cause, the default profile and every warning SHALL be conveyed in
text, never by colour or icon alone; icons next to such text SHALL be hidden from assistive technology.

#### Scenario: Status badge text

- **WHEN** the Models page shows an active, a removed, a disabled and an untagged model
- **THEN** each row's status has the visible text "Active", "Removed upstream", "Disabled" and "Untagged", and its icon
  has `aria-hidden="true"` (`ModelDashboard.test.tsx`)

### Requirement: Field errors from API paths

When the API answers an error with a `field` path or a `parameter` name, the matching control SHALL get
`aria-invalid="true"` and an error text linked by `aria-describedby`, and focus SHALL move to the first invalid control.

#### Scenario: Weight error

- **WHEN** a save answers `field` `profiles.auto.weights.quality`
- **THEN** the quality weight input has `aria-invalid="true"`, its description holds the message and it has focus
  (`ProfileEditor.test.tsx`)

### Requirement: Grouped multiple choice

Model and profile multiple choices (profile models, override models, allowed profiles, snippet profiles) SHALL be
checkbox groups with a legend, operable by keyboard, and weight inputs SHALL be labelled number inputs with their range.

#### Scenario: Models group

- **WHEN** the profile editor renders with three catalog models
- **THEN** a group named "Models" holds three checkboxes named by the model names, and the inputs named "Quality
  weight", "Latency weight" and "Cost weight" have `min` 0 and `max` 1 (`ProfileEditor.test.tsx`)
