# Spec Delta: console-accessibility

## Purpose

Keeps the admin console usable with a keyboard, a screen reader and low vision: contrast of the colour roles and of the
text in the code, a visible focus indicator, a keyboard-operable and labelled shell, announced status messages and
reduced motion, each checked by a test.

## ADDED Requirements

### Requirement: Colour roles meet contrast minimums

Each text colour role of `product/design-system/colors.json` (both themes, status text and placeholder included) SHALL
reach 4.5:1 against every background it is listed on in `product/design-system/contrast.md`, and the focus ring role
SHALL reach 3:1 against the page, surface and field roles. Ratios are computed from the Tailwind theme values the roles
name, translucent colours composited over the theme's surface.

#### Scenario: Current tokens pass

- **WHEN** the Design OS test runs (`cd web/console && npx vitest run src/design-os.test.ts`)
- **THEN** every row of the light and dark contrast tables reaches its minimum, computed from the token values

#### Scenario: Failing role

- **WHEN** `colors.json` sets the light `textFaint` role to `slate-400`
- **THEN** the test fails and names the role, its background, the computed ratio (2.63) and the minimum (4.5)

#### Scenario: Table drift

- **WHEN** a row of `contrast.md` names colours that differ from `colors.json`, or states a ratio that differs from the
  computed one by more than 0.01
- **THEN** the test fails and names the row

#### Scenario: Role without a row

- **WHEN** a text role, a status text role or the focus ring role of `colors.json` has no row in `contrast.md`
- **THEN** the test fails and names the role

### Requirement: Console text colours meet contrast

Every text colour class in the console source (tests excluded) SHALL reach 4.5:1 against its theme's reference
background: light-theme classes against the page colour, dark-theme classes against the surface colour. Exempt are
disabled-state variants, steps 300 and lighter in the light theme and 600 and darker in the dark theme (icons and
separators), and inverse surfaces listed in the test whose pairs are rows of `contrast.md`.

#### Scenario: Current console passes

- **WHEN** the Design OS test scans `web/console/src`
- **THEN** no text colour class falls below 4.5:1 against its reference background

#### Scenario: Failing class added

- **WHEN** a component uses `text-slate-400`, `text-amber-600`, `text-indigo-500` or `dark:text-slate-500` for text
- **THEN** the test fails and names the file and the class

### Requirement: Visible focus indicator

Every focusable element of the console SHALL show a solid outline of at least 2 px, offset from the element, in the
focus ring role colour of the active theme when it receives keyboard focus, and no component SHALL suppress that
outline.

#### Scenario: Theme rule

- **WHEN** the Design OS test reads `web/console/src/app.css`
- **THEN** a `:focus-visible` rule draws a 2 px solid outline in the light `focusRing` colour with a dark-theme
  override in the dark `focusRing` colour, both equal to `colors.json`

#### Scenario: Suppressed outline

- **WHEN** a component's class list contains `outline-none` in any variant
- **THEN** the Design OS test fails and names the file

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
into the drawer and make the content behind it unreachable. Escape, the drawer's close button, the backdrop and choosing
an item SHALL close it and return focus to the menu button. A closed drawer SHALL not be reachable.

#### Scenario: Open

- **WHEN** the user activates the button named "Menu"
- **THEN** it has `aria-expanded="true"`, focus is on the first item of the drawer's navigation and the page content
  behind the drawer is inert

#### Scenario: Escape closes

- **WHEN** the drawer is open and the user presses Escape
- **THEN** the drawer is closed, the menu button has `aria-expanded="false"` and has focus

#### Scenario: Close button

- **WHEN** the drawer is open and the user activates the button named "Close navigation"
- **THEN** the drawer is closed and the menu button has focus

#### Scenario: Closed drawer unreachable

- **WHEN** the drawer is closed
- **THEN** the drawer is inert, so none of its controls can receive focus

#### Scenario: Viewport grows to desktop

- **WHEN** the drawer is open and the viewport reaches the desktop breakpoint
- **THEN** the drawer closes and the page content is no longer inert

### Requirement: User menu keyboard behaviour

The user menu button SHALL expose whether its panel is open, and Escape SHALL close the open panel and return focus to
the button.

#### Scenario: Open and close with the keyboard

- **WHEN** the user activates the user menu button and then presses Escape (`components/shell/AppShell.test.tsx`)
- **THEN** the button first has `aria-expanded="true"` with the panel's "Dark mode" or "Light mode" and "Log out"
  buttons present, and after Escape has `aria-expanded="false"`, the panel is gone and the button has focus

### Requirement: Status messages

Error banners of the console pages and of the setup wizard SHALL have the alert role. The progress panel of a running
model operation, the unsaved-changes bar of the settings and the page loading indicators SHALL be status messages with
text, and progress bars SHALL expose their value.

#### Scenario: Error banner

- **WHEN** the model list fails to load on the Models page (`pages/ModelsPage.test.tsx`)
- **THEN** an element with the alert role contains the error message

#### Scenario: Operation progress

- **WHEN** a tagging operation runs with 3 of 10 models done (`components/model-dashboard/OperationProgress.test.tsx`)
- **THEN** a status element contains "Tagging models" and a progress bar named "Models" has the value 30 of 100

#### Scenario: Unsaved changes

- **WHEN** two settings changes are pending (`components/settings/SaveBar.test.tsx`)
- **THEN** a status element contains "2 unsaved changes"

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

### Requirement: Theme choice controls dark styles

The console's dark styles SHALL follow the theme chosen in the user menu (the stored choice, else the system
preference), not the system preference alone.

#### Scenario: Class-based dark variant

- **WHEN** the console is built (`cd web/console && npm run build`)
- **THEN** `cat dist/assets/*.css | grep -c 'prefers-color-scheme'` prints `0` and
  `cat dist/assets/*.css | grep -c '\.dark'` prints `1`
