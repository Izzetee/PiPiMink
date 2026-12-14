# Spec Delta: brand-assets

## Purpose

Defines the PiPiMink brand asset set (logo, symbol, app icon, favicon set, social preview): which files exist, which
rules every vector file follows, which colours and contrast it must meet, how the raster sizes are produced and where
the console, README and docs use the assets.

## ADDED Requirements

### Requirement: Approved design before the build

The build SHALL start only when this change's `design.md` holds a line `design: approved <frame ids>` given by the owner
and `openspec/changes/brand-2/assets/` holds the seven approved SVG sources named in design D4. The design step SHALL
run through `design-iteration` with the owner and SHALL not be done by the build.

#### Scenario: Gate check

- **WHEN** the build starts
- **THEN** after `git fetch origin main`, `git show origin/main:openspec/changes/brand-2/design.md | grep -c '^design:
  approved '` prints `1` and `git ls-tree --name-only origin/main openspec/changes/brand-2/assets/ | grep -c '\.svg$'`
  prints `7` and `git log origin/main --format='%ae%n%B' -G'^design: approved ' -- openspec/changes/brand-2/design.md`
  lists at least one commit while `grep -c '@dark-factory\.localhost'` on that output prints `0` (a line that came in
  through a DF pull request carries persona trailers and fails the gate); the gate reads `origin/main`, not the working
  tree; otherwise the build stops with `BLOCKED`

### Requirement: Brand asset set

The repository SHALL hold the SVG sources in `assets/brand/`, the PNG sizes in `assets/brand/png/`,
`assets/brand/favicon.ico` and the console copies in `web/console/public/` exactly as design D4 lists them, with the
listed pixel sizes, the ICO holding 16, 32 and 48 px entries, every SVG at most 20 KiB (social preview 100 KiB) and the
social preview PNG below 1 MB.

#### Scenario: Files and sizes

- **WHEN** `web/console/src/brand.test.ts` reads the D4 table
- **THEN** every listed file exists, each PNG's header has the listed width and height, the ICO directory lists 16, 32
  and 48, and the size limits hold

### Requirement: Safe vector files

Every brand SVG SHALL have a `viewBox` and a `title` as first child and use only the elements and attributes design D5
allows: no `script`, `style`, `text`, `foreignObject` or `image` element, no event attribute, no `class` or `style`
attribute, no reference outside the file, no gradient and no opacity below 1.

#### Scenario: Clean file passes

- **WHEN** the test checks every file of `assets/brand/` and a clean fixture
- **THEN** each passes

#### Scenario: Unsafe fixtures fail

- **WHEN** the test checks fixtures with a `script` element, an `onload` attribute, `href="https://example.com/x"`, a
  `text` element, a `style` attribute, a `linearGradient` and `fill-opacity="0.5"`
- **THEN** each fails with the file and the offending element or attribute named

### Requirement: Token colours only

Every `fill` and `stroke` of a brand SVG SHALL be `none` or a `#rrggbb` value within one 8-bit step per channel of a
design token colour: a step of the `brand`, `primary`, `secondary` or neutral palette of `colors.json`, white or black.

#### Scenario: Off-token colour

- **WHEN** the test checks a fixture whose symbol uses `#123456` while no token colour is within one step of it
- **THEN** it fails and names the file and the colour

### Requirement: Brand contrast

Against each background design D6 lists for a file, every fill of its `symbol` group SHALL reach at least 3:1 and every
fill of its `wordmark` and `tagline` groups at least 4.5:1, computed with the WCAG relative luminance method of
`product/design-system/contrast.md`. Files with their own background SHALL draw it as a `background` rectangle covering
the `viewBox`.

#### Scenario: Approved assets pass

- **WHEN** the test computes every pair of the D6 table
- **THEN** every ratio meets its minimum

#### Scenario: Failing pair named

- **WHEN** a fixture places a wordmark fill of 4.4:1 on its background
- **THEN** the test fails naming the file, group, background and the ratio with two decimals

### Requirement: Reproducible raster set

`npm run brand` in `web/console` SHALL render every PNG of design D4 from the SVG sources, write `favicon.ico` from the
16, 32 and 48 px renders and copy the console files, deterministically: running it on a clean checkout SHALL change no
file.

#### Scenario: Up to date

- **WHEN** `cd web/console && npm ci && npm run brand` runs on the build branch on the reference platform, the DF
  sandbox (`linux/amd64`)
- **THEN** `git status --porcelain -- assets/brand web/console/public` prints nothing

### Requirement: Console uses the brand assets

The console SHALL link `favicon.ico` (`sizes="any"`), `favicon.svg` (`type="image/svg+xml"`) and `apple-touch-icon.png`
under `/console/`, and the shell SHALL show the symbol in its light variant in the light theme and its dark variant in
the dark theme, with an empty `alt` where the visible text "PiPiMink" sits next to it.

#### Scenario: Index links

- **WHEN** the test reads `web/console/index.html`
- **THEN** it holds the three links and no reference to `pipimink_square_small_split.png`

#### Scenario: Shell logo

- **WHEN** `AppShell` renders (`web/console/src/components/shell/AppShell.test.tsx`; jsdom applies no Tailwind CSS, so
  the visible variant per theme is part of the manual check)
- **THEN** each of its logo places holds `logo-symbol-light.svg` with the class `dark:hidden` and `logo-symbol-dark.svg`
  with the classes `hidden` and `dark:block`, every logo image has `alt=""`, and the name "PiPiMink" is read once per
  place

### Requirement: README and docs use the brand assets

The README header SHALL be a `picture` with a `source` for `(prefers-color-scheme: dark)` pointing to
`assets/brand/logo-dark.svg` and an `img` of `assets/brand/logo-light.svg` with `alt="PiPiMink"`. No file outside
`openspec/` SHALL reference a removed image, and `TRADEMARKS.md` SHALL name `assets/brand/` and the console copies.

#### Scenario: README header

- **WHEN** the test reads `README.md`
- **THEN** the first block is that `picture` and markdownlint passes on it

#### Scenario: No stale references

- **WHEN** `git grep -c -e pipimink_cropped -e pipimink_square -- ':!openspec'` runs after the build
- **THEN** it prints nothing
