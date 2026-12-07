# Colour contrast of the colour roles

Contrast ratios of the colour roles in `colors.json` against the backgrounds they are used on, in both themes. The
tables are **checked by `web/console/src/design-os.test.ts`**: each row names roles (or raw Tailwind steps for the
inverse surfaces), the test resolves them from `colors.json`, computes the ratio from the Tailwind v4 OKLCH values
(`web/console/node_modules/tailwindcss/theme.css`, `web/console/src/app.css`) and fails when the `Colours` column, the
stated ratio (tolerance 0.01) or the minimum is not met, or when a required pair has no row.

Minimums (WCAG 2.2): 4.5:1 for text (1.4.3), 3:1 for the focus ring, field borders, switch tracks, the white
switch knob and the active navigation icon (1.4.11, 2.4.7); the `link` on `activeSurface` rows are that icon, `link`
text keeps 4.5:1. Method: OKLCH to linear sRGB (clamped), WCAG relative luminance; a translucent colour is
composited in sRGB over the background below it: a translucent background over the theme's `surface`, or, for raw steps
(the inverse surfaces), over the theme's `page`; translucent text over its background. A background written `<fill> on <base>` (a translucent step or role on a
named base, such as `indigo-50/80 on page`) is composited over that base.

`textMuted`, `textFaint` and `link` are not listed on `surfaceMuted` and `field`: they fail there (4.35 light, 3.94 and
3.32 dark). Muted text on those surfaces uses `textSecondary`.

## Light theme

