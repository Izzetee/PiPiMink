# Proposal: ui-a11y-shell

Part 2 of 2 of the console accessibility work planned as `ui-a11y` (split after plan review round 1; see
`ui-a11y-tokens` design D11). It starts after `ui-a11y-tokens` is merged.

## Why

`design-os-bootstrap` documented that the console shell and its status messages are not usable with a keyboard or a
screen reader (`product/shell/spec.md`, the section specs): the collapsed sidebar names its items with a hover-only
tooltip and never expands for keyboard users, nothing has `aria-current`, `aria-expanded` or Escape handling, the closed
mobile drawer stays focusable and the open one does not contain focus, async errors and progress are not status
messages, fixed bottom bars can hide the focused control (WCAG 2.4.11) and motion ignores the reduced-motion preference.
`ui-a11y-tokens` fixed colours, focus outline and switches; this change fixes the behaviour.

## What Changes

- **Navigation**: labelled `nav` landmark; the active item carries `aria-current="page"`; keyboard focus expands the
  collapsed desktop sidebar like hover does.
- **Mobile drawer**: the menu button has a name, `aria-expanded` and `aria-controls`; the drawer is a labelled modal
  dialog that is inert while closed; opening moves focus in and makes the content behind it inert; Tab and Shift+Tab wrap
  inside it; Escape (unless a nested user menu takes it), a new close button and the backdrop close it and return focus
  to the menu button; choosing an item closes it and moves focus to the page content; reaching the desktop breakpoint
  closes it and moves focus to the page content.
- **User menu**: disclosure with `aria-expanded` and `aria-controls`; Escape closes it and returns focus.
- **Focus not obscured**: while the settings save bar, the model selection bar or the benchmark log is shown, the content
  area reserves bottom space and scroll padding for it; the sidebar, the drawer and the user menu stack above the bars.
- **Status messages**: page error banners (Models, Providers, Config, Settings, Analytics) and the three setup errors are
  alerts; page loading indicators (Models, Providers, Config, Settings, Users, Analytics and the full-screen one) are
  status messages with text; a status element that stays mounted announces when a model operation starts, finishes or
  fails and how many settings changes are unsaved; progress bars expose their value.
- **Reduced motion**: with `prefers-reduced-motion: reduce` transitions and the menu fade-in stop; spinners keep turning.
- **Design OS**: `shell/spec.md` and the Accessibility sections of the seven section specs describe the fixed state; the
  remaining gaps point to `ui-a11y-sections`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `console-accessibility` (created by `ui-a11y-tokens`): adds the requirements for the sidebar navigation, the mobile
  drawer, the user menu, focus not obscured by the fixed bars, status messages and reduced motion.

## Impact

- Code: `web/console/src/app.css`, `components/shell/AppShell.tsx`, `MainNav.tsx`, `UserMenu.tsx`, the pages
  `ModelsPage`, `ProvidersPage`, `ConfigPage`, `SettingsPage`, `AnalyticsPage`, `UsersPage`, `SetupPage`, `App.tsx`,
  `components/model-dashboard/ModelDashboard.tsx`, `OperationProgress.tsx`, `FloatingActionBar.tsx`, `BenchmarkLog.tsx`,
  `components/settings/SaveBar.tsx` and `Settings.tsx`; new tests `components/shell/AppShell.test.tsx`,
  `components/model-dashboard/ModelDashboard.test.tsx`, `components/model-dashboard/OperationProgress.test.tsx`,
  `components/settings/SaveBar.test.tsx`, `pages/ModelsPage.test.tsx`, extended `design-os.test.ts` and `App.test.tsx`.
  Docs: `product/shell/spec.md`, the seven `product/sections/*/spec.md`, `product/product-roadmap.md`, `CHANGELOG.md`.
- Database schema: none. HTTP API: none. Environment variable names: none. `providers.json` fields: none. Docker image:
  none (same Dockerfile; the embedded console bundle changes).
- No new dependency. No guardrail path (`.pi/`, `AGENTS.md`, `.github/`, `openspec/config.yaml`, `docs/agents.md`,
  `.gitignore`).
- Look: a close button in the mobile drawer, the desktop sidebar expands on keyboard focus, extra space below the page
  content while a bottom bar is shown, no transitions with reduced motion. Covered by the owner's design waiver
  (design.md, "Design approval").
- Depends on `ui-a11y-tokens` (focus outline, class swaps in the same files).

## Out of scope

- Colour, border, switch and focus-outline work (`ui-a11y-tokens`).
- Remaining gaps for a follow-up `ui-a11y-sections`: dialogs in the sections (`role="dialog"`, focus trap, Escape in
  provider, config, settings and auth modals), tab roles, keyboard-operable sort headers with `aria-sort`, names for
  icon-only buttons inside the sections (the benchmark log's minimise button, the selection bar's deselect button),
  labels for the search fields, target size of small icon buttons (2.5.8), reflow at 320 px and 200 % text, a
  permission state for non-admin users, auth errors that are only logged.
- Focus moving to the page on desktop navigation (the sidebar keeps focus, as today); navigation items as links;
  `eslint-plugin-jsx-a11y` (backlog).
