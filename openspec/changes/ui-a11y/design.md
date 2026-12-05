# Design: ui-a11y

## Context

See proposal.md (Why). Facts from the code at the time of planning (counts over `web/console/src/**/*.tsx` without
tests):

- Text colours: `text-slate-400` 148 times plus 9 `placeholder:text-slate-400` (2.63:1 on white); `dark:text-slate-500`
  119 times plus 6 `dark:placeholder:text-slate-500` (3.74:1 on `slate-900`); light status text `text-amber-600` 20,
  `text-emerald-600` 16, `text-red-500` 19, plus `text-red-400`, `text-emerald-500`, `text-amber-500`; `text-indigo-500`
  18 (4.37:1 on the `slate-50` page); about 20 translucent text classes (`text-indigo-500/60` and similar). Placeholders
  without a class get Tailwind's preflight colour, half the text colour (3.06:1 on white).
- Focus: `outline-none` 54 times in 21 files, translucent rings `focus:ring-indigo-500/20..40` about 50 times (1.5:1 on
  white); `focus-visible` 0 times.
- Shell (`components/shell/`): `MainNav` renders `button` items in an unnamed `nav`; the desktop `aside` widens on
  `onMouseEnter` only; the label `span` stays in the DOM at `w-0 opacity-0` while collapsed, so names exist but are not
  visible to keyboard users; the mobile drawer is translated off-screen while closed but its controls stay focusable;
  the backdrop is a `div` with `onClick`; the open drawer covers the header's menu button. `UserMenu` closes on outside
  `mousedown` only. `aria-*` and `role` are used 0 times in the console.
- Status: four page error banners (`ModelsPage`, `ProvidersPage`, `ConfigPage`, `SettingsPage`), three setup errors,
  `OperationProgress`, `SaveBar`, five page-level `Loader2` spinners (Models, Providers, Config, Settings, Users) and the
  full-screen one in `App.tsx` have no role and no text. Lucide icons render
  with `aria-hidden="true"` by default (`lucide-react` 0.511).
- Theme: `app.css` declares no `@custom-variant dark`, so Tailwind 4 compiles `dark:` to
  `@media (prefers-color-scheme: dark)`; `useTheme` and the inline script of `index.html` toggle a `dark` class that no
  style reads.
- Inverse surfaces in the light theme: `components/settings/SaveBar.tsx` (`bg-slate-900`, dark `bg-slate-700`) and
  `components/model-dashboard/BenchmarkLog.tsx` (`bg-slate-900/90`, dark `bg-slate-950/90`).
- `design-os.test.ts` already parses OKLCH values (`oklch()`) and CSS variables (`cssVars()`) from `app.css` and
  `node_modules/tailwindcss/theme.css`.

## Penpot and design gate

There is no `design: approved <frame ids>` line for this change: the Penpot library does not exist yet (`penpot-enable`
follows this change and builds it from the tokens fixed here). The change alters the look of `web/console`, so by the
team rule it needs a `design-iteration` first, unless the owner waives it at the plan gate (decision Q1). The visible
changes are limited to:

- faint grey, status and accent text one or two steps darker within the same palettes (table in D1);
- placeholders `slate-500` (light) and `slate-300` (dark);
- a solid 2 px outline in `indigo-600` (light) or `indigo-400` (dark) on keyboard focus, replacing the translucent rings;
- the desktop sidebar expands on keyboard focus as it does on hover;
- a close button (the existing `X` icon, styled like the header menu button) in the logo row of the mobile drawer;
- no transitions or fade-in when the system asks for reduced motion;
- the theme toggle takes visible effect (Q2).

No layout, spacing, typography or new component beyond the close button.

## Goals / Non-Goals

**Goals:** the contrast, focus, shell, status-message and motion requirements of `specs/console-accessibility/spec.md`,
the Design OS files describing the result, and tests that keep both from regressing.

**Non-Goals:** a general accessibility linter, a background-aware contrast check of rendered pages, screen-reader
automation, the section-level gaps listed under "Out of scope" in the proposal.

## Decisions

