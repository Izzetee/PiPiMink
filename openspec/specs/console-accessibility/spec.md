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
