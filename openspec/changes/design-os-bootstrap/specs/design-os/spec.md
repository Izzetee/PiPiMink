# Spec Delta: design-os

## Purpose

Keeps a reviewed product and design description of the console in the repository, in the Design OS layout, and checks
mechanically that it matches the console code and theme, so specs and designers can cite it.

## ADDED Requirements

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