| Foreground | Background | Colours | Ratio | Minimum |
| --- | --- | --- | --- | --- |
| `textStrong` | `page` | slate-900 on slate-50 | 17.05 | 4.5 |
| `textStrong` | `surface` | slate-900 on white | 17.84 | 4.5 |
| `text` | `page` | slate-800 on slate-50 | 14.00 | 4.5 |
| `text` | `surface` | slate-800 on white | 14.66 | 4.5 |
| `textSecondary` | `page` | slate-600 on slate-50 | 7.23 | 4.5 |
| `textSecondary` | `surface` | slate-600 on white | 7.56 | 4.5 |
| `textMuted` | `page` | slate-500 on slate-50 | 4.55 | 4.5 |
| `textMuted` | `surface` | slate-500 on white | 4.77 | 4.5 |
| `textFaint` | `page` | slate-500 on slate-50 | 4.55 | 4.5 |
| `textFaint` | `surface` | slate-500 on white | 4.77 | 4.5 |
| `link` | `page` | indigo-600 on slate-50 | 6.15 | 4.5 |
| `link` | `surface` | indigo-600 on white | 6.44 | 4.5 |
| `placeholder` | `page` | slate-500 on slate-50 | 4.55 | 4.5 |
| `placeholder` | `surface` | slate-500 on white | 4.77 | 4.5 |
| `textStrong` | `surfaceMuted` | slate-900 on slate-100 | 16.28 | 4.5 |
| `textStrong` | `field` | slate-900 on slate-50 | 17.05 | 4.5 |
| `text` | `surfaceMuted` | slate-800 on slate-100 | 13.37 | 4.5 |
| `text` | `field` | slate-800 on slate-50 | 14.00 | 4.5 |
| `textSecondary` | `surfaceMuted` | slate-600 on slate-100 | 6.90 | 4.5 |
| `textSecondary` | `field` | slate-600 on slate-50 | 7.23 | 4.5 |
| `placeholder` | `field` | slate-500 on slate-50 | 4.55 | 4.5 |
| `activeText` | `activeSurface` | indigo-700 on indigo-50 | 7.22 | 4.5 |
| `onAction` | `action` | white on indigo-600 | 6.44 | 4.5 |
| `onAction` | `actionHover` | white on indigo-700 | 8.07 | 4.5 |
| `onAction` | `error.fill` | white on red-600 | 4.76 | 4.5 |
| `onAction` | `error.fillHover` | white on red-700 | 6.42 | 4.5 |
| `onAction` | `warning.fill` | white on amber-700 | 5.05 | 4.5 |
| `onAction` | `warning.fillHover` | white on amber-800 | 7.13 | 4.5 |
| `success.text` | `page` | emerald-700 on slate-50 | 5.13 | 4.5 |
| `success.text` | `surface` | emerald-700 on white | 5.37 | 4.5 |
| `success.text` | `success.surface` | emerald-700 on emerald-50 | 5.09 | 4.5 |
| `error.text` | `page` | red-700 on slate-50 | 6.13 | 4.5 |
| `error.text` | `surface` | red-700 on white | 6.42 | 4.5 |
| `error.text` | `error.surface` | red-700 on red-50 | 5.88 | 4.5 |
| `warning.text` | `page` | amber-700 on slate-50 | 4.82 | 4.5 |
| `warning.text` | `surface` | amber-700 on white | 5.05 | 4.5 |
| `warning.text` | `warning.surface` | amber-700 on amber-50 | 4.87 | 4.5 |
| `focusRing` | `page` | indigo-600 on slate-50 | 6.15 | 3 |
| `focusRing` | `surface` | indigo-600 on white | 6.44 | 3 |
| `focusRing` | `surfaceMuted` | indigo-600 on slate-100 | 5.88 | 3 |
| `focusRing` | `field` | indigo-600 on slate-50 | 6.15 | 3 |
| `fieldBorder` | `page` | slate-500 on slate-50 | 4.55 | 3 |
| `fieldBorder` | `surface` | slate-500 on white | 4.77 | 3 |
| `fieldBorder` | `surfaceMuted` | slate-500 on slate-100 | 4.35 | 3 |
| `fieldBorder` | `field` | slate-500 on slate-50 | 4.55 | 3 |
| `toggleOn` | `page` | indigo-500 on slate-50 | 4.37 | 3 |
| `toggleOn` | `surface` | indigo-500 on white | 4.58 | 3 |
| `toggleOff` | `page` | slate-500 on slate-50 | 4.55 | 3 |
| `toggleOff` | `surface` | slate-500 on white | 4.77 | 3 |
| `onAction` | `toggleOn` | white on indigo-500 | 4.58 | 3 |
| `onAction` | `toggleOff` | white on slate-500 | 4.77 | 3 |
| `white` | `slate-900` | white on slate-900 | 17.84 | 4.5 |
| `white` | `slate-700` | white on slate-700 | 10.34 | 4.5 |
| `slate-300` | `slate-900` | slate-300 on slate-900 | 12.02 | 4.5 |
| `slate-400` | `slate-900` | slate-400 on slate-900 | 6.79 | 4.5 |
| `slate-300` | `slate-800/95` | slate-300 on slate-800/95 | 8.54 | 4.5 |
| `slate-300` | `slate-900/90` | slate-300 on slate-900/90 | 9.18 | 4.5 |
| `slate-400` | `slate-900/95` | slate-400 on slate-900/95 | 6.01 | 4.5 |
| `slate-400` | `slate-800/95` | slate-400 on slate-800/95 | 4.82 | 4.5 |
| `emerald-400` | `slate-900/95` | emerald-400 on slate-900/95 | 8.17 | 4.5 |
| `red-400` | `slate-900/95` | red-400 on slate-900/95 | 5.46 | 4.5 |
| `indigo-400` | `slate-900` | indigo-400 on slate-900 | 5.72 | 3 |
| `indigo-400` | `slate-800/95` | indigo-400 on slate-800/95 | 4.06 | 3 |
| `indigo-400` | `slate-900/95` | indigo-400 on slate-900/95 | 5.06 | 3 |
| `amber-400` | `amber-500/20 on slate-900` | amber-400 on amber-500/20 on slate-900 | 7.32 | 4.5 |
| `white` | `indigo-600` | white on indigo-600 | 6.44 | 4.5 |
| `white` | `indigo-500` | white on indigo-500 | 4.58 | 4.5 |
| `slate-300` | `slate-800/90` | slate-300 on slate-800/90 | 7.30 | 4.5 |
| `slate-300` | `slate-700` | slate-300 on slate-700 | 6.97 | 4.5 |
| `slate-300` | `slate-900/95` | slate-300 on slate-900/95 | 10.64 | 4.5 |
| `activeText` | `page` | indigo-700 on slate-50 | 7.71 | 4.5 |
| `activeText` | `surface` | indigo-700 on white | 8.07 | 4.5 |
| `activeText` | `indigo-50/80 on page` | indigo-700 on indigo-50/80 on slate-50 | 7.31 | 4.5 |
| `link` | `indigo-50/80 on page` | indigo-600 on indigo-50/80 on slate-50 | 5.84 | 4.5 |
| `activeText` | `indigo-50/40 on surface` | indigo-700 on indigo-50/40 on white | 7.72 | 4.5 |
| `success.text` | `indigo-50/40 on surface` | emerald-700 on indigo-50/40 on white | 5.14 | 4.5 |
| `textMuted` | `indigo-50/40 on surface` | slate-500 on indigo-50/40 on white | 4.56 | 4.5 |
| `textMuted` | `slate-50/50 on page` | slate-500 on slate-50/50 on slate-50 | 4.55 | 4.5 |
| `slate-800/75` | `white/75 on page` | slate-800/75 on white/75 on slate-50 | 6.47 | 4.5 |
| `error.text` | `warning.surface` | red-700 on amber-50 | 6.19 | 4.5 |
| `fieldBorder` | `warning.surface` | slate-500 on amber-50 | 4.60 | 3 |
| `link` | `activeSurface` | indigo-600 on indigo-50 | 5.76 | 3 |

