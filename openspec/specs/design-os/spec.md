# design-os Specification

## Purpose

Keeps a reviewed product and design description of the console in the repository, in the Design OS layout, and checks
mechanically that it matches the console code and theme, so specs and designers can cite it.

## Requirements

### Requirement: Product overview and data model

The repository SHALL hold `product/product-overview.md`, `product/product-roadmap.md` and
`product/data-model/data-model.md`, each with at least one level-two heading.

#### Scenario: Core files present

- **WHEN** the Design OS consistency test runs (`cd web/console && npx vitest run src/design-os.test.ts`)
- **THEN** it passes the check that the three files exist and each has a level-two heading

### Requirement: One section per console area

Every top-level console route SHALL map to exactly one section directory under `product/sections/` that contains a
`spec.md`, and every section directory SHALL map to at least one route or to the setup and login screens.

#### Scenario: New route without a section

- **WHEN** a route is added to the console router and no section maps to it
- **THEN** the Design OS consistency test fails and names the route

#### Scenario: Current console

- **WHEN** the test runs against the current routes `models`, `providers`, `config`, `settings`, `analytics`, `users`
  and the setup and login screens
- **THEN** it passes with the sections `model-dashboard`, `provider-management`, `config-and-benchmarks`, `settings`,
  `analytics`, `auth` and `setup`

### Requirement: Section spec content

Each section `spec.md` SHALL contain the headings `## Purpose`, `## User flows`, `## UI elements`, `## States`,
`## API` and `## Accessibility`.

#### Scenario: Missing heading

- **WHEN** a section spec lacks `## States`
- **THEN** the Design OS consistency test fails and names the file and the heading

#### Scenario: Named type files exist

- **WHEN** a section spec names a console type file under `## API` (a path matching `web/console/src/types/[a-z-]+\.ts`)
  that does not exist
- **THEN** the Design OS consistency test fails and names the section and the path

### Requirement: Design tokens match the theme

`product/design-system/colors.json` and `typography.json` SHALL name the palettes and fonts that the console theme
uses, and each `--color-primary-*` and `--color-secondary-*` value in `web/console/src/app.css` SHALL equal Tailwind's
value of the named palette at the same step.

#### Scenario: Palette drift

- **WHEN** `colors.json` says `"primary": "indigo"` and `app.css` defines `--color-primary-500` with a value different
  from Tailwind's `--color-indigo-500`
- **THEN** the Design OS consistency test fails and names the token

#### Scenario: Fonts

- **WHEN** the test compares `typography.json` with the `--font-sans` and `--font-mono` values of `app.css`
- **THEN** the first family names match (`Inter`, `JetBrains Mono`)

### Requirement: Penpot colours mirror the colour tokens

The local library of the Penpot file `PiPiMink UI` SHALL hold exactly one colour per colour role and theme
(`<theme>/<role>`) and per status colour, theme and key (`<theme>/<status>.<key>`) of
`product/design-system/colors.json`, with the token's sRGB value and opacity, and no other colour in the groups `light`
and `dark`. The read-only drift count described in `product/design-system/penpot.md` checks this.

#### Scenario: Current tokens

- **WHEN** `ux-designer` runs the read-only drift count against the current `colors.json`
- **THEN** it reports `drift: colors expected=64 present=64 missing=0 extra=0 value=0`

#### Scenario: Role missing in Penpot

- **WHEN** `colors.json` gains a role that the Penpot library lacks
- **THEN** the drift count reports `missing=1` for colours and `handoff.md` names the colour under `## Count names`,
  for example `light/newRole`

#### Scenario: Value changed in Penpot only

- **WHEN** a library colour's value differs from its token by more than one step per 8-bit channel or in opacity
- **THEN** the drift count reports `value=1` for colours and `handoff.md` names the colour under `## Count names`

### Requirement: Penpot typographies mirror the type scale

The local library SHALL hold one typography per type step and weight of `product/design-system/typography.json` in the
sans family (`sans/<step>/<weight>`) and one per step in the mono family at weight normal (`mono/<step>`), with the
token's family, size, weight and line height, and no other typography in the groups `sans` and `mono`.

#### Scenario: Current type scale

