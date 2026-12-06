# Design: ui-a11y-tokens

## Context

See proposal.md (Why). Facts from the code at the time of planning (counts over `web/console/src/**/*.tsx` without
tests):

- Text colours: light `text-slate-400` 138 times (2.63:1 on white, 2.51:1 on the `slate-50` page), `dark:text-slate-500`
  119 times (3.07:1 on the `slate-800` surface); light status text `text-amber-600` 20, `text-emerald-600` 16,
  `text-red-500` 19, plus `text-red-400`, `text-emerald-500`, `text-amber-500`; `text-indigo-500` 18 (4.37:1 on the page);
  about 20 translucent text classes (`text-indigo-500/60` and similar); light `text-slate-300` 16 and `dark:text-slate-600`
  13, some of them meaningful text (the setting key in `SettingField.tsx`, "Not set" in `AuthProviderTab.tsx`).
  Placeholders: 15 `placeholder:text-*` classes; placeholders without a class get Tailwind's preflight colour.
- Muted surfaces: `bg-slate-100` (`surfaceMuted`) 63 times, `dark:bg-slate-700` (`surfaceMuted` and `field`) 56 times.
  Muted text on them fails: `slate-500` on `slate-100` 4.35, dark `slate-400` on `slate-700` 3.94, dark `indigo-400` on
  `slate-700` 3.32 (`RoutingDecisionsList.tsx` and others).
- Filled buttons with `text-white`: `bg-red-500` (3.82), `bg-amber-600` (3.19), `dark:bg-amber-500` (2.15),
  `dark:bg-red-500` (3.82) in `TaskCard.tsx`, `ModelDetailPanel.tsx`, `ModelsPage.tsx`, `ApiKeyVault.tsx` and
  `ConfirmDialog.tsx`; `bg-indigo-600` and `dark:bg-indigo-500` pass (6.44, 4.58).