- **D1 Role values: first passing step of the same palette** (decided, reversible). The role values in `colors.json`
  move to the lightest (light theme) or darkest (dark theme) step that passes; the code follows:

  | Role | Light: old → new | Dark: old → new | Worst listed pair after |
  | --- | --- | --- | --- |
  | `textFaint` | `slate-400` → `slate-500` | `slate-500` → `slate-400` | 4.55 (slate-500 on slate-50), 5.58 (slate-400 on slate-800) |
  | `success.text` | `emerald-600` → `emerald-700` | `emerald-400` | 5.09 on emerald-50 |
  | `warning.text` | `amber-700` | `amber-400` | 4.82 on slate-50 |
  | `error.text` | `red-600` → `red-700` | `red-400` | red-600 is 4.36 on its red-50 surface; red-700 5.88 |
  | `link` (accent text) | `indigo-600` | `indigo-400` | 4.70 on slate-800 |
  | `placeholder` (new) | `slate-500` | `slate-300` | slate-400 is 3.94 on the dark `slate-700` field; slate-300 6.97 |
  | `focusRing` | `indigo-500/30` → `indigo-600` | `indigo-500/30` → `indigo-400` | 3.32 (indigo-400 on slate-700 field) |

  Code mapping: light `text-slate-400` → `text-slate-500`; `dark:text-slate-500` → `dark:text-slate-400`; light text of
  the status palettes (`emerald`, `amber`, `red`) below step 700 → step 700; light `text-indigo-500` → `text-indigo-600`;
  `dark:text-indigo-500` → `dark:text-indigo-400`; translucent text classes → the solid step of the same role; other
  palettes (`violet`, `sky`, `cyan`, `teal`, `rose`, `blue`, `orange`) → the first step the scan of D3 accepts. Icons
  follow the same mapping (one rule, no icon/text distinction in review). `textFaint` now equals `textMuted`; the role
  stays so section specs and the Penpot library keep the vocabulary, and hierarchy comes from size and weight.
  Alternative: muted `slate-600` and faint `slate-500` to keep two greys; rejected, it touches about 110 more classes and
  darkens all secondary text.
- **D2 `contrast.md` is the checked pair list** (decided). Its light and dark tables have the columns
  `Foreground | Background | Colours | Ratio | Minimum`; foreground and background are role names of `colors.json`
  (`textMuted`, `page`, `success.text`, `success.surface`, ...) or raw Tailwind steps for the inverse surfaces. The test
  resolves the names, checks the `Colours` column (`slate-500 on slate-50`), computes the ratio and compares it with the
  stated one (tolerance 0.01) and the minimum. Rows: every text role and `link` on `page` and `surface`; `placeholder`
  on `field`; `activeText` on `activeSurface`; `onAction` on `action` and `actionHover`; each status text on `page`,
  `surface` and its status surface; `focusRing` on `page`, `surface` and `field` (minimum 3); the inverse-surface pairs
  of SaveBar and BenchmarkLog. Computation: OKLCH → OKLab → linear sRGB clamped to [0, 1] → WCAG relative luminance;
  translucent colours are composited over the theme's `surface` role (light `white`, dark `slate-800`). It reuses
  `oklch()` and `cssVars()` of `design-os.test.ts`; the ratios of the current `contrast.md` are reproduced by this
  method. One file stays human-readable and drift-checked; no second pair list in JSON.
- **D3 Code scan, not a linter** (decided). The test walks `web/console/src/**/*.tsx` (no tests), matches class tokens
  `((?:[a-z-]+:)*)text-<palette>-<step>[/<alpha>]` of Tailwind palettes, skips `disabled:` variants, treats tokens with
  `dark:` as dark theme, checks light steps 400 and darker against `slate-50` (page; darker than white, so stricter) and
  dark steps 500 and lighter against `slate-800` (surface; lighter than the page, so stricter), composites translucent
  classes over the reference first, and skips the inverse-surface files (`settings/SaveBar.tsx`,
  `model-dashboard/BenchmarkLog.tsx`; their pairs are rows of `contrast.md`, D2). It also counts `outline-none` tokens
  (must be 0). Lighter light steps and darker dark steps occur on icons (aria-hidden), disabled controls and separators
  only; separator glyphs (`|`, `›`, arrows) get `aria-hidden="true"` and the empty-cell dash of `ScoreMatrix` uses
  `textMuted`. A background-aware check would need rendered pages; `eslint-plugin-jsx-a11y` stays backlog.
