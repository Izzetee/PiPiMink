# Design: ui-a11y-sections

## Context

See proposal.md (Why). Facts from the code at planning time (after `ui-a11y-shell`, commit `96f4461`):

- **Auth**: `cmd/server/auth_middleware.go` grants `AuthAdmin` to a valid `X-API-Key` or to an OAuth session or Bearer
  token whose user has role `admin`; other signed-in users get `AuthUser`. `/admin/*`, `/providers*` and every non-GET
  `/models*` need `AuthAdmin` and answer `401` otherwise; `GET /models` and `/benchmarks/*` follow
  `REQUIRE_AUTH_FOR_CHAT`. An invalid `X-API-Key` is checked first and makes the request anonymous (`401`) even with an
  admin session. `/auth/me` returns the user with its role; `/admin/status` (public) reports `adminKeyConfigured`.
- **Identity** (`hooks/useAuth.ts`, `api/auth.ts`, `cmd/server/oauth_handlers.go` `handleAuthMe`): `useAuth` asks
  `/auth/me` once at start through `apiGet`, which sends the stored key. `/auth/me` is public and answers `200`: with a
  valid key a synthetic user "Admin" with role `admin` (whatever the session), with an invalid key
  `authenticated:false` even when a session exists. With OAuth on, `App` then shows `LoginPage` before any page request
  can return `401`, and signing in lands on the same state. With OAuth on, `/console/*` itself needs a session (a page
  navigation sends no `X-API-Key`), so the key never replaces a session in the console.
- **Console client** (`web/console/src/api/client.ts`): every helper sends the stored key (`localStorage`
  `pipimink-api-key`) as `X-API-Key` and on any `401` sets `window.location.href = '/auth/login'`. With OAuth on, the
  identity provider signs a signed-in user straight back in and the callback lands on `/console/`, so a non-admin is
  bounced to Models from every admin page; with OAuth off `/auth/login` answers `404`.
- **App** (`App.tsx`): maps `user.role === 'admin'` to the shell role admin, everything else to viewer, and renders the
  six routes for everyone. Models, Providers, Config and Settings show an "Admin API key required" prompt (amber panel,
  password field with a placeholder only, Save, Skip) when no key is stored, whatever the role.
- **Users page** (`pages/UsersPage.tsx`): eight `console.error` calls, no error state.
- **Dialogs**: eight overlays with `fixed inset-0` and a backdrop `div` with `onClick`: `ProviderModal`,
  `ConfirmDialog` (provider delete), `RunBenchmarksDialog`, `AddKeyModal`, `EditKeyModal`, `DeleteKeyDialog`
  (`ApiKeyVault.tsx`), `AddLocalUserDialog` and the inline delete user dialog (`UsersTab.tsx`). None has a role, a name,
  focus handling or Escape; only `ProviderModal` focuses its first field (`autoFocus`). They render inside `main`. Seven
  are components mounted only while open; the delete user dialog is markup inside the always mounted `UsersTab`. The
  mobile drawer of `AppShell` already has a Tab wrap, Escape with `defaultPrevented` and focus return (`ui-a11y-shell`
  S2); `main` has `tabIndex={-1}` and draws the focus outline.
- **Inline actions**: `ModelDetailPanel` (Reset Model, Delete Model) and `TaskCard` (delete) replace the trigger with
  Confirm and Cancel buttons, so focus falls to the body; `TaskForm` renders inline (above the list for a new task,
  inside the card for an edit), not as an overlay as `product/sections/config-and-benchmarks/spec.md` says. The user row
  actions button of `UsersTab` (`MoreVertical`) opens a one-item menu without state or Escape.
- **Icon-only buttons**: about 25 have no name or a `title` only. Measured from their classes, below 24 px: the
  benchmark log's minimise button (16), the three show-secret buttons (16), the task details chevron (16), the task
  response chevron (12), the add-user close button (16), the decision detail close, remove rule and API key update and
  delete buttons (22 each). The model configuration switch is 24 by 14 px and sits next to the config row button.
- **Tests**: `design-os.test.ts` already parses every `.tsx` file with the TypeScript compiler API (`allOpeningElements`,
  `attrText`) and runs fixtures; Vitest, Testing Library and `user-event` are dev dependencies. jsdom has no layout.

## Design approval

This change alters the look of `web/console` (a new admin access state; icon buttons up to 8 px larger). There is no
`design: approved` line for it yet, so it needs one of the following before implementation (decision Q2, decided below):

