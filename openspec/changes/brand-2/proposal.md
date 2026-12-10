# Proposal: brand-2 (plan only, design first)

## Why

Issue #152 plans PiPiMink 2.0 with a new console. The current brand is a set of raster images (`assets/pipimink_*.png`,
a single PNG as console favicon and sidebar logo) with no vector source, no dark variant, no app icon or favicon sizes,
no social preview and no contrast rule. Console 2.0 (P4b `console-2`) is designed on top of the brand, so the brand
comes first. This change plans a new PiPiMink logo and icon set (wordmark and symbol, light and dark, app icon, favicon
set, social preview) that meets WCAG contrast, is delivered as checked SVG with generated PNG sizes, and replaces the old
images in the console, README and docs.

**The design step is not part of the autonomous build.** It is an owner-attended Penpot run through the repository's
`design-iteration` skill (brief, design plan, owner "Start", `ux-designer` with a library grant line, exports,
`reviewer` and `a11y-reviewer` per round, owner `design: approved <frame ids>`), followed by an update of this change
that adds the approved frame ids and the approved vector sources. Only then does the later, separately run autonomous
build project wire the assets in from this change.

## What Changes

- **Design (owner-attended, before the build)**: page `wip/brand-2` of the Penpot file `PiPiMink UI`; six library
  components `Logo/Light`, `Logo/Dark`, `Logo/SymbolLight`, `Logo/SymbolDark`, `Logo/AppIcon`, `Logo/Favicon` and the
  brand colours as library colours `brand/<step>`, under a `library:` grant line of this change; boards for the social
  preview and for the logo in the console shell and in the README (light and dark); a11y review per round.
- **Vector sources**: after approval the designer's handoff carries each component's SVG markup as text; this change is
  updated with the sources under `openspec/changes/brand-2/assets/` (owner question Q1).
- **Build**: sanitised SVGs in `assets/brand/`, a reproducible render script for the PNG sizes and `favicon.ico`, the
  favicon set and app icons in `web/console/public/`, the console shell logo (light and dark), the README header as a
  `picture` with a dark variant, brand colours as design tokens (`brand` palette in `colors.json` and `app.css`), the
  Penpot docs (`penpot.md` component list and brand colour count), `TRADEMARKS.md` paths, removal of the old PNGs
  (owner question Q2).
- **Checks**: a Vitest test validates every SVG (allowed elements and attributes, no script, no external reference, no
  text element), its colours (token colours only), its contrast (graphics at least 3:1, text at least 4.5:1 against
  each intended background), every PNG size and the ICO entries, and the references in the console and README.

## Capabilities

### New Capabilities

- `brand-assets`: the brand asset set, its vector rules, colours and contrast, the generated raster set and where the
  console, README and docs use it, gated on the approved design.

### Modified Capabilities

- `design-os`: the brand palette joins the design tokens; the Penpot library gains brand colours and the six logo
  components (component list 51 → 57).
- `console-accessibility`: the contrast scan resolves `primary`, `secondary` and `brand` palette classes instead of
  skipping them.

## Impact

- This change: planning artifacts only (the update after the design adds the approved SVG sources as files of this
  change).
- Later build: new `assets/brand/` (SVG sources, `png/`, `favicon.ico`), `web/console/public/` (favicon set, app icons,
  symbol SVGs), `web/console/index.html` (icon links), `web/console/src/components/shell/AppShell.tsx` (three logo
  images), `web/console/src/app.css` (`--color-brand-*`), `product/design-system/colors.json` (`brand`),
  `product/design-system/penpot.md`, `web/console/src/design-os.test.ts` (brand palette, token palette classes in
  the contrast scan), new
  `web/console/src/brand.test.ts`, new `web/console/scripts/render-brand.mjs` and `npm run brand`,
  `web/console/package.json` and lockfile (one dev dependency, Q1), `README.md`, `.markdownlint.json` (allow `picture`
  and `source`), `TRADEMARKS.md`, `CHANGELOG.md`; deletion of `assets/pipimink_cropped_1.png`,
  `assets/pipimink_cropped_2.png`, `assets/pipimink_square_medium_split.png`, `assets/pipimink_square_small_split.png`
  and `web/console/public/pipimink_square_small_split.png` (Q2).
- Database schema: none. HTTP API: none (the console serves the new files under `/console/`). Environment variable
  names: none. `providers.json` fields: none. Docker image: none beyond the console files embedded in the binary.
- Console: the look changes (logo in the shell, favicon); designed in Penpot first (this change's design step).
- Repository settings: the social preview image is uploaded by the owner (Handoff); agents never change settings.

## Out of scope

- The console redesign itself (P4b `console-2`), logos in the login and setup screens (P4b places them), marketing
  material, animated logos, a font for the wordmark (it is outlined), trademark policy changes beyond the asset paths,
  a web app manifest.
- Any Penpot work by the autonomous build; any Penpot export written into the repository by an agent.