- Non-text: field borders `border-slate-200` on 37 and `dark:border-slate-600` on 40 form controls (1.23:1 on white,
  1.94:1 on `slate-800`); eight toggles whose off track is `bg-slate-200` or `bg-slate-300` and `dark:bg-slate-600`
  (1.23 to 1.48 on white, 1.94 on `slate-800`); the four checkboxes and the range input render with the browser's
  appearance (Tailwind's preflight keeps it; their `border-*` classes have no `border` width and no effect).
- The toggles are `button` elements without `role`, state or name (`SettingField`, `AuthProviderTab`, `TaskCard`,
  `ProviderModal`, `ProviderDetail` twice, `ModelDashboard`).
- Focus: `outline-none` 54 times in 21 files, translucent rings `focus:ring-indigo-500/20..40` about 50 times (1.5:1 on
  white); `focus-visible` 0 times. 42 `overflow-*` containers clip what is drawn outside their children.
- Theme: `app.css` declares no `@custom-variant dark`, so Tailwind 4 compiles `dark:` to
  `@media (prefers-color-scheme: dark)`; `useTheme` and the inline script of `index.html` toggle a `dark` class that no
  style reads.
- Inverse surfaces: `components/settings/SaveBar.tsx` (`bg-slate-900`, dark `bg-slate-700`; its `text-slate-400` line is
  3.94 on the dark `slate-700`) and `components/model-dashboard/BenchmarkLog.tsx` (`bg-slate-900/90`, dark
  `bg-slate-950/90`; `text-slate-500` scores are 2.86 in the light theme).
- `design-os.test.ts` already parses OKLCH values (`oklch()`) and CSS variables (`cssVars()`) from `app.css` and
  `node_modules/tailwindcss/theme.css`.

## Design approval

```text
design: approved waiver 2026-12-05T22:30Z (owner, decision Q1 a of `ui-a11y`; no Penpot frames)
```

The owner waived the `design-iteration` (Penpot first) for the console accessibility work planned as `ui-a11y`, in the
plan-gate session of 2026-12-05 at 22:30 UTC, and chose Q2 a (theme toggle fix included) and Q3 b (input borders,
toggle tracks and other non-text contrast included now). The waiver is this change's design approval; it answers
review finding R1. It covers exactly these visible changes and nothing else:

- faint grey, status and accent text one or two steps darker within the same palettes (D1); muted grey on muted surfaces
  replaced by the secondary grey;
- placeholders `slate-500` (light) and `slate-300` (dark);
- filled red buttons `red-600` (hover `red-700`) and filled amber buttons `amber-700` (hover `amber-800`) in both themes;
- form field borders `slate-500` (light) and `slate-400` (dark); toggle tracks off `slate-500`, on `indigo-500` (light)
  and `indigo-400` (dark);
- a solid 2 px outline in `indigo-600` (light) or `indigo-400` (dark) on keyboard focus, replacing the translucent rings;
- the theme toggle takes visible effect (D8).

No layout, spacing, typography or new component. The visible changes of `ui-a11y-shell` are listed in its own design.

## Goals / Non-Goals

**Goals:** the contrast, field and switch, focus and theme requirements of `specs/console-accessibility/spec.md`, the
Design OS files describing the result, and tests that keep both from regressing.

**Non-Goals:** a background-aware check of rendered pages (text on a parent's background is covered by the table rules
and review, D3), screen-reader automation, the shell and status work of `ui-a11y-shell`, the section-level gaps listed
under "Out of scope" in the proposal. The PR does not claim WCAG 2.2 AA conformance: it closes the listed criteria
and keeps the remaining gaps documented.

## Decisions

- **D1 Role values: first passing step of the same palette** (decided, reversible). The role values in `colors.json`
  move to the lightest (light theme) or darkest (dark theme) step that passes everywhere the role is listed; the code
  follows:

  | Role | Light: old → new | Dark: old → new | Worst listed pair after |
  | --- | --- | --- | --- |
  | `textFaint` | `slate-400` → `slate-500` | `slate-500` → `slate-400` | 4.55 (slate-500 on page slate-50), 5.58 (slate-400 on surface slate-800) |
  | `success.text` | `emerald-600` → `emerald-700` | `emerald-400` | 5.09 on emerald-50 |
  | `warning.text` | `amber-700` | `amber-400` | 4.82 on slate-50 |
  | `error.text` | `red-600` → `red-700` | `red-400` | 4.91 (red-400 on red-900/30 over slate-800); red-600 was 4.36 on red-50 |
  | `link` | `indigo-600` | `indigo-400` | 4.70 on slate-800 |
  | `placeholder` (new) | `slate-500` | `slate-300` | 4.55 on field slate-50; 6.97 on the dark field slate-700 |
  | `error.fill` / `error.fillHover` (new) | `red-600` / `red-700` | same | 4.76 (white on red-600) |
  | `warning.fill` / `warning.fillHover` (new) | `amber-700` / `amber-800` | same | 5.05 (white on amber-700) |
  | `focusRing` | `indigo-500/30` → `indigo-600` | `indigo-500/30` → `indigo-400` | 3.32 (indigo-400 on the slate-700 field) |
  | `fieldBorder` | `slate-200` → `slate-500` | `slate-600` → `slate-400` | 4.35 (on slate-100), 3.94 (on slate-700) |
  | `toggleOn` (new) | `indigo-500` | `indigo-400` | 3.12 (white knob on indigo-400) |
  | `toggleOff` (new) | `slate-500` | `slate-500` | 3.07 (slate-500 on slate-800) |

  On `surfaceMuted` and `field` only `textStrong`, `text` and `textSecondary` (6.90 light, 6.97 dark) and, on `field`,
  `placeholder` are listed: `textMuted`, `textFaint` and `link` fail there (4.35, 3.94, 3.32), so muted text on a muted
  surface uses `textSecondary`.

  Mechanical code mapping (any variant except `disabled:`): light `text-slate-400` → `text-slate-500`;
  `dark:text-slate-500` → `dark:text-slate-400`; light text of `emerald`, `amber`, `red` from step 400 to 600 → step 700;
  light `text-indigo-500` → `text-indigo-600`; `dark:text-indigo-500` → `dark:text-indigo-400`; translucent text classes
  → the solid step of the same role; other palettes (`violet`, `sky`, `cyan`, `teal`, `rose`, `blue`, `orange`) → the
  first step the scan of D3 accepts. With `text-white` in the same string: `bg-red-500` → `bg-red-600`,
  `hover:bg-red-600` → `hover:bg-red-700`, `bg-amber-600` → `bg-amber-700`, `hover:bg-amber-700` → `hover:bg-amber-800`,
  `dark:bg-red-500` → `dark:bg-red-600`, `dark:bg-amber-500` → `dark:bg-amber-700` and their dark hover steps alike.
  Icons follow the same mapping (one rule). After the mechanical pass the scan of D3 flags the rest (about 100 strings
  in a prototype run): muted text on a muted surface or hover background → `textSecondary` for that state; a light text
  class without a dark override in the same string → add the dark role class there; meaningful text in light
  `slate-300` or dark `slate-600` (the setting key, "Not set", the `UsersTab` placeholder dash, the `ScoreMatrix`
  empty-cell dash) → `textMuted`; purely decorative glyphs and icons in those steps (separators `|`, `›`, arrows, the
  large empty-state icons) → `aria-hidden="true"` on their tag.
  `textFaint` now equals `textMuted`; the role stays so section specs and the Penpot library keep the vocabulary, and
  hierarchy comes from size and weight. Alternative: muted `slate-600` and faint `slate-500`; rejected, it touches about
  110 more classes and darkens all secondary text.
- **D2 `contrast.md` is the checked pair list** (decided). Its light and dark tables have the columns
  `Foreground | Background | Colours | Ratio | Minimum`; foreground and background are role names of `colors.json`
  (`textMuted`, `page`, `success.text`, `error.fill`, ...) or raw Tailwind steps for the inverse surfaces. The test
  resolves the names, checks the `Colours` column (`slate-500 on slate-50`), computes the ratio and compares it with the
  stated one (tolerance 0.01) and the minimum. Required rows, per theme:
  - every text role, `link` and `placeholder` on `page` and `surface`; `textStrong`, `text` and `textSecondary` on
    `surfaceMuted` and `field`; `placeholder` on `field`; `activeText` on `activeSurface` (minimum 4.5);
  - `onAction` on `action` and `actionHover`, and on `error.fill`, `error.fillHover`, `warning.fill`,
    `warning.fillHover` (4.5);
  - each status `text` on `page`, `surface` and its status `surface` (4.5);
  - `focusRing` and `fieldBorder` on `page`, `surface`, `surfaceMuted` and `field`; `toggleOn` and `toggleOff` on `page`
    and `surface`; `onAction` (the white knob) on `toggleOn` and `toggleOff` (minimum 3);
  - the inverse-surface pairs of `SaveBar` and `BenchmarkLog`: each text step they use and the focus outline
    `indigo-400` on their backgrounds (4.5 for text, 3 for the outline).

  Computation: OKLCH → OKLab → linear sRGB clamped to [0, 1] → WCAG relative luminance; translucent colours are
  composited (in sRGB) over the background below them: a translucent background over the theme's `surface` role (light
  `white`, dark `slate-800`) or, for the inverse overlays, over the theme's `page`; translucent text over its background.
  It reuses `oklch()` and `cssVars()` of `design-os.test.ts`; the ratios of the current `contrast.md` are reproduced by
  this method (both reviews recomputed the D1 values independently). A "Known gaps" section lists what stays open with
  the follow-up change that closes it. One file stays human-readable and drift-checked; no second pair list in JSON.
