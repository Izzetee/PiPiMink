# Spec Delta: design-os

## MODIFIED Requirements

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