- **Waiver** (decided 2026-12-06 (owner), Q2 a), as for `ui-a11y`: the owner waived the `design-iteration`. It covers
  exactly the visible changes below.

  `design: approved waiver 2026-12-06T15:26Z (owner, decision Q2 a of ui-a11y-sections; no Penpot frames)`
- **Penpot frame for the admin access state** (not chosen; light and dark, page `wip/ui-a11y-sections`), after the `penpot-import`
  library exists; the padding changes stay waived.

Visible changes, nothing else (no layout, spacing scale, typography, token or new component style):

- the admin access state: the existing amber key prompt panel (same classes as on the Providers page) with a level-one
  heading "Admin access required", one sentence, a visible "Admin API key" label above the existing password field and
  a "Use key" button in the existing amber button style; the field and the button only when the instance has a key;
- a Users page error banner, a copy of the existing red banners with "Dismiss";
- icon-only buttons below 24 px get padding up to 24 by 24 px (table in D9); the show-secret buttons keep their icon
  position inside the field;
- an invisible hit area on the model configuration switch;
- with OAuth on and an admin API key stored, the user menu names the signed-in user and its role instead of "Admin"
  (D4);
- the focus outline of `ui-a11y-tokens` where focus now lands (dialog controls, Cancel of an inline confirmation,
  `main`).

## Goals / Non-Goals

**Goals:** the requirements of `specs/console-access/spec.md` and `specs/console-accessibility/spec.md`, the Design OS
files describing the result, and tests that keep them from regressing.

**Non-Goals:** the control-level gaps of `ui-a11y-controls` (proposal, Out of scope), any server change, a WCAG 2.2 AA
conformance claim, screen-reader automation.

## Decisions

- **D1 Split** (decided 2026-12-06 (owner), Q1 a). The `ui-a11y-sections` backlog item names nine gap groups. This change takes the ones the
  owner asked for (permission state, dialogs and section focus, target size, the section known gaps) plus the names of
  the icon-only buttons, which the target-size scan inspects anyway. Associating about 54 form labels, tab roles, sort
  headers and keyboard row expansion, pressed states, custom selects and reflow form `ui-a11y-controls`: control-level
  patterns with their own behaviour tests, too much for one review round together with this change.