- **D3 Code scan, not a linter** (decided). A function in `design-os.test.ts` scans `web/console/src/**/*.tsx` (no
  tests); the same function runs on inline fixtures, so each rule has a regression case.
  - *Class strings*: each quoted string literal and each static part of a template literal is one class string; a
    branch of a conditional is its own string. A text colour and its dark override therefore stay in the same string.
  - *Text*: tokens `[variants:]text-<palette>-<step>[/<alpha>]`, `text-white`, `text-black`. For each theme and state
    (base, and each variant prefix other than `dark:` present in the string, such as `hover:`, `group-hover:`,
    `placeholder:`) the effective text colour and background come from the most specific token: theme and state, theme
    base, light state, light base (the dark theme inherits light classes it does not override). The background is a
    `bg-<palette>-<step>[/<alpha>]`, `bg-white` or `bg-black` token of the same string, else the theme's reference
    background: light `page` (`slate-50`, darker than `surface`, so stricter), dark `surface` (`slate-800`, lighter than
    `page`, so stricter). Each pair must reach 4.5.
  - *Exemptions, and only these*: tokens with the `disabled:` variant; class strings inside a JSX opening tag that has
    `aria-hidden="true"` (decorative icons and separator glyphs; an icon that carries meaning without adjacent text is
    not marked, which review checks in the diff); `text-white` and `text-black` without a background in the same string
    (they sit on a filled parent); the inverse-surface files `settings/SaveBar.tsx` and
    `model-dashboard/BenchmarkLog.tsx`, whose pairs are rows of `contrast.md` (D2). No step range is exempt.
  - *Field borders*: in the opening tag of an `input` (types other than `checkbox`, `radio` and `range`), a `select` or
    a `textarea`, every base `border-<palette>-<step>` token (light) and `dark:border-…` token (dark) reaches 3 against
    the theme's `page`, `surface` and `surfaceMuted`. Focus and hover border tokens are not checked: the focus outline
    (D4) indicates focus. The custom select trigger of `SettingField.tsx` is a `button` and is checked by a grep in the
    tasks.
  - *Switches*: in an opening tag with `role="switch"`, every `bg-*` token of each theme reaches 3 against the theme's
    `page` and `surface`, white (the knob) reaches 3 against it, and the tag has `aria-checked` and `aria-label` or
    `aria-labelledby`.
  - *Focus*: `outline-none` tokens in any variant count 0.
  - *Fixtures* (from plan review): `<span className="text-slate-300 italic">Not set</span>` fails;
    `<span className="font-mono text-slate-500 dark:text-slate-600">KEY</span>` fails in the dark theme;
    `<X aria-hidden="true" className="text-slate-300" />` passes; `bg-slate-100 text-slate-500` fails (4.35);
    `dark:bg-slate-700 dark:text-slate-400` fails (3.94); `bg-red-500 text-white` (3.82), `bg-amber-600 text-white` (3.19)
    and `bg-amber-700 dark:bg-amber-500 text-white` (2.15 dark) fail; `text-slate-500` alone fails in the dark theme
    (3.07); `<input className="border border-slate-200" />` fails (1.23); `<button role="switch"
    aria-checked="false" aria-label="x" className="bg-slate-200 dark:bg-slate-600">` fails; the same switch without
    `aria-checked` fails.
  - *Limits, stated in `contrast.md`*: the scan sees only backgrounds in the same class string. Text on a parent's
    background (cards on `surfaceMuted`, coloured panels, opacity) is covered by the table rules (muted text on
    `surfaceMuted` and `field` uses `textSecondary`) and by review: the PR text lists the containers with a
    `bg-slate-100` or `dark:bg-slate-700` background (including hover) whose children carry muted text, and how they
    were mapped. A background-aware check needs rendered pages; `eslint-plugin-jsx-a11y` stays backlog.
