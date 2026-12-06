# Proposal: ui-a11y-sections

Follow-up of `ui-a11y-tokens` and `ui-a11y-shell` (both archived). It closes the section-level gaps those changes and the
Design OS files (`product/`) leave for `ui-a11y-sections`, except the control-level ones that move to a follow-up
`ui-a11y-controls` (design D1, decision Q1).

## Why

A signed-in OAuth user without the admin role gets no usable console: every page calls admin-only routes, each `401`
sends the browser to `/auth/login`, the identity provider signs the user straight back in and the console lands on
Models again (`product/sections/*/spec.md`, "Signed-in non-admin"). A stored admin API key that the server rejects
causes the same bounce, and at start it even hides the session, so the console shows its sign-in page after every
sign-in. The Users page logs its errors to the browser console only. The eight section dialogs have no
dialog role, no name, no focus handling and no Escape; inline confirmations and the inline task form drop keyboard
focus to the document body. Icon-only buttons have no accessible name or only a `title`, and several are smaller than
the 24 by 24 px minimum of WCAG 2.2 2.5.8.

## What Changes

- **Admin access state**: with OAuth on, a signed-in user without the admin role and without a stored admin API key
  sees an "Admin access required" state instead of each of the six console pages; the console makes no admin request
  for them. The state names the user and offers a labelled admin API key field when the instance has an admin key.
  Navigation and user menu stay. Server authorization does not change.
- **Rejected admin key**: a `401` answer to a request that carried the stored admin API key removes the stored key,
  unless a new key replaced it meanwhile, and no longer leaves the console for `/auth/login`; the page shows the error,
  and a non-admin user sees the admin access state again. A `401` without a stored key still leads to the sign-in page
  (expired session). The console asks for the signed-in user without the stored key, so a rejected key no longer hides
  the session at start and the identity never depends on the key.
- **Users page errors**: failures to load or change auth data are shown as an alert on the page instead of only being
  logged.
- **Section dialogs** (add and edit provider, delete provider, run benchmarks, add, update and delete API key, add local
  user, delete user): dialog role (alert dialog for the two confirmations without a form), modal, named by the visible
  title; opening moves focus in, Tab and Shift+Tab stay inside, Escape cancels, closing returns focus to the opener, or
  to the page content when the opener is gone. One small shared hook; the mobile drawer reuses its Tab-wrap helper; the
  delete user dialog becomes its own component.
- **Section focus**: the inline confirmations (reset and delete model, delete benchmark task) move focus to their
  Cancel button and back; a confirmed deletion moves focus to the page content; the inline benchmark task form takes
  focus on open and returns it on close; the user row actions button is a named disclosure with Escape.
- **Icon-only buttons**: every icon-only button gets an accessible name and is at least 24 by 24 px (padding only);
  the small model-configuration switch gets an invisible 24 px tall hit area. A static scan in the Design OS test keeps
  both from regressing; the remaining small controls pass 2.5.8 by spacing and are listed in `product/shell/spec.md`.
- **Design OS**: `product/shell/spec.md`, the seven section specs, `product-overview.md`, `product-roadmap.md` and
  `design-system/contrast.md` describe the result; remaining gaps point to `ui-a11y-controls`. `openspec/project.md`
  backlog names `ui-a11y-controls` instead of `ui-a11y-sections`. `CHANGELOG.md` line.

## Capabilities

### New Capabilities

- `console-access`: what the console shows a signed-in user who may not use its admin APIs, how it handles a rejected
  admin API key, and that the signed-in identity does not depend on that key.

### Modified Capabilities

- `console-accessibility`: adds requirements for Users page error alerts, section dialogs, focus after inline section
  actions, names of icon-only buttons and the minimum target size.

## Impact

- Code (`web/console/src/`): `App.tsx`, `api/client.ts`, `api/auth.ts` (`fetchAuthMe`), new
  `components/shell/AdminRequired.tsx`, new `hooks/useDialog.ts`, `components/shell/AppShell.tsx` (shared Tab wrap),
  `pages/UsersPage.tsx`, the dialog files
  `provider-management/ConfirmDialog.tsx`, `ProviderModal.tsx`, `config-and-benchmarks/RunBenchmarksDialog.tsx`,
  `settings/ApiKeyVault.tsx`, `auth/UsersTab.tsx`; the focus and icon-button files `config-and-benchmarks/TaskForm.tsx`,
  `TaskCard.tsx`, `model-dashboard/ModelDetailPanel.tsx`, `BenchmarkLog.tsx`, `FloatingActionBar.tsx`,
  `analytics/RoutingDecisionsList.tsx`, `auth/AuthProviderTab.tsx`, `auth/GroupsTab.tsx`,
  `provider-management/ProviderDetail.tsx`, `ModelConfigTable.tsx`, `settings/SettingField.tsx`, `pages/SetupPage.tsx`.
  Tests: extended `App.test.tsx`, `api/client.test.ts`, `design-os.test.ts`; new `App.auth.test.tsx`,
  `hooks/useDialog.test.tsx`, `pages/UsersPage.test.tsx`, `provider-management/ConfirmDialog.test.tsx`,
  `ProviderModal.test.tsx`,
  `model-dashboard/ModelDetailPanel.test.tsx`, `model-dashboard/BenchmarkLog.test.tsx`,
  `config-and-benchmarks/BenchmarksTab.test.tsx`, `TaskCard.test.tsx`,
  `auth/UsersTab.test.tsx`. Docs: `product/` files above, `openspec/project.md` (backlog line), `CHANGELOG.md`.
- Database schema: none. HTTP API (Swagger in `docs/`): none; server authorization and status codes unchanged.
  Environment variable names: none. `providers.json` fields: none. Docker image: none (same Dockerfile; the embedded
  console bundle changes).
- Browser storage: the existing `pipimink-api-key` entry is now removed when the server rejects it and it was not
  replaced meanwhile. `/auth/me` is requested without the stored key.
- No new dependency. No guardrail path (`.pi/`, `AGENTS.md`, `.github/`, `openspec/config.yaml`, `docs/agents.md`,
  `.gitignore`).
- Look: the admin access state (built from the existing amber key prompt), a Users page error banner (copy of the
  existing banners), icon buttons up to 8 px larger, focus outlines where focus now lands, the session user's name in
  the user menu while a key is stored. Needs the owner's design
  waiver or Penpot frames first (design.md, "Design approval", decision Q2).
- Size: M to L (about 24 code files, most of them attribute and class edits). Depends on nothing open; shares
  `product/product-roadmap.md` with the open `penpot-import` change (different lines, rebase).

## Out of scope

- Any change to server authorization, to the status codes of the API or to who may read which data (for example
  user-scoped analytics for non-admins); a read-only view of a page for non-admins (decision Q3).
- `ui-a11y-controls` (follow-up, to be planned): associating the visible labels of about 54 form controls with their
  fields, labels for the search and key fields and the table checkboxes, tab roles with arrow keys (five tab bars),
  keyboard-operable sort headers with `aria-sort` and keyboard row expansion in the model table, pressed state of the
  filter and range toggles, keyboard behaviour of the custom selects, reflow at 320 px width and 200 % text, a name
  for the icon-only "Reasoning" column header.
- The `401` redirect for an anonymous visitor when OAuth is off (it ends at the `404` of `/auth/login`), the Analytics
  list title that ignores the role, the Groups "Sync Now" button without a handler, the visible setup admin key field:
  backlog, not accessibility gaps of this change.
- Native `<dialog>`, a focus-trap or dialog library, `eslint-plugin-jsx-a11y`, axe or screen-reader automation.
