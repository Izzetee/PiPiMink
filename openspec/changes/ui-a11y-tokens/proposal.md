# Proposal: ui-a11y-tokens

Part 1 of 2 of the console accessibility work planned as `ui-a11y` (split after plan review round 1, design D11). Part 2
is `ui-a11y-shell` (keyboard shell, status messages, focus not obscured, reduced motion); it starts after this change is
merged.

## Why

`design-os-bootstrap` documented the console's accessibility gaps as known gaps (`product/design-system/contrast.md`,
`product/shell/spec.md`, the section specs). This change fixes the visual half: faint grey, light-theme status and accent
text fail contrast (WCAG 1.4.3), form field borders and toggle tracks are barely visible (1.4.11), focus is suppressed
(`outline-none`) or shown by a ring at 1.5:1 (2.4.7), the toggles are unnamed buttons without a state (4.1.2), and the
theme toggle has no visible effect because Tailwind's `dark:` variant follows only the system preference. The next change
`penpot-enable` builds the Penpot library from `product/design-system/`; fixing the tokens first means the library
starts from accessible values instead of copying the gaps.

## What Changes

- **Colour roles** (`product/design-system/colors.json`, checked tables in `contrast.md`, design D1 and D2): every text
  role reaches 4.5:1 on each background it is listed on, in both themes: faint text light `slate-400` to `slate-500`,
  dark `slate-500` to `slate-400`; light status text `emerald-700`, `amber-700`, `red-700`; a new `placeholder` role. On
  `surfaceMuted` and `field` only `textStrong`, `text` and `textSecondary` are listed (muted grey and links fail there).
  New status `fill` and `fillHover` roles for filled error and warning buttons with white text (`red-600`/`red-700`,
  `amber-700`/`amber-800`). Non-text roles reach 3:1: focus ring solid `indigo-600` (light) and `indigo-400` (dark),
  `fieldBorder` `slate-500` (light) and `slate-400` (dark), new `toggleOn` and `toggleOff` track roles.
- **Console code follows the roles**: the text, background, border and track classes in `web/console/src` that fail are
  replaced (about 340 mechanical text swaps, about 100 swaps the code scan flags on muted surfaces, filled buttons and
  missing dark overrides, about 77 field border swaps, 7 toggle tracks), placeholders get one base rule, one global
  `:focus-visible` outline replaces `outline-none` and the translucent focus rings.
- **Toggles are switches**: the seven on/off toggles get `role="switch"`, `aria-checked` and an accessible name.
- **Theme toggle** (owner decision Q2 a): Tailwind's `dark:` variant follows the `dark` class that the theme toggle sets.
- **Checks**: `design-os.test.ts` checks the contrast tables against the tokens and scans the console source for text,
  field border and switch track colours, with regression fixtures for the cases plan review found (D3).
- **Design OS**: `contrast.md`, `colors.json`, the focus bullet of `shell/spec.md`, the Accessibility sections of all
  seven section specs and the known gaps of `product-roadmap.md` describe the fixed state; remaining gaps point to
  `ui-a11y-shell` or `ui-a11y-sections`.

## Capabilities

### New Capabilities

- `console-accessibility`: contrast of the console's colour roles, text, field borders and switch tracks, a visible
  focus indicator, named toggle switches and a theme toggle that controls the dark styles. `ui-a11y-shell` adds the
  shell, status-message, focus-obscuring and motion requirements to the same capability.

### Modified Capabilities

None.

## Impact

- Code: `web/console/src/app.css`, most component and page files under `web/console/src/` (class swaps), the seven toggle
  buttons in `components/settings/SettingField.tsx`, `components/auth/AuthProviderTab.tsx`,
  `components/config-and-benchmarks/TaskCard.tsx`, `components/provider-management/ProviderModal.tsx`,
  `components/provider-management/ProviderDetail.tsx` (two) and `components/model-dashboard/ModelDashboard.tsx`; tests
  `design-os.test.ts` (extended) and `components/settings/SettingField.test.tsx` (new). Docs: `product/design-system/*`,
  `product/shell/spec.md`, the seven `product/sections/*/spec.md`, `product/product-roadmap.md`, `openspec/project.md`
  (roadmap rows), `CHANGELOG.md`.
- Database schema: none. HTTP API: none. Environment variable names: none. `providers.json` fields: none. Docker image:
  none (same Dockerfile; the embedded console bundle changes).
- No new dependency. No guardrail path (`.pi/`, `AGENTS.md`, `.github/`, `openspec/config.yaml`, `docs/agents.md`,
  `.gitignore`).
- Look: greys, status and accent text one or two steps darker, darker field borders and off-state toggle tracks, filled
  red and amber buttons one step darker, a solid outline on keyboard focus, and the theme toggle takes effect. The owner
  waived the Penpot design step for this work (design.md, "Design approval").
- Depends on `design-os-bootstrap` (merged). `ui-a11y-shell` and `penpot-enable` follow and build on the updated tokens.

## Out of scope

- Everything in `ui-a11y-shell`: navigation landmark and `aria-current`, keyboard expansion of the sidebar, the mobile
  drawer and user menu keyboard behaviour, alerts and status messages, focus not obscured by the fixed bottom bars
  (2.4.11), reduced motion.
- Remaining gaps for a follow-up `ui-a11y-sections`: dialogs in the sections (`role="dialog"`, focus trap, Escape), tab
  roles, keyboard-operable sort headers with `aria-sort`, names for icon-only buttons, labels for the search fields,
  target size of small icon buttons (2.5.8), reflow at 320 px and 200 % text, a permission state for non-admin users,
  auth errors that are only logged.
- Colour fills that carry no information of their own because a text value or label sits next to them (progress bar
  fills, chart bars, status dots, score bars); native checkboxes and the range input, which keep the browser's
  appearance (1.4.11 exempts it).
- Text whose background comes from a parent element is checked by the contrast table rules and the review, not by the
  code scan (design D3); a rendered-page contrast check is backlog.
- Redesigns, new features, Penpot (`penpot-enable`); navigation items as links; `eslint-plugin-jsx-a11y` (backlog).