- **D4 One global focus indicator** (decided). `app.css` gets, in `@layer base`, `:focus-visible { outline: 2px solid
  var(--color-indigo-600); outline-offset: 2px; }` with an `@variant dark` override to `--color-indigo-400`, and
  `[data-inverse] :focus-visible { outline-color: var(--color-indigo-400); }` for the inverse surfaces, whose roots get
  `data-inverse` (`indigo-600` on `slate-900` is 2.77). All `outline-none` variants and the translucent `focus:ring-*`
  classes are removed; `focus:border-*` stays. A focusable element that touches the edge of an `overflow-hidden` or
  `overflow-auto` ancestor (full-width list options, card header buttons, table row buttons) gets `-outline-offset-2`,
  so the outline is drawn inside and not clipped; filled buttons keep the outer offset, because an inset `indigo-600`
  outline would vanish on an `indigo-600` fill. Text inputs match `:focus-visible` on click too, so fields keep a focus
  cue for pointer users. Alternative: a `focus-visible:` utility on about 100 elements; rejected, more churn and easy to
  miss on new elements.
- **D5 Placeholder base rule** (decided). `@layer base { ::placeholder { color: var(--color-slate-500); } }` with an
  `@variant dark` override to `--color-slate-300`; the 15 explicit `placeholder:text-*` classes are removed.