- **D4 One global focus indicator** (decided). `app.css` gets, in `@layer base`, `:focus-visible { outline: 2px solid
  var(--color-indigo-600); outline-offset: 2px; }` with an `@variant dark` override to `--color-indigo-400`; all
  `outline-none` variants and the translucent `focus:ring-*` classes are removed, `focus:border-*` stays. The inverse
  surfaces set the outline colour to `indigo-400` for their subtree (`indigo-600` on `slate-900` is 2.77). Text inputs
  match `:focus-visible` on click too, so fields keep a focus cue for pointer users. Alternative: a `focus-visible:`
  utility on about 100 elements; rejected, more churn and easy to miss on new elements.
- **D5 Placeholder base rule** (decided). `@layer base { ::placeholder { color: var(--color-slate-500); } }` with an
  `@variant dark` override to `--color-slate-300`; the 15 explicit `placeholder:text-*` classes are removed.
- **D6 Shell** (decided).
  - `nav` gets `aria-label="Main"`; items stay `button` elements (valid with `aria-current`; links would couple the shell
    to the router, backlog); the active item gets `aria-current="page"`; the `title` tooltip stays for pointer users.
  - Desktop: `expanded = hovered || focusWithin`; `onFocus` sets focus-within, `onBlur` clears it when `relatedTarget` is
    outside the `aside`. The `aside` carries `data-expanded` so the test can assert the state without CSS.
  - Mobile: the menu button gets `aria-label="Menu"`, `aria-expanded` and `aria-controls`; the drawer is
    `role="dialog"`, `aria-modal="true"`, `aria-label="Navigation"`, `inert` while closed. While open, the content column
    (header and `main`) is `inert`: the drawer covers the menu button, so focus there would be hidden (WCAG 2.4.11).
    Focus moves to the first navigation item on open. A document `keydown` listener (only while open) closes on Escape.
    A close button in the drawer's logo row serves touch screen-reader users, who have no Escape key and cannot reach
    the backdrop. Every close path returns focus to the menu button. A `matchMedia('(min-width: 768px)')` listener
    closes the drawer when the viewport reaches the desktop breakpoint, so the content never stays inert on desktop.
    `inert` is a React 19 boolean prop; no focus-trap library.
  - User menu: disclosure pattern (`aria-expanded`, `aria-controls` on the button, the panel a plain group), not
    `role="menu"`, which would require arrow-key roving for two buttons; Escape closes it and focuses the button.
- **D7 Status messages** (decided). `role="alert"` on the four page error banners and the three setup errors (alerts
  are announced when inserted). `role="status"` with an `sr-only` "Loading" text on the five page-level spinners and the
  full-screen spinner of `App.tsx`. `OperationProgress`: `role="status"` on the label line only, so polling updates of
  the numbers are not read out each second, and `role="progressbar"` with `aria-valuenow`, `aria-valuemin`,
  `aria-valuemax` and `aria-label` ("Models", "Tasks") on both bars. `SaveBar`: `role="status"` on the summary.
- **D8 Reduced motion: one media block** (decided). `@media (prefers-reduced-motion: reduce) { *:not(.animate-spin),
  ::before, ::after { animation-duration: 0.01ms !important; animation-iteration-count: 1 !important;
  transition-duration: 0.01ms !important; } }` in `app.css`. Spinners keep turning: they signal ongoing work and move
  little. Alternative: `motion-reduce:` variants on about 200 elements; rejected.
- **D9 Class-based dark variant** (recommended default of Q2). `@custom-variant dark (&:where(.dark, .dark *));` in
  `app.css`, as Tailwind 4 documents for a manual toggle. `index.html` already sets the class before the first paint, so
  there is no flash. D4 and D5 use `@variant dark`, so they follow whichever variant is configured.
- **D10 Tests** (decided). Contrast, code scan and `app.css` assertions extend `design-os.test.ts` (its helpers, its
  `Frontend` CI job). Behaviour tests use Testing Library and `user-event` (already dev dependencies):
  `components/shell/AppShell.test.tsx` (stubs `matchMedia` with a controllable listener),
  `components/model-dashboard/OperationProgress.test.tsx`, `components/settings/SaveBar.test.tsx`,
  `pages/ModelsPage.test.tsx` (mocks `@/api` to reject) and `App.test.tsx` (loading status). No new dependency
  (no axe).
- **D11 Design OS in the same change** (project rule). `contrast.md` and `colors.json` (D1, D2); `shell/spec.md` Layout,
  Navigation, User menu and Accessibility describe the new behaviour; the `model-dashboard`, `settings` and `setup`
  specs drop the fixed gaps (header contrast, progress and error live regions, spinner text, save bar, setup errors);
  remaining gaps point to `ui-a11y-sections`.