## Dark theme

| Foreground | Background | Colours | Ratio | Minimum |
| --- | --- | --- | --- | --- |
| `textStrong` | `page` | slate-100 on slate-900 | 16.28 | 4.5 |
| `textStrong` | `surface` | slate-100 on slate-800 | 13.37 | 4.5 |
| `text` | `page` | slate-200 on slate-900 | 14.49 | 4.5 |
| `text` | `surface` | slate-200 on slate-800 | 11.90 | 4.5 |
| `textSecondary` | `page` | slate-300 on slate-900 | 12.02 | 4.5 |
| `textSecondary` | `surface` | slate-300 on slate-800 | 9.87 | 4.5 |
| `textMuted` | `page` | slate-400 on slate-900 | 6.79 | 4.5 |
| `textMuted` | `surface` | slate-400 on slate-800 | 5.58 | 4.5 |
| `textFaint` | `page` | slate-400 on slate-900 | 6.79 | 4.5 |
| `textFaint` | `surface` | slate-400 on slate-800 | 5.58 | 4.5 |
| `link` | `page` | indigo-400 on slate-900 | 5.72 | 4.5 |
| `link` | `surface` | indigo-400 on slate-800 | 4.70 | 4.5 |
| `placeholder` | `page` | slate-300 on slate-900 | 12.02 | 4.5 |
| `placeholder` | `surface` | slate-300 on slate-800 | 9.87 | 4.5 |
| `textStrong` | `surfaceMuted` | slate-100 on slate-700 | 9.44 | 4.5 |
| `textStrong` | `field` | slate-100 on slate-700 | 9.44 | 4.5 |
| `text` | `surfaceMuted` | slate-200 on slate-700 | 8.40 | 4.5 |
| `text` | `field` | slate-200 on slate-700 | 8.40 | 4.5 |
| `textSecondary` | `surfaceMuted` | slate-300 on slate-700 | 6.97 | 4.5 |
| `textSecondary` | `field` | slate-300 on slate-700 | 6.97 | 4.5 |
| `placeholder` | `field` | slate-300 on slate-700 | 6.97 | 4.5 |
| `activeText` | `activeSurface` | indigo-300 on indigo-950/50 | 7.68 | 4.5 |
| `onAction` | `action` | white on indigo-600 | 6.44 | 4.5 |
| `onAction` | `actionHover` | white on indigo-700 | 8.07 | 4.5 |
| `onAction` | `error.fill` | white on red-600 | 4.76 | 4.5 |
| `onAction` | `error.fillHover` | white on red-700 | 6.42 | 4.5 |
| `onAction` | `warning.fill` | white on amber-700 | 5.05 | 4.5 |
| `onAction` | `warning.fillHover` | white on amber-800 | 7.13 | 4.5 |
| `success.text` | `page` | emerald-400 on slate-900 | 9.23 | 4.5 |
| `success.text` | `surface` | emerald-400 on slate-800 | 7.58 | 4.5 |
| `success.text` | `success.surface` | emerald-400 on emerald-900/30 | 6.84 | 4.5 |
| `error.text` | `page` | red-400 on slate-900 | 6.17 | 4.5 |
| `error.text` | `surface` | red-400 on slate-800 | 5.07 | 4.5 |
| `error.text` | `error.surface` | red-400 on red-900/30 | 4.91 | 4.5 |
| `warning.text` | `page` | amber-400 on slate-900 | 10.39 | 4.5 |
| `warning.text` | `surface` | amber-400 on slate-800 | 8.54 | 4.5 |
| `warning.text` | `warning.surface` | amber-400 on amber-900/30 | 7.80 | 4.5 |
| `focusRing` | `page` | indigo-400 on slate-900 | 5.72 | 3 |
| `focusRing` | `surface` | indigo-400 on slate-800 | 4.70 | 3 |
| `focusRing` | `surfaceMuted` | indigo-400 on slate-700 | 3.32 | 3 |
| `focusRing` | `field` | indigo-400 on slate-700 | 3.32 | 3 |
| `fieldBorder` | `page` | slate-400 on slate-900 | 6.79 | 3 |
| `fieldBorder` | `surface` | slate-400 on slate-800 | 5.58 | 3 |
| `fieldBorder` | `surfaceMuted` | slate-400 on slate-700 | 3.94 | 3 |
| `fieldBorder` | `field` | slate-400 on slate-700 | 3.94 | 3 |
| `toggleOn` | `page` | indigo-400 on slate-900 | 5.72 | 3 |
| `toggleOn` | `surface` | indigo-400 on slate-800 | 4.70 | 3 |
| `toggleOff` | `page` | slate-500 on slate-900 | 3.74 | 3 |
| `toggleOff` | `surface` | slate-500 on slate-800 | 3.07 | 3 |
| `onAction` | `toggleOn` | white on indigo-400 | 3.12 | 3 |
| `onAction` | `toggleOff` | white on slate-500 | 4.77 | 3 |
| `white` | `slate-700` | white on slate-700 | 10.34 | 4.5 |
| `white` | `slate-600` | white on slate-600 | 7.56 | 4.5 |
| `slate-300` | `slate-700` | slate-300 on slate-700 | 6.97 | 4.5 |
| `slate-300` | `slate-900/95` | slate-300 on slate-900/95 | 12.02 | 4.5 |
| `slate-300` | `slate-950/90` | slate-300 on slate-950/90 | 13.45 | 4.5 |
| `slate-400` | `slate-900/95` | slate-400 on slate-900/95 | 6.79 | 4.5 |
| `slate-400` | `slate-950/95` | slate-400 on slate-950/95 | 7.64 | 4.5 |
| `emerald-400` | `slate-950/95` | emerald-400 on slate-950/95 | 10.38 | 4.5 |
| `red-400` | `slate-950/95` | red-400 on slate-950/95 | 6.94 | 4.5 |
| `indigo-400` | `slate-700` | indigo-400 on slate-700 | 3.32 | 3 |
| `indigo-400` | `slate-900/95` | indigo-400 on slate-900/95 | 5.72 | 3 |
| `indigo-400` | `slate-950/95` | indigo-400 on slate-950/95 | 6.43 | 3 |
| `amber-300` | `amber-500/20 on slate-700` | amber-300 on amber-500/20 on slate-700 | 5.27 | 4.5 |
| `white` | `indigo-600` | white on indigo-600 | 6.44 | 4.5 |
| `white` | `indigo-500` | white on indigo-500 | 4.58 | 4.5 |
| `slate-300` | `slate-900/90` | slate-300 on slate-900/90 | 12.02 | 4.5 |
| `slate-300` | `slate-950/95` | slate-300 on slate-950/95 | 13.52 | 4.5 |
| `activeText` | `activeSurface on page` | indigo-300 on indigo-950/50 on slate-900 | 8.46 | 4.5 |
| `activeText` | `indigo-950/40 on page` | indigo-300 on indigo-950/40 on slate-900 | 8.55 | 4.5 |
| `link` | `indigo-950/40 on page` | indigo-400 on indigo-950/40 on slate-900 | 5.51 | 4.5 |
| `link` | `activeSurface` | indigo-400 on indigo-950/50 | 4.94 | 3 |