- **D6 Field borders and toggle tracks, 1.4.11** (owner decision Q3 b; values decided, reversible). Field borders take
  `fieldBorder`: `border-slate-200` → `border-slate-500` and `dark:border-slate-600` → `dark:border-slate-400` on the
  form controls of D3 and the custom select trigger. The dark value is `slate-400`, not the `slate-500` named in the Q3
  option text: `slate-500` is 2.17 against the dark `slate-700` panels some fields sit in (the search field inside the
  `SettingField` dropdown), `slate-400` passes on every dark background (3.94 or more). Toggle off tracks
  (`bg-slate-200`/`bg-slate-300 dark:bg-slate-600`) → `bg-slate-500 dark:bg-slate-500`; on tracks keep
  `bg-indigo-500 dark:bg-indigo-400` (five toggles already use it; `SettingField` and `AuthProviderTab` are aligned from
  `indigo-600`/`indigo-500`). Not checked, because the information is in text next to them: progress bar fills, chart
  bars, status dots, score bars. Native checkboxes and the range input keep the browser's appearance (exempt in 1.4.11);
  their no-op border classes stay.
- **D7 Toggles are switches** (decided). The eight toggles keep their `button` element (Space and Enter work) and get
  `role="switch"`, `aria-checked={value}` and a name: `aria-labelledby` pointing to the visible label where one exists
  (`SettingField` label, `AuthProviderTab` field label, `ProviderModal` "Enabled", the model-config label of
  `ProviderDetail`; ids from `useId`), else `aria-label`: `Enable {task name}` (`TaskCard`), `Enable {model name}`
  (`ModelDashboard` row), "Enable provider" (`ProviderDetail`, whose state-dependent `title` stays for pointer users),
  `Enable {model name}` (`ModelConfigTable` row). The `ModelConfigTable` toggle sits inside the row `<button>`
  (invalid nesting): the row stays a button for expanding, and the toggle moves next to it as a sibling (the row
  layout becomes a `div` with the expand button and the switch), so both are reachable and named.
- **D8 Class-based dark variant** (owner decision Q2 a). `@custom-variant dark (&:where(.dark, .dark *));` in `app.css`,
  as Tailwind 4 documents for a manual toggle. `index.html` already sets the class before the first paint, so there is
  no flash. D4 and D5 use `@variant dark`, so they follow the configured variant.
- **D9 Tests** (decided). Contrast tables, the code scan with its fixtures and the `app.css` assertions (focus rule,
  inverse outline, placeholder rule, dark variant) extend `design-os.test.ts` (its helpers, its `Frontend` CI job). A
  new `components/settings/SettingField.test.tsx` (Testing Library and `user-event`, already dev dependencies) checks
  one switch end to end. No new dependency (no axe).
