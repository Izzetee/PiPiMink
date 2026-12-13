# Design: brand-2 (plan only, design first)

## Context

See proposal.md for the why. This change is **plan only** and **design first**:

1. **Design step (owner-attended, not part of the autonomous build)**: the orchestrator runs
   `/skill:design-iteration brand-2` with the owner, using the brief below (D2) as `.plans/brand-2/design/brief.md`.
2. **Update of this change** (`openspec-update-change`, planner): after the owner's `design: approved <frame ids>`,
   the approved line goes into "Approval" below, the approved SVG sources into `openspec/changes/brand-2/assets/`, the
   brand palette name into D3, and any count change into the library line (D1). Committed as
   `docs(openspec): approved design for brand-2`.
3. **Build (autonomous, later)**: works from this change alone, starting with the gate of D8.

State the build starts from:

- Images: `assets/pipimink_cropped_1.png` (README header, `alt="PiPiMink"`, width 400), `assets/pipimink_cropped_2.png`,
  `assets/pipimink_square_medium_split.png`, `assets/pipimink_square_small_split.png` (unused), and
  `web/console/public/pipimink_square_small_split.png` (console favicon in `index.html` and three `img` elements in
  `web/console/src/components/shell/AppShell.tsx`: desktop sidebar `w-8 h-8`, the mobile drawer and the mobile header
  `w-6 h-6`, each `alt="PiPiMink"` next to the visible text "PiPiMink").
- Tokens: `product/design-system/colors.json` (`primary` indigo, `secondary` amber, `neutral` slate, 22 roles per theme,
  status colours), the theme in `web/console/src/app.css`, contrast rules in `product/design-system/contrast.md`,
  Penpot library rules and counts in `product/design-system/penpot.md` (64 colours in `light` and `dark`, 51 components).
- `design-os.test.ts` checks `primary` and `secondary` palettes against Tailwind; `.markdownlint.json` allows the HTML
  elements `p`, `img`, `a`, `strong`, `br`.
- `TRADEMARKS.md` covers "the PiPiMink logo and visual assets in the `assets/` directory".
- The design rules: `AGENTS.md` "Design OS, OpenSpec and Penpot", `docs/agents.md` "Penpot", the spec
  `penpot-design-session` (grant line, marked assets, export only by the orchestrator, reviews after disconnect).

## Goals / Non-Goals

**Goals:** a recognisable mark that reads at 16 px; light and dark variants; WCAG contrast (graphics 3:1, lettering
4.5:1) proven by a test; vector sources that are safe to serve and embed; reproducible raster sizes; one place for brand
colours (tokens, Penpot library); the old raster images gone.

**Non-Goals:** the console redesign, login and setup logos, marketing material (see proposal, Out of scope).

## Decisions

### D1 Library grant (decided; counts confirmed by the design plan)

The designer creates the six components of D4 (`Logo/Light`, `Logo/Dark`, `Logo/SymbolLight`, `Logo/SymbolDark`,
`Logo/AppIcon`, `Logo/Favicon`) and one library colour per brand palette step (`brand/<step>`), marked with the slug.
The proposed line assumes four brand steps; the design plan confirms the number, and the planner updates the line
through `openspec-update-change` before step 2 ("Ask once") of `design-iteration` when it differs. The orchestrator
copies the line byte-identical, on a line of its own outside the brief, into every designer run of this slug and its
fix rounds, only after the owner's "Start" in the current session:

library: brand-2 colors=4 typographies=0 components=6

No `change=` part: no colour or typography of another slug changes. No typography is created (the wordmark is outlined).

### D2 Design brief (input of `design-iteration`)

- **Goal**: a new PiPiMink logo for 2.0: symbol plus wordmark "PiPiMink" (horizontal lock-up), the symbol alone, an
  app icon, a favicon, a social preview (1280 × 640) with wordmark and the tagline "The model router for AI gateways".
- **Users and places**: console sidebar and mobile header (light and dark), browser tabs, home-screen icons, the GitHub
  README (light and dark), the repository's social preview.