- **WHEN** `ux-designer` runs the read-only drift count against the current `typography.json`
- **THEN** it reports `drift: typographies expected=40 present=40 missing=0 extra=0 value=0`

#### Scenario: Font changed in Penpot only

- **WHEN** a library typography uses a family other than the token's (`Inter` or `JetBrains Mono`)
- **THEN** the drift count reports `value=1` for typographies and `handoff.md` names the typography under
  `## Count names`

### Requirement: Library components use only library assets

The library SHALL hold every component of the list in `product/design-system/penpot.md` and one `Icon/<Name>`
component per `lucide-react` icon that the console imports outside tests, and every fill, stroke and text of those
components SHALL refer to a library colour or typography. Focus variants SHALL draw a solid 2 px outline in the
`focusRing` colour, as the console does.

#### Scenario: Component list complete

- **WHEN** the drift count runs against the component list of `penpot.md`
- **THEN** it reports `drift: components expected=51 present=51 missing=0 extra=0`

#### Scenario: Component list in the docs

- **WHEN** ``grep -cE '^\| `[A-Z][A-Za-z]*/' product/design-system/penpot.md`` runs
- **THEN** it prints `51`, and ``grep -cE '^\| `Input/(Select|Disabled|Error)`' product/design-system/penpot.md``
  prints `0`

#### Scenario: Replaced component left in the library

- **WHEN** `Input/Select`, which `penpot.md` lists as replaced by `Select/Default`, is still a component of the library
- **THEN** the drift count reports `extra=1` for components and `handoff.md` names `Input/Select` under
  `## Count names`

#### Scenario: Icons complete

- **WHEN** the icon command of `penpot.md` prints `<i>` and the drift count runs
- **THEN** it reports `drift: icons expected=<i> present=<i> missing=0 extra=0`

#### Scenario: No unlinked styles

- **WHEN** the unlinked count runs on the library boards
- **THEN** it reports `unlinked: scope=library fills=0 strokes=0 texts=0`, where `texts` counts the texts whose font
  attributes (family, size, weight, line height, letter spacing), in any of their ranges, match no library typography:
  a named substitute for the typography link, because the Penpot plugin API returns no typography reference on `Text`
  or `TextRange`

### Requirement: Console frames from the library

The design page SHALL hold exactly the console frames that `product/design-system/penpot.md` lists, each name once,
built from library component instances, colours and typographies only, each containing the component instances the
change's design requires for it, and showing the console's current labels, order and default state.

#### Scenario: Frame list in the docs

- **WHEN** ``grep -cE '^\| `(shell|screen)/' product/design-system/penpot.md`` runs
- **THEN** it prints `18`

#### Scenario: Frame set

- **WHEN** the count lines run on the page `wip/penpot-sync-a11y` (before the owner moves the frames)
- **THEN** they report `frames: expected=18 present=18 missing=0 extra=0 duplicate=0`, `reuse: expected=68 missing=0`
  and `unlinked: scope=frames fills=0 strokes=0 texts=0`, with `texts` counted as in the scenario "No unlinked styles"

#### Scenario: Duplicate frame name

- **WHEN** two boards on the page are named `screen/models/light`
- **THEN** the frame line reports `duplicate=1` and the run's checks fail

#### Scenario: Shell drawn without its component

- **WHEN** a section frame shows a sidebar drawn from plain shapes instead of an instance of `Shell/Sidebar-Collapsed`
- **THEN** the reuse line reports `missing=1` and `handoff.md` names the frame and the component under `## Count names`

#### Scenario: Contrast of the frames

- **WHEN** `a11y-reviewer` checks the text and background colour pairs that `ux-designer` lists for the frames
- **THEN** every pair is a row of `product/design-system/contrast.md` that meets its minimum, or the review reports it
  as a finding

### Requirement: Design OS is the source of the tokens

A colour or type token SHALL change in `product/design-system/` first, through an OpenSpec change; the Penpot library
follows it in a later design session that names the affected colours or typographies for maintenance. A change made in
Penpot alone SHALL count as drift.

#### Scenario: Token changed in Design OS

- **WHEN** a merged change alters a role in `colors.json` and the library is not updated yet
- **THEN** the next drift count reports `value=1` for colours, and the design session updates the Penpot colour, never
  the token
