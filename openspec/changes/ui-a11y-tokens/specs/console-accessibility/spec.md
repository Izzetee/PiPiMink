# Spec Delta: console-accessibility

## Purpose

Keeps the admin console readable and operable for people with low vision and for keyboard and screen-reader users:
contrast of the colour roles, of the text, field borders and switch tracks in the code, a visible focus indicator,
named toggle switches and a theme choice that applies, each checked by a test.

## ADDED Requirements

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
- **THEN** it prints `7`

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