- **D2 Admin access gate in `App.tsx`** (decided). `needsAdmin = oauthEnabled && isAuthenticated && user?.role !==
  'admin' && !storedKey`. While true, each of the six route elements is replaced by `<AdminRequired>` (new,
  `components/shell/AdminRequired.tsx`), so no page mounts and no admin request is sent; the unknown-path redirect and
  the shell stay. `AdminRequired` gets the user's name (email if the name is empty), `canUseKey =
  status?.adminKeyConfigured === true` from `useSetupStatus`, and stores a submitted, trimmed, non-empty key with
  `setApiKey`. Its form is a `form` with `onSubmit`, a `label` bound to the password field with `useId` and a submit
  button "Use key". All six pages, Models included (decision Q3): every Models action is admin-only, and a read-only
  view is a feature with its own design. Alternatives: a `403` from the server for identified non-admins (changes the
  API for scripts and still gives no state); a 401 handler in each page (six places, and the first call redirects
  before a page can react).
- **D3 Stored key as an external store** (decided). `client.ts` gets `clearApiKey()` and `subscribeApiKey(cb)`;
  `setApiKey` and `clearApiKey` dispatch a `pipimink-api-key` event on `window`, `subscribeApiKey` listens to it and to
  `storage` (other tabs). `App` reads the key with `useSyncExternalStore(subscribeApiKey, getApiKey)`, so saving or
  removing a key re-renders the gate without a reload. The four page prompts keep calling `setApiKey`.
- **D4 Rejected key** (decided).
  - Identity without the key: `fetchAuthMe` (`api/auth.ts`) asks `/auth/me` with a plain `fetch` without `X-API-Key`
    (`res.ok` check, the error text of `apiGet`, no `401` handling: the route is public). The identity is then always
    the session's, so a rejected stored key no longer hides the session at start: the console starts, the page or the
    gate mounts, and the first admin request with the key removes it (next bullet). No identity refresh is needed after
    the key is removed: `useAuth` never holds the synthetic key identity, and the gate re-reads the key from the store
    (D3). OAuth off: `/auth/me` without a key answers `authenticated:false`, and `App` keeps its fallback user "Admin"
    with role admin, as shown today. Alternatives: refetch `/auth/me` on each key change (until the answer arrives the
    old admin identity keeps the pages mounted, and a keyless `401` in that window navigates to `/auth/login`); drop
    the key when `/auth/me` says `authenticated:false` (a second request would be needed to tell a wrong key from an
    expired session).
  - Sent-key rule: each helper reads the key once per request into `sentKey` and builds the header from it. On `401`:
    with a key sent, call `clearApiKey()` only if `getApiKey() === sentKey` (a key saved meanwhile, in this or another
    tab, was never rejected), and throw the usual error (no navigation; signing in again cannot fix a wrong key, and
    with OAuth it loops); without a key, navigate to `/auth/login` as today unless already under `/auth/`. An admin
    whose session is admin but whose stored key is stale gets one error, then works through the session.
- **D5 Users page errors** (decided). `error` state and the dismissible `role="alert"` banner of `ProvidersPage`
  (same classes), above the tabs; each handler sets `err instanceof Error ? err.message : '<fallback>'` instead of
  `console.error`. The load error leaves the tabs with empty data, as other pages do.
- **D6 Dialog hook** (decided). New `hooks/useDialog.ts`:
  - `wrapTab(container, event)`: the focusable query and wrap of `AppShell` (S2 of `ui-a11y-shell`), moved here;
    `AppShell` calls it, its tests guard the move.
  - `useReturnFocus()`: captures `document.activeElement` in a `useState` initializer (render phase, before React's
    `autoFocus`) and, on unmount, focuses it if it is still connected, else `document.querySelector('main')`.
  - `useDialog(ref, onClose)`: `useReturnFocus()`; on mount, if focus is not inside `ref`, focus the element with
    `data-autofocus`, else the first focusable; one document `keydown` listener: Escape without `defaultPrevented`
    calls `preventDefault()` and the latest `onClose` (kept in a ref updated in an effect), Tab calls `wrapTab`.
  - No native `<dialog>` (jsdom lacks `showModal`, and it would change stacking and markup), no focus-trap library. The
    background is not made inert: the dialogs render inside `main`, so `inert` on their siblings would need a portal;
    `aria-modal` and the Tab wrap keep keyboard users inside.
  - Lifecycle: the hook's mount is the dialog's opening and its unmount the closing, so every dialog using it is a
    component mounted only while open. The delete user markup of `UsersTab` moves into `DeleteUserDialog({ user,
    onConfirm, onClose })` in the same file, next to `AddLocalUserDialog`, rendered only while `deleteUser` is set; it
    owns the reason state, so closing drops the reason and reopening starts empty.
- **D7 Dialog wiring** (decided). The panel element (not the backdrop) gets the ref, the role, `aria-modal="true"`,
  `aria-labelledby` (title `id` from `useId`) and, for alert dialogs, `aria-describedby`. The backdrop click stays.

  | Dialog | Role | Name | Initial focus (`data-autofocus`) | Escape |
  | --- | --- | --- | --- | --- |
  | `ProviderModal` | dialog | "Add Provider" / "Edit Provider" | Name field (existing `autoFocus`) | `onClose` |
  | `ConfirmDialog` | alertdialog, described by the message | its `title` | Cancel | `onCancel` |
  | `RunBenchmarksDialog` | dialog, described by the subtitle | "Run Benchmarks" | Select All toggle | `onClose` |
  | `AddKeyModal` | dialog | "Add API Key" | Environment Variable button | `onClose` |
  | `EditKeyModal` | dialog | "Update API Key" | new value field | `onClose` |
  | `DeleteKeyDialog` | alertdialog, described by "This cannot be undone" | "Delete API Key" | Cancel | `onCancel` |
  | `AddLocalUserDialog` | dialog | "Add Local User" | Name field | `onClose` |
  | `DeleteUserDialog` (`UsersTab`, D6) | dialog (it has a reason field) | "Delete User — GDPR Data Purge" | reason field | `onClose` |

  Every dialog close button (`X`) gets `aria-label="Close"`.
- **D8 Section focus** (decided).
  - Inline confirmations (`ModelDetailPanel` reset and delete, `TaskCard` delete): the Confirm and Cancel pair gets
    `role="group"`, named by its visible question (`aria-labelledby`, "Reset all data?", "Delete permanently?") or, in
    `TaskCard` which shows none, `aria-label="Delete {task name}?"`; Cancel has `autoFocus`; Cancel and a confirmed reset
    set a return flag, and an effect focuses the trigger (ref) once it is mounted again; a confirmed deletion focuses
    `main` before calling the delete callback.
  - `TaskForm`: `useReturnFocus()` and `autoFocus` on its first field; opened from "New Task" or a card's edit button,
    it returns focus there; after a save of a new task "New Task" is still mounted.
  - `UsersTab` row actions: `aria-label="Actions for {name}"`, `aria-expanded`, `aria-controls`; Escape on the open menu
    (`onKeyDown` on its wrapper, `preventDefault`) closes it and focuses the button; "Delete User" focuses the actions
    button before it opens the dialog, so the dialog returns focus there. The menu stays a disclosure (no `role="menu"`,
    as the shell's user menu).
- **D9 Icon-only names and target size** (decided).
  - Scan in `design-os.test.ts`, next to the switch scan: a `button` is icon-only when, ignoring whitespace and
    comments, its children are only capitalised self-closing JSX elements (icons) or `{cond ? A : B}` / `{cond && A}`
    expressions whose branches are such icons or `null`; any other expression or text counts as content. Name rule:
    `aria-label` or `aria-labelledby` present (a `title` alone fails). Size rule (switches excepted): width = the
    button's `w-`/`size-` class when present (border-box: its padding is inside), else the icon's `w-`/`size-` plus
    twice the `p-`/`px-` padding; then raised to its `min-w-` class; height likewise with `h-`, `py-` and `min-h-`;
    spacing units are 4 px, `[Npx]` values are read as given; variant classes (`sm:`, `hover:`) are ignored. Both must
    be at least 24. Fixtures per the spec scenarios, including an explicit `w-4 h-4 p-1` button (16, fails).
  - Names: dialog `X` "Close"; `ProviderDetail` "Edit provider", "Duplicate provider", "Delete provider" (their titles
    stay); `FloatingActionBar` "Deselect all"; `BenchmarkLog` "Minimize benchmark log"; `ModelDetailPanel` collapse
    "Close details"; `RoutingDecisionsList` "Previous page", "Next page", "Close detail"; `TaskCard` "Details of {task}"
    and "Response of {model}" with `aria-expanded`, "Edit {task}", "Delete {task}"; `TaskForm` close "Close form",
    criterion remove "Remove criterion {n}"; `GroupsTab` "Remove rule"; `ApiKeyVault` "Update {variable}", "Delete
    {variable}"; show-secret buttons "Show client secret" (`AuthProviderTab`), "Show {setting label}" (`SettingField`),
    "Show value" (`ApiKeyVault`), each with `aria-pressed`; `SetupPage` "Generate random key"; `UsersTab` per D8.
  - Size fixes (padding only): `BenchmarkLog` minimise `p-0.5` to `p-1.5`; show-secret buttons `p-1` with their
    `right-*` offset reduced by 4 px; `TaskCard` details chevron `p-1`, response chevron `p-1.5`; add-user close `p-1`;
    decision detail close, remove rule, API key update and delete `p-1` to `p-[5px]`. The model configuration switch
    gets `before:absolute before:inset-x-0 before:-inset-y-[5px]` (24 by 24 px hit area, no visible change).
  - Pass without change, by size or by the 2.5.8 spacing exception (estimated from classes; the owner's manual pass
    confirms): the standard 36 by 20 px switches (2 px of the 24 px circle beyond the track, no target in that band),
    the 14 px checkboxes of the model table (cell padding keeps 16 px to the next target, rows are taller than 24 px),
    the inline Confirm and Cancel buttons (about 23 px tall, 6 px apart), the category filter checkboxes inside their
    labels, all text buttons of at least `py-1` with `text-xs`. This list goes into `product/shell/spec.md`.
- **D10 Tests** (decided). Behaviour with Testing Library and `user-event`: `App.test.tsx` (mocked `useAuth` and
  `useSetupStatus`, `MemoryRouter`-free: set `window.history` to the path before `render`); new `App.auth.test.tsx`
  with the real `useAuth`, `useSetupStatus` and `api/client`, a stubbed `fetch` that answers like the server (`/auth/me`
  `200` with `authenticated:false` when it carries a rejected key, else the session user; admin routes `401` for a
  rejected key) and a stub Providers page that requests `/providers` on mount and on a "Reload" button;
  `api/client.test.ts` (a deferred `fetch` for the replaced key), `hooks/useDialog.test.tsx` (a small test component),
  `ConfirmDialog.test.tsx`, `ProviderModal.test.tsx`, `pages/UsersPage.test.tsx` (mocked `@/api/auth`),
  `ModelDetailPanel.test.tsx`, `TaskCard.test.tsx`, `BenchmarksTab.test.tsx`, `UsersTab.test.tsx` (open, close, reopen),
  `BenchmarkLog.test.tsx`; static rules in `design-os.test.ts`. No new dependency, no axe.
- **D11 Design OS in the same change** (project rule). `product/shell/spec.md`: a state "Admin access required", the
  Accessibility list (dialogs, target size and the spacing list of D9), gaps pointing to `ui-a11y-controls`. The section
  specs: "Signed-in non-admin" states describe the admin access state; Accessibility lines for dialogs, inline
  confirmations, icon-button names and sizes; `auth` Error state shows the alert; `config-and-benchmarks` corrects the
  task form to inline. `product-overview.md` "User" line; `product-roadmap.md` and `design-system/contrast.md` "Known
  gaps" name `ui-a11y-controls`; `openspec/project.md` backlog likewise.

## Owner decisions (plan gate)

- **Q1 Split** (decided 2026-12-06 (owner): a): (a) this change as planned, the control-level gaps go to `ui-a11y-controls`; (b) one
  change with every gap of the backlog item (L to XL, likely more than one review round); (c) as (a), but the model
  table's sort headers and keyboard row expansion (keyboard blockers, WCAG 2.1.1) move into this change.
- **Q2 Design gate** (decided 2026-12-06 (owner): a): (a) waiver as for `ui-a11y`, no Penpot frames, limited to the visible changes listed under
  "Design approval"; (b) one Penpot frame for the admin access state after `penpot-import`, the rest
  waived; (c) a full `design-iteration` for every visible change.
- **Q3 Models page for non-admins** (decided 2026-12-06 (owner): a): (a) the admin access state on all six pages, Models included; (b) a
  read-only model list for non-admins with the actions hidden (larger, needs a design).

## Risks / Trade-offs

- [The background of a section dialog is not inert] → `aria-modal`, the Tab wrap and the backdrop keep keyboard and
  pointer users in; a screen reader's virtual cursor may still reach the page in older readers. A portal with `inert`
  is follow-up work if the manual pass finds it.
- [Escape in the API key environment dropdown closes the whole dialog] → accepted; the custom select gets its own
  keyboard handling in `ui-a11y-controls` and will then prevent the default.
- [Removing a rejected key surprises an admin whose key changed on the server] → the page shows the `401` error and
  the key prompt (or the admin access state) asks for the new key; the old one was useless.
- [The user menu of an OAuth instance names the session user instead of "Admin" while a key is stored] → it names who
  is signed in; the key still authorizes the admin requests (D4).
- [Static size scan misses runtime sizes] → it reads classes only; the spacing list and the owner's manual pass cover
  the rest.
- [A non-admin who could read the model list before no longer sees it in the console] → decision Q3; the list stays
  available through `GET /v1/models` and `GET /models`.
- [`product/product-roadmap.md` is edited by `penpot-import` too] → different lines; the later branch rebases.
- [`penpot-import` frames drawn before this merge show the old 16 to 22 px buttons] → padding-only drift; the admin
  access state is outside its frame list (states excluded).

## Migration Plan

Console only; nothing to configure, no data change. After the upgrade a stored admin key that the server rejects is
removed from the browser on the first rejected request, and the console identifies the user by the session alone.
Rollback: revert the PR.

## PR text

Title: `fix(console): admin access state, section dialogs, focus and target size`

Body:

```markdown
## Description

