# Tasks: ui-a11y-shell

Starts after `ui-a11y-tokens` is merged; rebase the branch on that `main` first.

## 1. Tests first

- [x] 1.1 Extend `web/console/src/design-os.test.ts` with the `app.css` assertions for the reduced-motion block (S6) and
  the `main:has([data-bottom-bar])` rules, and the `data-bottom-bar` check of the three bar components (S4); check:
  `cd web/console && npx vitest run src/design-os.test.ts` fails and names the missing rules
- [x] 1.2 Write `web/console/src/components/shell/AppShell.test.tsx` for the scenarios of "Labelled and
  keyboard-operable sidebar navigation", "Mobile navigation drawer" and "User menu keyboard behaviour" (`user-event`,
  stubbed `matchMedia` with a controllable listener); check: it fails before task 2
- [x] 1.3 Write `components/model-dashboard/ModelDashboard.test.tsx`, `components/model-dashboard/OperationProgress.test.tsx`,
  `components/settings/SaveBar.test.tsx`, `pages/ModelsPage.test.tsx` (mocked `@/api` rejecting the model list) and
  extend `App.test.tsx` (loading status) for the scenarios of "Status messages"; check: they fail before task 4

## 2. Shell

- [x] 2.1 `MainNav` and the desktop `aside` of `AppShell`: `aria-label="Main"`, `aria-current="page"`, expansion on
  focus within with `data-expanded`, `relative z-50` on the `aside` (S1, S4); check: the navigation scenarios of
  `AppShell.test.tsx` pass and `grep -c 'relative z-50' web/console/src/components/shell/AppShell.tsx` prints `1`
- [x] 2.2 Mobile drawer: menu button name and state, `role="dialog"`, `inert` while closed and on the content column
  while open, focus on open, Tab wrap, Escape unless prevented, close button, backdrop, focus return to the menu button,
  focus to `main` (`tabIndex={-1}`, `-outline-offset-2`) after a choice and at the desktop breakpoint, backdrop and
  drawer above `z-50` (S2); check: the drawer scenarios of `AppShell.test.tsx` pass
- [x] 2.3 `UserMenu`: `aria-expanded`, `aria-controls`, Escape with focus return and `preventDefault` (S3); check: the
  user menu scenario and the scenario "Escape in the user menu of the drawer" of `AppShell.test.tsx` pass

## 3. Focus not obscured and reduced motion

- [x] 3.1 `data-bottom-bar` on `SaveBar`, `FloatingActionBar` and the `BenchmarkLog` pill, `data-bottom-bar="tall"` on
  the open `BenchmarkLog` panel, the two `main:has()` rules in `app.css`, the `h-20` spacer of `Settings.tsx` removed
  (S4); the reduced-motion block in `app.css` (S6); check: the `app.css` and data-attribute assertions of
  `design-os.test.ts` pass and `grep -c 'h-20' web/console/src/components/settings/Settings.tsx` prints `0`

## 4. Status messages

- [x] 4.1 `role="alert"` on the error banners of `ModelsPage`, `ProvidersPage`, `ConfigPage`, `SettingsPage`,
  `AnalyticsPage` and the three setup errors; `role="status"` with "Loading" text on the spinners of Models, Providers,
  Config, Settings, Users and `App.tsx` and on the Analytics loading line; the mounted operation status in
  `ModelDashboard` and the progress bars of `OperationProgress`; the mounted status of `SaveBar` (S5); check: the tests
  of task 1.3 pass and the scenario "Every page error and loading state has a role" prints the stated counts

## 5. Design OS and docs

- [x] 5.1 `product/shell/spec.md` (Layout, Navigation, User menu, Accessibility), the Accessibility sections of the seven
  `product/sections/*/spec.md` (fixed status, alert, loading and bar gaps removed, remaining gaps pointing to
  `ui-a11y-sections`), `product/product-roadmap.md` "Known gaps" (S8); check: `design-os.test.ts` passes,
  `npx markdownlint-cli2 "product/**/*.md"` passes, `grep -c 'ui-a11y-shell' product/shell/spec.md
  product/product-roadmap.md` prints `0` for both files and `grep -c 'ui-a11y-sections' product/shell/spec.md` prints at
  least `1`
- [x] 5.2 `CHANGELOG.md` line under `[Unreleased]` (keyboard shell, mobile drawer, status messages, bottom bars no longer
  hide focus, reduced motion); check: `npx markdownlint-cli2 CHANGELOG.md` passes

## 6. Final checks

- [x] 6.1 `cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test && npm run build`, then
  `go build ./...` (the binary embeds `web/console/dist`); `npx markdownlint-cli2 "**/*.md" "#node_modules"`; secret
  grep and public text check print `0`; `openspec validate --all --strict` passes

## Handoff

- Owner merges or gives a GO line; the PR touches no guardrail path.
- Optional before the next release: owner checks the console with the keyboard only and with a screen reader in both
  themes (drawer on a narrow window, settings with pending changes, a model selection and a running benchmark with the
  log open), and once with reduced motion switched on in the system settings.
- Next: `penpot-enable` builds the Penpot library from the `product/design-system/` files; `ui-a11y-sections` stays in
  the backlog.
