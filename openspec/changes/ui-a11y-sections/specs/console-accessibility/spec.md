# Spec Delta: console-accessibility

## ADDED Requirements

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
