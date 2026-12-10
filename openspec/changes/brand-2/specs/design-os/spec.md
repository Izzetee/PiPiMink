# Spec Delta: design-os

## MODIFIED Requirements

### Requirement: Design tokens match the theme

`product/design-system/colors.json` and `typography.json` SHALL name the palettes and fonts that the console theme
uses, and each `--color-primary-*`, `--color-secondary-*` and `--color-brand-*` value in `web/console/src/app.css` SHALL
equal Tailwind's value of the palette that `colors.json` names for `primary`, `secondary` and `brand` at the same step.

#### Scenario: Palette drift

- **WHEN** `colors.json` says `"primary": "indigo"` and `app.css` defines `--color-primary-500` with a value different
  from Tailwind's `--color-indigo-500`
- **THEN** the Design OS consistency test fails and names the token

#### Scenario: Brand palette drift

- **WHEN** `colors.json` names a `brand` palette and `app.css` defines a `--color-brand-*` step whose value differs from
  that Tailwind palette's step, or defines no `--color-brand-*` step at all
- **THEN** the Design OS consistency test fails and names the token or the missing palette

#### Scenario: Fonts

- **WHEN** the test compares `typography.json` with the `--font-sans` and `--font-mono` values of `app.css`
- **THEN** the first family names match (`Inter`, `JetBrains Mono`)

### Requirement: Library components use only library assets

The library SHALL hold every component of the list in `product/design-system/penpot.md`, including the six `Logo/`
brand components, and one `Icon/<Name>` component per `lucide-react` icon that the console imports outside tests, and
every fill, stroke and text of those components SHALL refer to a library colour or typography. Focus variants SHALL
draw a solid 2 px outline in the `focusRing` colour, as the console does.

#### Scenario: Component list complete

- **WHEN** the drift count runs against the component list of `penpot.md`
- **THEN** it reports `drift: components expected=57 present=57 missing=0 extra=0`

#### Scenario: Component list in the docs

- **WHEN** ``grep -cE '^\| `[A-Z][A-Za-z]*/' product/design-system/penpot.md`` runs
- **THEN** it prints `57`, ``grep -cE '^\| `Logo/' product/design-system/penpot.md`` prints `6`, and
  ``grep -cE '^\| `Input/(Select|Disabled|Error)`' product/design-system/penpot.md`` prints `0`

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

## ADDED Requirements

### Requirement: Penpot brand colours mirror the brand palette

The library SHALL hold exactly one colour `brand/<step>` per `--color-brand-<step>` token of `web/console/src/app.css`,
with the token's sRGB value, and no other colour in the group `brand`. The read-only drift count of
`product/design-system/penpot.md` SHALL report it as `drift: brand expected=<n> present=<n> missing=0 extra=0 value=0`.

#### Scenario: Brand count

- **WHEN** `grep -c -- '--color-brand-' web/console/src/app.css` prints `<n>` and the drift count runs
- **THEN** it reports `drift: brand expected=<n> present=<n> missing=0 extra=0 value=0`

#### Scenario: Brand count documented

- **WHEN** `grep -c 'drift: brand' product/design-system/penpot.md` runs
- **THEN** it prints at least `1`