OpenSpec change `ui-a11y-sections`: the section-level accessibility gaps of the console after `ui-a11y-tokens` and
`ui-a11y-shell`.

- Admin access state: a signed-in OAuth user without the admin role and without an admin API key sees "Admin access
  required" instead of each console page (with an admin key field when the instance has one) and is no longer bounced
  to the sign-in page. Server authorization is unchanged.
- A rejected admin API key is removed from the browser (unless a new key replaced it meanwhile) and no longer sends
  the console to `/auth/login`; the console asks for the signed-in user without the key, so a rejected key no longer
  hides the session at start.
- The Users page shows its errors as alerts instead of logging them.
- The eight section dialogs are named modal dialogs: focus moves in, Tab stays inside, Escape cancels, focus returns
  to the opener (or the page content when the opener is gone).
- Inline confirmations, the inline benchmark task form and the user row actions keep keyboard focus in place.
- Every icon-only button has a name and is at least 24 by 24 px (WCAG 2.2 2.5.8); a static scan in the Design OS test
  keeps it so.

Remaining control-level gaps (form labels, tabs, sort headers, custom selects, reflow) are listed in the Design OS files
for `ui-a11y-controls`.

## Type of Change

- [x] Bug fix

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none (the embedded console bundle changes)

## How Was This Tested?

cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test (App, App auth, client, useDialog,
ConfirmDialog, ProviderModal, UsersPage, ModelDetailPanel, TaskCard, BenchmarksTab, UsersTab and BenchmarkLog tests,
Design OS scans for icon-button names and target size) && npm run build; go build ./...
```
