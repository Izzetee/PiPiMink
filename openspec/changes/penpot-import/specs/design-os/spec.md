# Spec Delta: design-os

## ADDED Requirements

### Requirement: Penpot colours mirror the colour tokens

The local library of the Penpot file `PiPiMink UI` SHALL hold exactly one colour per colour role and theme
(`<theme>/<role>`) and per status colour, theme and key (`<theme>/<status>.<key>`) of
`product/design-system/colors.json`, with the token's sRGB value and opacity, and no other colour in the groups `light`
and `dark`. The read-only drift count described in `product/design-system/penpot.md` checks this.

#### Scenario: Current tokens

- **WHEN** `ux-designer` runs the read-only drift count against the current `colors.json`
- **THEN** it reports `colors expected=64 missing=0 extra=0 value=0`

#### Scenario: Role missing in Penpot

- **WHEN** `colors.json` gains a role that the Penpot library lacks
- **THEN** the drift count reports `missing=1` and names the colour, for example `light/newRole`

#### Scenario: Value changed in Penpot only

- **WHEN** a library colour's value differs from its token by more than one step per 8-bit channel or in opacity
- **THEN** the drift count reports `value=1` and names the colour

### Requirement: Penpot typographies mirror the type scale

The local library SHALL hold one typography per type step and weight of `product/design-system/typography.json` in the
sans family (`sans/<step>/<weight>`) and one per step in the mono family at weight normal (`mono/<step>`), with the
token's family, size, weight and line height, and no other typography in the groups `sans` and `mono`.

#### Scenario: Current type scale

- **WHEN** `ux-designer` runs the read-only drift count against the current `typography.json`
- **THEN** it reports `typographies expected=40 missing=0 extra=0 value=0`

#### Scenario: Font changed in Penpot only

- **WHEN** a library typography uses a family other than the token's (`Inter` or `JetBrains Mono`)
- **THEN** the drift count reports `value=1` and names the typography

### Requirement: Library components use only library assets

The library SHALL hold every component of the list in `product/design-system/penpot.md`, and every fill, stroke and
text of those components SHALL refer to a library colour or typography. Focus variants SHALL draw a solid 2 px outline
in the `focusRing` colour, as the console does.

#### Scenario: Component list complete

- **WHEN** the drift count runs against the component list of `penpot.md`
- **THEN** it reports `components expected=35 missing=0 extra=0`

#### Scenario: No unlinked styles

- **WHEN** the unlinked count runs on the library boards
- **THEN** it reports `unlinked fills=0 strokes=0 texts=0`

### Requirement: Console frames from the library

The design page SHALL hold frames of the shell (desktop sidebar and open mobile drawer, light and dark), of the main
screen of each of the seven sections in the light theme and of the model dashboard in the dark theme, built from
library component instances, colours and typographies only, showing the console's current labels and order.

#### Scenario: Frame set

- **WHEN** the drift count lists the frames of the page `wip/penpot-import` (before the owner moves them)
- **THEN** it reports `frames=12` (boards named `shell/…` or `screen/…`) and `unlinked fills=0 strokes=0 texts=0`

#### Scenario: Contrast of the frames

- **WHEN** `a11y-reviewer` checks the text and background colour pairs that `ux-designer` lists for the frames
- **THEN** every pair is a row of `product/design-system/contrast.md` that meets its minimum, or the review reports it
  as a finding

### Requirement: Design OS is the source of the tokens

A colour or type token SHALL change in `product/design-system/` first, through an OpenSpec change; the Penpot library
follows it in a later design session. A change made in Penpot alone SHALL count as drift.

#### Scenario: Token changed in Design OS

- **WHEN** a merged change alters a role in `colors.json` and the library is not updated yet
- **THEN** the next drift count reports `value=1` for that colour, and the design session updates the Penpot colour,
  never the token
