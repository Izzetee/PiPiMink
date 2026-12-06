# Tasks: ui-a11y-sections

Starts after the owner's plan OK with the answers to Q1 to Q3 and a `design: approved` line in design.md ("Design
approval"). Branch `fix/ui-a11y-sections` from current `main`. Paths below are relative to `web/console/src/` unless
they start with `product/`, `openspec/` or `CHANGELOG.md`. Each test is written first and fails before its code task.

## 1. Admin access state and rejected key

- [ ] 1.1 Extend `api/client.test.ts` with the scenarios "Rejected key", "Key replaced meanwhile" (deferred `fetch`)
  and "No stored key", and `App.test.tsx` with the scenarios of "Admin access state replaces the console pages" and
  "Admin access state content" (mocked `useAuth` and `useSetupStatus`, path set with `window.history.pushState`); new
  `App.auth.test.tsx` with the scenarios "Start with a rejected key" and "Key rejected after start" (real `useAuth`,
  `useSetupStatus` and `api/client`, `fetch` stub answering like the server, stub Providers page; design D10); check:
  `cd web/console && npx vitest run src/api/client.test.ts src/App.test.tsx src/App.auth.test.tsx` fails on the new
  cases only
- [ ] 1.2 `api/client.ts`: `clearApiKey`, `subscribeApiKey`, the `pipimink-api-key` event from `setApiKey` and
  `clearApiKey`, and the sent-key rule on `401` (clear only while the stored key equals the sent one); `api/auth.ts`:
  `fetchAuthMe` without `X-API-Key` (design D3, D4); check: the client tests and `src/hooks/useAuth.test.ts` pass
- [ ] 1.3 New `components/shell/AdminRequired.tsx` (exported from `components/shell/index.ts`) and the gate in
  `App.tsx` with `useSyncExternalStore` (design D2, D3; classes copied from the Providers key prompt); check: the
  `App.test.tsx` and `App.auth.test.tsx` cases pass and `npx vitest run src/design-os.test.ts` still passes (contrast
  and field-border scans cover the new file)
- [ ] 1.4 Design OS: the "Signed-in non-admin" state of `product/sections/{model-dashboard,provider-management,config-and-benchmarks,settings,auth}/spec.md`
  and the analytics equivalent describe the admin access state; `product/shell/spec.md` States gets "Admin access
  required"; the "User" line of `product/product-overview.md` says what a non-admin sees; check:
  `grep -c 'Known gap: design a permission state' product/sections/*/spec.md` prints `0` for every file and
  `grep -c 'Admin access required' product/shell/spec.md` prints at least `1`

## 2. Users page errors

- [ ] 2.1 New `pages/UsersPage.test.tsx` (mocked `@/api/auth`) with the scenarios of "Users page errors are alerts";
  check: it fails before 2.2
- [ ] 2.2 `pages/UsersPage.tsx`: error state and dismissible `role="alert"` banner, no `console.error` (design D5);
  check: `UsersPage.test.tsx` passes and `grep -c 'console.error' web/console/src/pages/UsersPage.tsx` prints `0`
- [ ] 2.3 `product/sections/auth/spec.md` Error state and Accessibility describe the alert; check:
  `grep -c 'logged to the browser console' product/sections/auth/spec.md` prints `0`

## 3. Section dialogs

- [ ] 3.1 New `hooks/useDialog.test.tsx` for the scenarios "Focus stays inside", "Escape handled inside", "Focus
  returns" and "Opener gone"; new `components/provider-management/ConfirmDialog.test.tsx` and `ProviderModal.test.tsx`
  for "Confirmation dialog", "Form dialog", "Focus moves in" and "Escape cancels"; check: they fail before 3.2 and 3.3
- [ ] 3.2 New `hooks/useDialog.ts` (`wrapTab`, `useReturnFocus`, `useDialog`, design D6); `components/shell/AppShell.tsx`
  uses `wrapTab` instead of its own loop; check: `useDialog.test.tsx` and the unchanged
  `components/shell/AppShell.test.tsx` pass
- [ ] 3.3 Wire the eight dialogs per the table of design D7 (`ConfirmDialog`, `ProviderModal`, `RunBenchmarksDialog`,
  the three dialogs of `ApiKeyVault`, `AddLocalUserDialog` and the delete user dialog of `UsersTab`, first extracted
  into `DeleteUserDialog`, mounted only while a user is chosen and owning the reason, design D6), close buttons
  named "Close"; check: the tests of 3.1 pass and
  `grep -rho 'aria-modal="true"' web/console/src --include=*.tsx --exclude=*.test.tsx | wc -l` prints `9`
- [ ] 3.4 Accessibility sections of `product/sections/{provider-management,config-and-benchmarks,settings,auth}/spec.md`
  describe the dialogs (role, name, focus, Escape); check:
  `grep -c 'without a promised focus trap\|no .role="dialog"., focus trap or Escape' product/sections/*/spec.md` prints
  `0` for every file

## 4. Focus after inline section actions

