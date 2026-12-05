# Tasks: ui-a11y

## 1. Tests first

- [ ] 1.1 Extend `web/console/src/design-os.test.ts` with the contrast table check (D2), the code scan with the
  `outline-none` count (D3) and the `app.css` assertions for the focus rule, the placeholder rule, the reduced-motion
  block and the class-based dark variant (D4, D5, D8, D9); check: `cd web/console && npx vitest run src/design-os.test.ts`
  fails on the current files and names `textFaint`, `text-slate-400`, `dark:text-slate-500` and `outline-none`
- [ ] 1.2 Write `web/console/src/components/shell/AppShell.test.tsx` for the scenarios of the requirements "Labelled and
  keyboard-operable sidebar navigation", "Mobile navigation drawer" and "User menu keyboard behaviour" (`user-event`,
  stubbed `matchMedia`); check: it fails before task 4
- [ ] 1.3 Write `components/model-dashboard/OperationProgress.test.tsx`, `components/settings/SaveBar.test.tsx`,
  `pages/ModelsPage.test.tsx` (mocked `@/api` rejecting the model list) and extend `App.test.tsx` (loading status) for
  the scenarios of "Status messages"; check: they fail before task 5

## 2. Tokens and contrast table

- [ ] 2.1 Update `product/design-system/colors.json` (D1: `textFaint`, status text, new `placeholder`, `focusRing`) and
  rewrite `product/design-system/contrast.md` as the checked pair tables of D2, including the inverse-surface rows and a
  "Known gaps" section that keeps input boundaries and toggle tracks (Q3 default); check: the token rows of
  `design-os.test.ts` pass and markdownlint passes

## 3. Console colours, focus, placeholder, motion, theme

- [ ] 3.1 `web/console/src/app.css`: class-based dark variant (D9, if Q2 is a), `:focus-visible` rule (D4), placeholder
  rule (D5), reduced-motion block (D8); check: the `app.css` assertions pass, `cd web/console && npm run build` passes
  and `cat dist/assets/*.css | grep -c 'prefers-color-scheme'` prints `0`
- [ ] 3.2 Swap the failing text classes in `web/console/src` by the D1 mapping, fix the inverse surfaces of `SaveBar`
  and `BenchmarkLog` to their `contrast.md` rows, mark separator glyphs `aria-hidden="true"`, give the `ScoreMatrix`
  empty-cell dash `textMuted`; check: the code scan passes, and
  `grep -rhoE '(^|[^:a-z-])text-slate-400\b|dark:text-slate-500|text-(amber|emerald)-600\b|text-red-500\b' web/console/src --include=*.tsx --exclude=SaveBar.tsx --exclude=BenchmarkLog.tsx | wc -l`
  prints `0`
- [ ] 3.3 Remove every `outline-none` variant and the translucent `focus:ring-*` classes (D4), set the inverse surfaces'
  outline colour to `indigo-400`, remove the 15 `placeholder:text-*` classes (D5); check:
  `grep -rhoE 'outline-none|focus:ring-[a-z]+-500/[0-9]+|placeholder:text-' web/console/src --include=*.tsx | wc -l`
  prints `0`

## 4. Shell

- [ ] 4.1 `MainNav` and the desktop `aside` of `AppShell`: `aria-label="Main"`, `aria-current="page"`, expansion on focus
  within with `data-expanded` (D6); check: the navigation scenarios of `AppShell.test.tsx` pass
- [ ] 4.2 Mobile drawer: menu button name and state, `role="dialog"`, `inert` while closed and on the content column
  while open, focus on open, Escape, close button, backdrop, focus return, close at the desktop breakpoint (D6); check:
  the drawer scenarios of `AppShell.test.tsx` pass
- [ ] 4.3 `UserMenu`: `aria-expanded`, `aria-controls`, Escape with focus return (D6); check: the user menu scenario of
  `AppShell.test.tsx` passes

## 5. Status messages

- [ ] 5.1 `role="alert"` on the error banners of `ModelsPage`, `ProvidersPage`, `ConfigPage`, `SettingsPage` and the
  three setup errors; `role="status"` with "Loading" text on the page spinners and the `App.tsx` spinner; status and
  progress bars in `OperationProgress`; status on the `SaveBar` summary (D7); check: the tests of task 1.3 pass and
  `grep -c 'role="alert"' web/console/src/pages/{ModelsPage,ProvidersPage,ConfigPage,SettingsPage}.tsx` prints `1` for
  each file and `grep -c 'role="alert"' web/console/src/pages/SetupPage.tsx` prints `3`

## 6. Design OS and docs

- [ ] 6.1 `product/shell/spec.md` (Layout, Navigation, User menu, Accessibility), the Accessibility sections of
  `product/sections/model-dashboard/spec.md`, `settings/spec.md` and `setup/spec.md` (fixed gaps removed, remaining gaps
  pointing to `ui-a11y-sections`), `product/product-roadmap.md` known gaps (D11); check: `design-os.test.ts` passes,
  markdownlint passes, `grep -c 'later .ui-a11y' product/shell/spec.md` prints `0`
- [ ] 6.2 `openspec/project.md` roadmap: `ui-a11y` before `penpot-enable` (which then depends on it) and
  `ui-a11y-sections` in the backlog; `CHANGELOG.md` line under `[Unreleased]` (contrast, focus, keyboard shell, status
  messages, reduced motion, theme toggle now applies); check: markdownlint passes

## 7. Final checks

- [ ] 7.1 `cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test && npm run build`, then
  `go build ./...` (the binary embeds `web/console/dist`); `npx markdownlint-cli2 "**/*.md" "#node_modules"`; secret
  grep and public text check print `0`; `openspec validate --all --strict` passes

## Handoff

- Owner answers Q1 (design gate), Q2 (theme toggle fix) and Q3 (input boundaries) at the plan gate; for Q1 (a) his
  waiver is recorded as the design approval of this change.
- Owner merges or gives a GO line; the PR touches no guardrail path.
- Optional before the next release: owner checks the console with the keyboard only and with a screen reader in both
  themes, and once with reduced motion switched on in the system settings.
- Next change `penpot-enable` builds the Penpot library from the updated `product/design-system/` files.