- **Constraints**: flat fills only (no gradient, shadow, opacity or blend); colours only from the design tokens (D3);
  lettering as vector paths (no font); the symbol recognisable at 16 px without the wordmark and without colour (its
  shape alone); the favicon and the app icon draw their own background, so they work on any tab or home-screen colour;
  contrast per D6; groups named `symbol`, `wordmark`, `tagline`, `background`.
- **Boards to approve** (their ids form the `design: approved` line): `brand/logo-light`, `brand/logo-dark`,
  `brand/symbol-light`, `brand/symbol-dark`, `brand/app-icon`, `brand/favicon` (with previews at 16, 32 and 48 px),
  `brand/social-preview`, `brand/usage/shell-light`, `brand/usage/shell-dark` (desktop sidebar and mobile header with
  the symbol in the existing `w-8` and `w-6` slots), `brand/usage/readme-light`, `brand/usage/readme-dark`.
- **Reviews per round**: `reviewer` (design) and `a11y-reviewer` from the exports, read-only: contrast pairs of D6, the
  16 px legibility, shape-only recognisability, clear space.
- **Handoff must contain**: per component its final SVG markup as text (D5 rules: `viewBox`, `title`, paths and shapes
  with `fill="#rrggbb"`, the named groups), the brand palette name and steps, clear space and minimum sizes (for the
  docs), the colour of every group per variant.

### D3 Brand colours as tokens (decided; owner question Q3)

Brand colours are steps of one Tailwind v4 palette named in `colors.json` as `"brand": "<palette>"` (the update writes
the approved palette here: **palette: pending design**). `app.css` defines `--color-brand-<step>` for each used step
with Tailwind's value (as `--color-primary-*` does). `design-os.test.ts` extends its palette check to `brand`, and its
`parseColour` maps the palette names `primary`, `secondary` and `brand` through `colors.json` to their Tailwind palette
before the lookup, so the contrast scan checks a class such as `text-brand-600` instead of skipping it (today such a
class resolves to no colour and is ignored without a warning; the console uses none yet).
`penpot.md` gets a "Brand colours" section: names `brand/<step>`, count command
`grep -c -- '--color-brand-' web/console/src/app.css`, drift line `drift: brand expected=<n> present=<n> missing=0
extra=0 value=0`, and the six `Logo/` rows in the component table (51 → 57). The neutral palette, white and black may
be used as well (outlines, backgrounds).

### D4 Files (normative)

Sources (approved SVG text, added to `openspec/changes/brand-2/assets/` by the update; the build copies them into
`assets/brand/` after sanitising per D5): `logo-light.svg`, `logo-dark.svg`, `symbol-light.svg`, `symbol-dark.svg`,
`app-icon.svg` (square), `favicon.svg` (square), `social-preview.svg` (`viewBox="0 0 1280 640"`).

Generated by `npm run brand` (D7):

| File | Pixel size |
| --- | --- |
| `assets/brand/png/logo-light-640.png`, `logo-dark-640.png` | 640 wide, height from the `viewBox` ratio, rounded |
| `assets/brand/png/symbol-light-512.png`, `symbol-dark-512.png` | 512 × 512 |
| `assets/brand/png/app-icon-180.png`, `-192`, `-512`, `-1024` | n × n |
| `assets/brand/png/favicon-16.png`, `-32`, `-48` | n × n (from `favicon.svg`) |
| `assets/brand/png/social-preview-1280x640.png` | 1280 × 640, below 1 MB |
| `assets/brand/favicon.ico` | ICO with PNG entries 16, 32, 48 |
| `web/console/public/favicon.svg`, `favicon.ico` | copies |
| `web/console/public/apple-touch-icon.png` | copy of `app-icon-180.png` |
| `web/console/public/icon-192.png`, `icon-512.png` | copies of the app icon sizes |
| `web/console/public/logo-symbol-light.svg`, `logo-symbol-dark.svg` | copies of the symbol SVGs |