- [ ] 4.1 New `components/model-dashboard/ModelDetailPanel.test.tsx`, `components/config-and-benchmarks/TaskCard.test.tsx`,
  `components/config-and-benchmarks/BenchmarksTab.test.tsx` and `components/auth/UsersTab.test.tsx` for the scenarios
  of "Focus after inline section actions" and "User row actions menu" (open, close and reopen of the delete user
  dialog); check: they fail before 4.2 to 4.4
- [ ] 4.2 Inline confirmations of `ModelDetailPanel` and `TaskCard`: named group, Cancel `autoFocus`, focus return to
  the trigger, `main` after a confirmed deletion (design D8); check: `ModelDetailPanel.test.tsx` and `TaskCard.test.tsx`
  pass
- [ ] 4.3 `TaskForm`: `useReturnFocus()` and `autoFocus` on its first field (design D8); check:
  `BenchmarksTab.test.tsx` passes
- [ ] 4.4 `UsersTab` row actions: name, `aria-expanded`, `aria-controls`, Escape, focus before the delete dialog
  (design D8); check: `UsersTab.test.tsx` passes
- [ ] 4.5 `product/sections/config-and-benchmarks/spec.md` (task form inline, confirmation focus),
  `product/sections/model-dashboard/spec.md` (reset and delete confirmation focus) and `product/sections/auth/spec.md`
  (row actions) Accessibility lines; check: `grep -c 'task form and run dialog' product/sections/config-and-benchmarks/spec.md`
  prints `0`

## 5. Icon-only button names and target size

- [ ] 5.1 Extend `design-os.test.ts` with the icon-only button scan (name and size rules, explicit width and height
  classes win over icon plus padding, switches excepted from size), the fixtures of "Unnamed icon button" and "Small
  icon button", and the model configuration switch hit-area check
  (design D9); new `components/model-dashboard/BenchmarkLog.test.tsx` for "Named log control"; check:
  `cd web/console && npx vitest run src/design-os.test.ts` fails and names the current unnamed and small buttons
- [ ] 5.2 Names, `aria-pressed` and `aria-expanded` per design D9 in `ProviderDetail`, `FloatingActionBar`,
  `BenchmarkLog`, `ModelDetailPanel`, `RoutingDecisionsList`, `TaskCard`, `TaskForm`, `GroupsTab`, `ApiKeyVault`,
  `AuthProviderTab`, `SettingField` and `SetupPage`; check: the name rule of the scan and `BenchmarkLog.test.tsx` pass
- [ ] 5.3 Padding fixes and the switch hit area per design D9 in `BenchmarkLog`, `AuthProviderTab`, `SettingField`,
  `ApiKeyVault`, `TaskCard`, `UsersTab`, `RoutingDecisionsList`, `GroupsTab` and `ModelConfigTable`; check: the whole
  `design-os.test.ts` passes and `grep -rho 'role="switch"' web/console/src --include=*.tsx | wc -l` still prints `8`
- [ ] 5.4 `product/shell/spec.md` Accessibility: icon-button names, the 24 px rule and the spacing list of design D9;
  the section Accessibility lines that mention `title`-only or unnamed icon buttons; check:
  `grep -c 'title. only\|has no name\|rely on icons and .title. text' product/shell/spec.md product/sections/*/spec.md`
  prints `0` for every file

## 6. Backlog, changelog and final checks

- [ ] 6.1 "Known gaps" of `product/product-roadmap.md` and `product/design-system/contrast.md`, the remaining-gap
  sentence of `product/shell/spec.md` and the backlog line of `openspec/project.md` name `ui-a11y-controls` with the
  list of proposal "Out of scope"; `CHANGELOG.md` line under `[Unreleased]` (admin access state, rejected key, Users
  errors, dialogs, focus, icon buttons); check: `grep -c 'ui-a11y-sections' product/product-roadmap.md
  product/design-system/contrast.md product/shell/spec.md openspec/project.md` prints `0` for every file and
  `npx markdownlint-cli2 "product/**/*.md" CHANGELOG.md openspec/project.md` passes
- [ ] 6.2 `cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test && npm run build`, then
  `go build ./...` and `go test -short ./...` (the binary embeds `web/console/dist`); `npx markdownlint-cli2 "**/*.md"
  "#node_modules"`; the secret grep and the public text check of `AGENTS.md` print `0`; `openspec validate --all
  --strict` passes; the guardrail path count of `AGENTS.md` prints `0`

## Handoff

- Owner answers Q1 to Q3 at the plan gate and gives the design waiver (Q2 a) or approves a Penpot frame for the admin
  access state; nothing is built before "Start".
- Owner merges or gives a GO line; the PR touches no guardrail path.
- Optional before the next release: owner signs in through OAuth with a non-admin account and visits all six pages,
  once with a wrong admin key stored before the sign-in and once with a key that the server stops accepting while the
  console is open; walks every section dialog and inline confirmation with the keyboard only and with a screen reader
  in both themes; checks the target sizes of the spacing list with the browser's element inspector.
- Next: plan `ui-a11y-controls` (form labels, tabs, sort headers and row keyboard, pressed states, custom selects,
  reflow).
