# Proposal: ui-a11y

## Why

`design-os-bootstrap` documented the console's accessibility gaps as known gaps (`product/design-system/contrast.md`,
`product/shell/spec.md`, the section specs): faint grey and light-theme status text fail WCAG 2.2 AA contrast, focus is
suppressed (`outline-none`) or shown by a ring at 1.5:1, the sidebar names its collapsed items with a hover-only tooltip,
nothing has `aria-current`, `aria-expanded` or Escape handling, async errors and progress are not status messages and
motion ignores the reduced-motion preference. The next change, `penpot-enable`, builds the Penpot library from
`product/design-system/`; fixing the tokens and components first means the library starts from accessible values instead
of copying the gaps.

## What Changes

- **Colour roles** (`product/design-system/colors.json`, checked table in `contrast.md`): every text role reaches 4.5:1
  and the focus ring 3:1 in both themes, by moving to the first passing step of the same palette (design D1): faint text
  light `slate-400` to `slate-500`, dark `slate-500` to `slate-400`; light status text `emerald-700`, `amber-700`,
  `red-700`; light accent text `indigo-600`; a new `placeholder` role; focus ring solid `indigo-600` (light) and
  `indigo-400` (dark) instead of `indigo-500` at 30 %.
- **Console code follows the roles**: the failing text classes in `web/console/src` are replaced (about 340 class swaps
  in about 40 files, mechanical), placeholders get one base rule, one global `:focus-visible` outline replaces
  `outline-none` and the translucent focus rings.
- **Shell**: labelled `nav` landmark; the active item carries `aria-current="page"`; keyboard focus expands the
  collapsed desktop sidebar like hover does; the mobile menu button has a name and `aria-expanded`; the mobile drawer
  moves focus in, keeps focus inside while open, closes with Escape, its backdrop, a new close button or a choice, and
  returns focus to the menu button; a closed drawer is not focusable; the user menu has `aria-expanded` and closes with
  Escape, returning focus.
- **Status messages**: page and setup error banners are alerts; the model operation progress, the settings save bar and
  the page loading indicators are status messages with text; progress bars expose their value.
- **Reduced motion**: with `prefers-reduced-motion: reduce` transitions and the menu fade-in stop; spinners keep turning.
- **Theme toggle** (decision Q2, recommended): Tailwind's `dark:` variant follows the `dark` class that the theme toggle
  sets. Today it follows only the system preference (Tailwind 4 default), so the toggle has no visible effect when it
  differs from the system.
- **Design OS**: `contrast.md`, `colors.json`, `shell/spec.md` and the section specs of `model-dashboard`, `settings`
  and `setup` describe the fixed state; the remaining gaps stay listed as known gaps. `design-os.test.ts` gains the
  contrast checks (tokens and code).

## Capabilities

### New Capabilities

- `console-accessibility`: contrast of the console's colour roles and text, visible focus, a keyboard-operable and
  labelled shell, status messages and reduced motion.

### Modified Capabilities

None.

## Impact

- Code: `web/console/src/app.css`, `web/console/src/App.tsx`, `components/shell/*`, the page files under
  `web/console/src/pages/` and most component files (class swaps), new tests `components/shell/AppShell.test.tsx`,
  `components/model-dashboard/OperationProgress.test.tsx`, `components/settings/SaveBar.test.tsx`,
  `pages/ModelsPage.test.tsx`, extended `design-os.test.ts` and `App.test.tsx`. Docs: `product/design-system/*`,
  `product/shell/spec.md`, three section specs, `product/product-roadmap.md`, `openspec/project.md` (roadmap row),
  `CHANGELOG.md`.
- Database schema: none. HTTP API: none. Environment variable names: none. `providers.json` fields: none. Docker image:
  none (same Dockerfile; the embedded console bundle changes).
- No new dependency. No guardrail path (`.pi/`, `AGENTS.md`, `.github/`, `openspec/config.yaml`, `docs/agents.md`,
  `.gitignore`).
- Look: greys, status and accent text one or two steps darker, a solid outline on keyboard focus, a close button in the
  mobile drawer. There are no Penpot frames yet, so the team rule asks for a `design-iteration` first unless the owner
  waives it (decision Q1).
- Depends on `design-os-bootstrap` (merged). `penpot-enable` follows and builds from the updated tokens.

## Out of scope

- Redesigns, new features, Penpot (`penpot-enable`).
- Remaining gaps, for a follow-up `ui-a11y-sections`: dialogs in the sections (`role="dialog"`, focus trap, Escape in
  provider, config, settings and auth modals), tab roles, keyboard-operable sort headers with `aria-sort`, names for
  icon-only buttons inside the sections, labels for the search fields, reflow at 320 px and 200 % text, a permission
  state for non-admin users, auth errors that are only logged.
- Input boundary and toggle-track contrast (WCAG 1.4.11) unless the owner decides otherwise (decision Q3); it stays a
  known gap in `contrast.md`.
- Navigation items as links instead of buttons; `eslint-plugin-jsx-a11y` (backlog).