### D5 Vector rules (normative)

Allowed elements: `svg`, `title`, `desc`, `g`, `path`, `rect`, `circle`, `ellipse`, `polygon`, `defs`, `clipPath`.
Allowed attributes: `xmlns`, `viewBox`, `width`, `height`, `id`, `d`, `x`, `y`, `rx`, `ry`, `cx`, `cy`, `r`, `points`,
`transform`, `fill`, `fill-rule`, `clip-rule`, `clip-path` (only `url(#<id>)` of a `clipPath` in the file), `stroke`,
`stroke-width`, `stroke-linecap`, `stroke-linejoin`, `role` (`img` on the root), `aria-labelledby` (the title id).
`id` values: `symbol`, `wordmark`, `tagline`, `background`, the title id and `clipPath` ids. `fill` and `stroke`:
`none` or `#rrggbb` (lower case). The root holds `role="img"` and `aria-labelledby` pointing at a `title` with the text
`PiPiMink` (social preview: `PiPiMink – The model router for AI gateways`). Sanitising may remove editor attributes and
ids, merge groups and convert colours to `#rrggbb`; it never changes geometry or colour values.

### D6 Contrast table (normative)

Backgrounds named by role resolve through `colors.json` and the Tailwind theme as `design-os.test.ts` does; GitHub's
README backgrounds are `#ffffff` and `#0d1117`.

| File | Backgrounds | `symbol` | `wordmark`, `tagline` |
| --- | --- | --- | --- |
| `logo-light.svg` | light `surface`, light `page`, `#ffffff` | ≥ 3 | ≥ 4.5 |
| `logo-dark.svg` | dark `page`, dark `surface`, `#0d1117` | ≥ 3 | ≥ 4.5 |
| `symbol-light.svg` | light `surface`, light `page` | ≥ 3 | – |
| `symbol-dark.svg` | dark `page`, dark `surface` | ≥ 3 | – |
| `app-icon.svg`, `favicon.svg` | own `background` | ≥ 3 | – |
| `social-preview.svg` | own `background` | ≥ 3 | ≥ 4.5 |

Every fill colour inside the group is checked against every background of its row (strict: no inner-detail exception).

### D7 Render script (decided; tool is owner question Q1)

`web/console/scripts/render-brand.mjs`, run by `npm run brand` (`"brand": "node scripts/render-brand.mjs"`):
renders with `@resvg/resvg-js` (new devDependency, pinned by `package-lock.json`; default options, no system fonts,
`fitTo` width), writes the PNGs of D4, writes `favicon.ico` itself (ICONDIR header, three ICONDIRENTRY records, the
PNG bytes; entries in ascending size), copies the console files, and prints one line per file with its size. The script
reads only `assets/brand/*.svg` and writes only the D4 paths.

### D8 Build gate and wiring (decided)

- Gate: spec "Approved design before the build".
- `web/console/index.html`: replace the PNG icon link by
  `<link rel="icon" href="/console/favicon.ico" sizes="any" />`,
  `<link rel="icon" href="/console/favicon.svg" type="image/svg+xml" />`,
  `<link rel="apple-touch-icon" href="/console/apple-touch-icon.png" />`.
- `AppShell.tsx`: each of the three places renders two images of the same size class as today,
  `/console/logo-symbol-light.svg` with `dark:hidden` and `/console/logo-symbol-dark.svg` with `hidden dark:block`, both
  `alt=""` (the visible "PiPiMink" text names the place). `AppShell.test.tsx` gains the "Shell logo" scenario, which
  asserts the classes and `alt` values (jsdom applies no Tailwind CSS); the visible variant per theme is checked by hand
  (Handoff).
- `README.md`: first block

  ```html
  <p align="center">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="assets/brand/logo-dark.svg">
      <img src="assets/brand/logo-light.svg" alt="PiPiMink" width="400">
    </picture>
  </p>
  ```

  and `.markdownlint.json` adds `picture` and `source` to `MD033.allowed_elements`.