## Inverse surfaces

`SaveBar` (`slate-900`, dark `slate-700`) and `BenchmarkLog` (translucent `slate-800` to `slate-900`, dark `slate-900`
to `slate-950`) are dark in both themes. Their pairs are the raw-step rows above; a row names the fill under the text
(`amber-500/20 on slate-900`: a translucent fill on its parent). Their roots carry `data-inverse`, so the focus
outline is `indigo-400` there (`indigo-600` on `slate-900` is 2.77). The code scan checks these two files as concrete
pairs: every text class (hover included) against the background classes of its own element and its ancestors, and the
test requires a row for every pair it finds.

## What the code scan checks

The scan in `design-os.test.ts` reads the console source (tests excluded) and checks, per theme and state, each text
colour class against the background class in the same class string, else the theme's reference background (light
`page`, dark `surface`). It also checks the border of text-like form controls and the track colours of switches
(3:1), that every `role="switch"` has `aria-checked` and a name, and that no `outline-none` is left.

An object map such as `{ bg: '...', text: '...' }` (status badges) is checked as one class string, and any
`placeholder-*` utility fails (it overrides the placeholder role; use the global `::placeholder` rule).

Limits: outside the two inverse files the scan sees only backgrounds in the same class string (or the same object
map). Text on a background that a parent element sets (menus and cards on `surfaceMuted`, coloured panels, opacity) is
covered by the table rules above and by review: such a parent is a muted background and its text uses
`textSecondary` or stronger (dark: slate-300 on slate-700, red-300 on slate-700 for a destructive menu item). Exempt are
`disabled:` variants, elements with `aria-hidden="true"`, white or black text without a background in the string, and
the two inverse-surface files (checked as pairs, above). Progress bars, chart bars, status dots and score bars carry no information of their own
(a value sits next to them) and are not checked. Native checkboxes and the range input keep the browser's appearance
(exempt from 1.4.11). A rendered-page contrast check is backlog.

## Known gaps

- Whole-page reflow at 320 px and 200 % text: backlog "browser layout check".
- A background-aware contrast check of rendered pages and `eslint-plugin-jsx-a11y`: backlog.
