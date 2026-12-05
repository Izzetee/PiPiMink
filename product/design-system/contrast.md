# Colour contrast of the current palette

Contrast ratios (WCAG 2.2 1.4.3: 4.5:1 for normal text, 3:1 for large text and for UI components, 1.4.11) of the pairs
the console uses today, computed from the Tailwind v4 OKLCH values in `web/console/node_modules/tailwindcss/theme.css`
and `web/console/src/app.css` after conversion to sRGB. The pairs are what the code uses; the failing ones are
**known gaps** to fix in a later change (`ui-a11y`), not choices to copy into the Penpot library. Colour roles are in
`colors.json`.

## Light theme

| Text on surface | Ratio | Result | Where |
| --- | --- | --- | --- |
| slate-900 on white | 17.84 | pass | strong text |
| slate-800 on white | 14.66 | pass | body text |
| slate-600 on white | 7.56 | pass | secondary text |
| slate-500 on white | 4.77 | pass | muted text (113 uses) |
| slate-500 on slate-50 | 4.55 | pass | muted text on the page background |
| **slate-400 on white** | **2.63** | **fail** | faint text, placeholders, table headers (about 312 uses) |
| **slate-400 on slate-50** | **2.51** | **fail** | as above on the page background |
| white on indigo-600 | 6.44 | pass | primary button |
| indigo-700 on indigo-50 | 7.22 | pass | active nav item, badges |
| indigo-500 on white | 4.58 | pass (barely) | accents |
| **amber-600 on white** | **3.19** | **fail** | warning text; use amber-700 (5.05, pass) |
| **emerald-600 on white** | **3.67** | **fail** | success text; emerald-700 gives 5.37 (pass) |
| **red-500 on white** | **3.82** | **fail** | error text; red-600 gives 4.76 (pass) |
| red-700 on red-50 | 5.88 | pass | error banner |

## Dark theme

| Text on surface | Ratio | Result | Where |
| --- | --- | --- | --- |
| slate-100 on slate-900 | 16.28 | pass | strong text |
| slate-200 on slate-900 | 14.49 | pass | body text |
| slate-300 on slate-800 | 9.87 | pass | secondary text |
| slate-400 on slate-900 | 6.79 | pass | muted text |
| slate-400 on slate-800 | 5.58 | pass | muted text on cards |
| **slate-500 on slate-900** | **3.74** | **fail** | faint text (119 uses) |
| **slate-500 on slate-800** | **3.07** | **fail** | faint text on cards |
| indigo-300 on slate-800 | 7.30 | pass | active text |
| indigo-400 on slate-900 | 5.72 | pass | links |
| **indigo-500 on slate-900** | **3.90** | **fail** for text, passes as a 3:1 component | accents |
| emerald-400, amber-400, red-400 on slate-900 | 9.23, 10.39, 6.17 | pass | status text |

## Reading

- The faint grey (`slate-400` light, `slate-500` dark) fails everywhere it is used as text; it is the main gap.
- Status text in the light theme needs the 700 (amber, emerald) or 600 (red) steps; the dark theme is fine.
- Focus rings are indigo-500 at 20 % to 40 % opacity (`focus:ring-indigo-500/30` in 31 places); a ring at that
  opacity is likely below the 3:1 of 1.4.11 (not computed here).
