# Tasks: ui-a11y-tokens

## 1. Tests first

- [ ] 1.1 Extend `web/console/src/design-os.test.ts` with the contrast table check (D2), the code scan with its text,
  field-border, switch and `outline-none` rules and the plan-review fixtures (D3), and the `app.css` assertions for the
  focus rule, the `[data-inverse]` outline, the placeholder rule and the class-based dark variant (D4, D5, D8); check:
  `cd web/console && npx vitest run src/design-os.test.ts` passes the fixture cases and fails on the current files,
  naming `textFaint`, `text-slate-400`, `dark:text-slate-500`, a field border, a switch track and `outline-none`
- [ ] 1.2 Write `web/console/src/components/settings/SettingField.test.tsx` for the scenario "Setting toggle"; check: it
  fails before task 3.4

## 2. Tokens and contrast table

- [ ] 2.1 Update `product/design-system/colors.json` (D1: `textFaint`, status `text`, new `placeholder`, status `fill`
  and `fillHover` for error and warning, `focusRing`, `fieldBorder`, new `toggleOn` and `toggleOff`) and rewrite
  `product/design-system/contrast.md` as the checked tables of D2 (all required rows, the inverse-surface rows, the
  scan's limits and a "Known gaps" section naming `ui-a11y-shell` and `ui-a11y-sections`); check: the table tests of
  `design-os.test.ts` pass and `npx markdownlint-cli2 "product/**/*.md"` passes

## 3. Console colours, borders, switches, focus, placeholder, theme

- [ ] 3.1 `web/console/src/app.css`: class-based dark variant (D8), `:focus-visible` rule with dark override and
  `[data-inverse]` rule (D4), placeholder rule (D5); check: the `app.css` assertions pass, `cd web/console && npm run
  build` passes and `cat dist/assets/*.css | grep -c 'prefers-color-scheme'` prints `0`
- [ ] 3.2 Apply the mechanical text and filled-button mapping of D1 in `web/console/src`, then fix every string the
  scan flags by the D1 rules (`textSecondary` on muted surfaces and hover backgrounds, dark overrides in the same string,
  `textMuted` for meaningful light `slate-300` and dark `slate-600` text, `aria-hidden="true"` on decorative glyphs and
  icons only); fix `SaveBar` (dark secondary line `slate-300`) and `BenchmarkLog` (scores `slate-400`, separator
  `aria-hidden`) to their `contrast.md` rows and add `data-inverse` to both roots; list the muted-background containers
  with muted-text children and their mapping for the PR text (D3); check: the text part of the scan passes and
  `grep -rhoE '(^|[^:a-z-])text-slate-400\b|dark:text-slate-500|text-(amber|emerald)-600\b|text-red-500\b|bg-red-500 text-white|bg-amber-600 text-white' web/console/src --include=*.tsx --exclude=SaveBar.tsx --exclude=BenchmarkLog.tsx | wc -l`
  prints `0`
- [ ] 3.3 Field borders to `fieldBorder` on the native form controls and the custom select trigger of
  `SettingField.tsx`; toggle tracks to `toggleOff` and `toggleOn` (D6); check: the field-border and switch parts of the
  scan pass and `grep -c 'border-slate-500' web/console/src/components/settings/SettingField.tsx` prints at least `1`
- [ ] 3.4 The seven toggles get `role="switch"`, `aria-checked` and a name (D7); check: `SettingField.test.tsx` passes,
  the switch part of the scan passes and `grep -rho 'role="switch"' web/console/src --include=*.tsx | wc -l` prints `7`
- [ ] 3.5 Remove every `outline-none` variant and the translucent `focus:ring-*` classes, add `-outline-offset-2` to
  focusable elements that touch the edge of an `overflow-hidden` or `overflow-auto` ancestor (D4), remove the 15
  `placeholder:text-*` classes (D5); check: the `outline-none` part of the scan passes and
  `grep -rhoE 'outline-none|focus:ring-[a-z]+-[0-9]+/[0-9]+|placeholder:text-' web/console/src --include=*.tsx | wc -l`
  prints `0`

## 4. Design OS and docs

- [ ] 4.1 The "Focus indication" bullet and the intro line of the Accessibility section of `product/shell/spec.md`
  (remaining gaps for `ui-a11y-shell` and `ui-a11y-sections`), the Accessibility sections of the seven
  `product/sections/*/spec.md` (roles from `contrast.md`, named switches where the section has toggles, the
  `model-dashboard` header-contrast gap removed) and the "Known gaps" of `product/product-roadmap.md` (D10); check:
  `design-os.test.ts` passes, `npx markdownlint-cli2 "product/**/*.md"` passes,
  `grep -c 'fails contrast' product/sections/model-dashboard/spec.md` prints `0` and
  `grep -c 'outline-none. appears' product/shell/spec.md` prints `0`
- [ ] 4.2 `openspec/project.md` roadmap: rows `ui-a11y-tokens` (depends on `design-os-bootstrap`) and `ui-a11y-shell`
  (depends on `ui-a11y-tokens`) before `penpot-enable`, which then depends on `ui-a11y-tokens`; `ui-a11y-sections` in
  the backlog; `CHANGELOG.md` line under `[Unreleased]` (colour contrast, field borders and switch tracks, named
  switches, visible focus, theme toggle now applies); check: `npx markdownlint-cli2 openspec/project.md CHANGELOG.md`
  passes

## 5. Final checks

- [ ] 5.1 `cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test && npm run build`, then
  `go build ./...` (the binary embeds `web/console/dist`); `npx markdownlint-cli2 "**/*.md" "#node_modules"`; secret
  grep and public text check print `0`; `openspec validate --all --strict` passes

## Handoff

- Owner merges or gives a GO line; the PR touches no guardrail path.
- Optional before the next release: owner checks the console in both themes with the keyboard only (outline visible and
  not clipped in tables, cards and dropdowns) and switches the theme in the user menu against the system setting.
- Next: `ui-a11y-shell` (planned in the same plan branch), then `penpot-enable` builds the Penpot library from the
  updated `product/design-system/` files.
