# Spec Delta: console-accessibility

## ADDED Requirements

### Requirement: Automated rule check of the 2.0 screens

Each page of console 2.0 (Gateway, Routing, Models, Analytics, Setup steps, and the restyled pages) SHALL render in
Vitest in the light and the dark theme without an `axe-core` violation of the rule tags `wcag2a`, `wcag2aa`, `wcag21a`,
`wcag21aa` and `wcag22aa` (colour contrast excepted: jsdom computes no colours; the Design OS scan checks it).

#### Scenario: Pages pass

- **WHEN** `web/console/src/a11y.test.tsx` renders each page with mocked API answers for its loaded, empty and error
  state
- **THEN** `axe` reports no violation

#### Scenario: Rule check catches a defect

- **WHEN** the same helper renders a fixture with an unnamed button and an input without a label
- **THEN** it reports the rules `button-name` and `label`

### Requirement: Status messages of gateway and routing actions

The results of refresh, save, delete, generate, copy, preview, import and export on the Gateway and Routing pages SHALL
be announced by a status element that stays mounted while the page is shown; their failures SHALL be shown in an
element with the alert role; the no-decisions warning SHALL be a status message with text.

#### Scenario: Save announced

- **WHEN** a profile save succeeds and then one fails
- **THEN** the status element contains the success text, then an element with the alert role contains the error
  (`web/console/src/components/routing-profiles/ProfileEditor.test.tsx`)

### Requirement: Keyboard-reachable snippet

The generated YAML SHALL be in a region with an accessible name that is focusable (`tabindex="0"`) when it can scroll,
wraps no line, and the copy button SHALL be reachable by keyboard right after it.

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