- `TRADEMARKS.md`: "the `assets/` directory, including `assets/brand/`, and their copies in `web/console/public/`".
- Deletions (Q2): the five old PNGs of the Context list.
- `CHANGELOG.md` under `[Unreleased]`: new logo and icon set.

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `web/console/src/brand.test.ts` (new; jsdom `DOMParser`, PNG header and ICO directory read with `node:fs`) | D4 files and sizes, D5 rules incl. unsafe fixtures in `web/console/src/__fixtures__/brand/`, token colours, D6 contrast incl. the failing fixture, `index.html` links, `README.md` header |
| `web/console/src/components/shell/AppShell.test.tsx` (extended) | spec "Shell logo" |
| `web/console/src/design-os.test.ts` (extended) | brand palette check, token palette classes in the contrast scan with the failing `text-brand-300` fixture |
| command | `npm run brand` leaves `git status --porcelain -- assets/brand web/console/public` empty |

## Owner decisions (plan gate)

The specs are written for the recommended option of each.

- **Q1 Vector source and rendering**: (A, recommended) the designer returns each component's SVG markup as text in the
  handoff, the update adds it to this change, the build sanitises it and renders PNG and ICO with `@resvg/resvg-js` (a
  new console dev dependency); (B) the owner exports SVG and PNG files from Penpot himself into
  `openspec/changes/brand-2/assets/`, the build only checks and wires them (no new dependency, no render script).
- **Q2 Old images**: (A, recommended) delete the five old PNGs once nothing references them; (B) keep them under
  `assets/legacy/`.
- **Q3 Brand colours**: (A, recommended) steps of one Tailwind v4 palette, checked like `primary` and `secondary`;
  (B) a custom OKLCH palette (the token test then checks only `app.css` against `colors.json`; spec lines on Tailwind
  equality change).

## Risks / Trade-offs

- [Penpot markup of text or effects is not plain SVG] → lettering is outlined in Penpot before handoff; D5 forbids
  `text`, gradients and opacity; option Q1 B as fallback.
- [Raster output of the renderer may differ across platforms] → the DF sandbox (`linux/amd64`) is the reference platform for
  the up-to-date check; a run on macOS may differ and is not committed; the test checks sizes, not pixels.
- [Strict contrast for every symbol fill limits the design] → deliberate: the symbol must stand at 16 px and in both
  themes; the a11y review checks it before approval.
- [The design step needs the owner and the Penpot endpoint] → the build waits; nothing else in 2.0 waits except
  `console-2`.

## Migration Plan

No data or configuration changes. Browsers may cache the old favicon. Rollback: revert the PR (the old PNGs return
with it).

## Approval

Filled by the update after the design step: `design: approved <frame ids> (owner <UTC>)`.

- Plan gate: Q1 A (SVG source, the build renders PNG and ICO), Q2 A (delete the old PNGs), Q3 A (a Tailwind palette):
  orchestrator recommendation, confirmed by the owner 2026-12-10T12:24Z.
- Plan review round 1 folded in: token palette classes in the contrast scan (D3, `console-accessibility` delta), shell
  logo test on classes with the visible variant checked by hand (D8).

## PR text

```markdown
Title: docs(openspec): plan brand-2 (plan only, design first)

## Description

Plan-only OpenSpec change `brand-2` for PiPiMink 2.0 (#152): a new logo and icon set (wordmark and symbol, light and
dark, app icon, favicon set, social preview) with WCAG contrast (graphics 3:1, lettering 4.5:1), delivered as checked
SVG with generated PNG and ICO sizes, brand colours as design tokens and in the Penpot library, wired into the console,
README and docs. Design first: an owner-attended Penpot run through `design-iteration` (library grant, a11y review,
owner approval) precedes the build and is not part of it. No code.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none in this PR (planned: new console static files in the embedded console)

## How Was This Tested?

openspec validate --all --strict; markdownlint; public text check and secret grep print 0.
```