- **D12 One change, one PR** (decided). About 45 files, most of them class swaps that the D3 scan verifies; the
  behaviour part is the shell, five status spots and `app.css`. If review finds it too large, split at the task groups:
  colours, focus and `app.css` (tasks 2-3) first, shell and status (tasks 4-5) second.

## Owner decisions (plan gate)

- **Q1 Design gate.** (a) The owner waives the `design-iteration` for this change and approves the visible changes
  listed above in text (recommended: there is no library to design in, and the change sets the tokens the library will
  be built from); (b) `design-iteration` first, which means `penpot-enable` before this change and a library built from
  failing tokens that is reworked afterwards; (c) split: the behaviour part (aria, keyboard, status, reduced motion) now,
  colours, focus outline and close button after `penpot-enable`.
- **Q2 Theme toggle fix.** (a) Include D9 here (recommended: one line, and both themes' contrast is what users then
  see); (b) a separate `fix/theme-toggle` PR before this one; (c) leave it, the console keeps following the system
  preference and the requirement "Theme choice controls dark styles" is dropped.
- **Q3 Input boundaries and toggle tracks (WCAG 1.4.11).** Field borders `slate-200` on white are 1.23:1, `slate-600` on
  `slate-800` 1.94:1. (a) Defer to `penpot-enable`/`ui-a11y-sections` and keep it a known gap in `contrast.md`
  (recommended: darker borders on every form are a visible design choice the library should settle); (b) include now
  with `fieldBorder` `slate-500` (4.77 on white) and dark `slate-500` (3.07 on `slate-800`), about 60 more class swaps.

## Risks / Trade-offs

- [Mechanical swaps hit an element on a coloured or inverse background] → the D3 scan treats only listed inverse files
  specially; the reviewer and `a11y-reviewer` check the diff of `SaveBar` and `BenchmarkLog`, and filled badges keep
  their existing step pairs (700 on 50/100 surfaces pass, for example amber-700 on amber-100 4.54).
- [Browsers map out-of-gamut OKLCH differently from per-channel clamping] → the slate steps used near 4.5 are low-chroma
  and in gamut; status roles keep a margin (4.82 and more).
- [Theme flips for users whose stored choice differs from the system] → it is the choice they made; one `CHANGELOG.md`
  line says the toggle now applies.
- [`inert` on old browsers] → supported by all current engines; without it the drawer still works, focus just is not
  contained.
- [jsdom lacks CSS and `matchMedia`] → behaviour is asserted through roles, attributes and focus; CSS rules through
  `app.css` assertions and the build grep.

## Migration Plan

Console-only; nothing to configure. Rollback: revert the PR.

## PR text

Title: `fix(console): WCAG 2.2 AA contrast, visible focus and keyboard shell`

Body:

```markdown
## Description

OpenSpec change `ui-a11y`: closes the console accessibility gaps documented by `design-os-bootstrap` before the Penpot
library is built from the tokens.

- Colour roles in `product/design-system/colors.json` reach 4.5:1 for text and 3:1 for the focus ring in both themes;
  `contrast.md` is the checked pair list. Faint grey, status and accent text move one or two steps darker within their
  palettes; placeholders get a passing colour.
- One visible `:focus-visible` outline replaces `outline-none` and the translucent focus rings.
- Shell: labelled navigation with `aria-current`, the sidebar expands on keyboard focus, the mobile drawer moves and
  contains focus, closes with Escape, its backdrop or a close button and returns focus; the user menu exposes its state
  and closes with Escape.
- Error banners are alerts; operation progress, the settings save bar and loading indicators are status messages.
- Reduced motion stops transitions and the menu fade-in.
- The theme toggle now controls the dark styles (Tailwind's `dark:` variant follows the `dark` class).

Remaining gaps (section dialogs, tabs, sort headers, icon buttons, reflow, input boundaries) are listed in the Design OS
files for a follow-up change.

## Type of Change

- [x] Bug fix

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none (the embedded console bundle changes)

## How Was This Tested?

cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test (design-os.test.ts contrast and code scan,
AppShell, OperationProgress, SaveBar, ModelsPage and App tests) && npm run build; built CSS has no
prefers-color-scheme rule.
```