- **D10 Design OS in the same change** (project rule). `colors.json` and `contrast.md` (D1, D2); the "Focus indication"
  bullet of `product/shell/spec.md`; the Accessibility section of each of the seven section specs (`model-dashboard`,
  `provider-management`, `config-and-benchmarks`, `settings`, `analytics`, `auth`, `setup`) states that text, field
  borders and switch tracks use the roles checked in `design-system/contrast.md` and, where the section has toggles,
  that they are named switches; the `model-dashboard` header-contrast gap is removed; `product-roadmap.md` "Known gaps"
  points the remaining accessibility gaps to `ui-a11y-shell` and `ui-a11y-sections`.
- **D11 Split into two changes** (decided after plan review round 1). With Q3 b, the status fills, the muted-surface
  rules and the drawer and status fixes of the review, one change grew past one review cycle. This change holds the
  colour, border, switch, focus-outline and theme work (about 47 files, mostly class swaps the D3 scan verifies);
  `ui-a11y-shell` holds the shell, status messages, focus not obscured and reduced motion (about 20 files of
  behaviour). Order: this change first (`penpot-enable` builds on its tokens, and its swaps touch the shell files the
  second change edits), then `ui-a11y-shell`; `penpot-enable` depends on this change only. The toggles' switch
  semantics are here because their track colours sit on the same lines and the D3 switch check finds them by role.

## Risks / Trade-offs

- [Text on a parent's background is not scanned] → table rules for muted surfaces, the container list in the PR text and
  review; the limit is stated in `contrast.md`.
- [Darker field borders and toggle tracks change the look of every form] → owner decision Q3 b; the values are the first
  passing steps.
- [Browsers map out-of-gamut OKLCH differently from per-channel clamping] → the slate steps used near the minimum are
  low-chroma and in gamut; status roles keep a margin (4.82 and more).
- [Theme flips for users whose stored choice differs from the system] → it is the choice they made; one `CHANGELOG.md`
  line says the toggle now applies.
- [Outline clipping in containers the review misses] → the owner's keyboard pass in the built app (Handoff).

## Migration Plan

Console-only; nothing to configure. Rollback: revert the PR.

## PR text

Title: `fix(console): colour contrast, visible focus, named switches and theme toggle`

Body:

```markdown
## Description

OpenSpec change `ui-a11y-tokens` (part 1 of 2; `ui-a11y-shell` follows): fixes the console's colour and focus gaps
documented by `design-os-bootstrap` before the Penpot library is built from the tokens.

- Colour roles in `product/design-system/colors.json` reach 4.5:1 for text and 3:1 for the focus ring, field borders and
  toggle tracks in both themes; `contrast.md` is the checked pair list. Faint grey, status and accent text move one or
  two steps darker within their palettes; muted text on muted surfaces uses the secondary grey; filled red and amber
  buttons move one step darker; placeholders get a passing colour.
- A code scan in `design-os.test.ts` checks text colours against the background in the same class string (or the page
  or surface), field borders and switch tracks; it has no step-range exemptions.
- One visible `:focus-visible` outline replaces `outline-none` and the translucent focus rings.
- The eight toggles are switches with a state and a name.
- The theme toggle now controls the dark styles (Tailwind's `dark:` variant follows the `dark` class).

Containers with a muted background whose children carry muted text, and how they were mapped: <list>.

Remaining gaps (shell keyboard and status messages in `ui-a11y-shell`; section dialogs, tabs, sort headers, icon
buttons, target size, reflow in `ui-a11y-sections`) are listed in the Design OS files.

## Type of Change

- [x] Bug fix

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none (the embedded console bundle changes)

## How Was This Tested?

cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test (design-os.test.ts contrast tables, code scan
and fixtures, SettingField switch test) && npm run build; built CSS has no prefers-color-scheme rule.
```
