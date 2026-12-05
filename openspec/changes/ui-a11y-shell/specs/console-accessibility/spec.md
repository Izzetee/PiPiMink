# Spec Delta: console-accessibility

## ADDED Requirements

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
