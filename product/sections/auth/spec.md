# Section: auth

Route `/console/users` (the page is titled "Users"). Code: `web/console/src/pages/UsersPage.tsx`,
`web/console/src/components/auth/`. The sign-in screen itself belongs to section `setup`.

## Purpose

Configure how people sign in, manage the people and groups that may use the instance and keep a record of who changed
what.

## User flows

Tabs: "Auth Provider", "Users", "Groups" (only while an OAuth or LDAP provider is connected) and "Audit Log".

1. **Auth provider**: a card per provider type with its status (Connected, Disconnected, Not Configured) and the fields
   Issuer URL, Client ID, Client Secret (hidden, with a show button), Scopes, Redirect URI and Auto-Provision Users;
   edit, save and test the connection. LDAP is shown as "Coming Soon".
2. **Users**: search by name or email, filter by role and source (OAuth, LDAP, Local). "Add User" creates a local user
   (name, email, role). Change a role with the role select. "Delete User" requires a written reason, lists the data
   that will be removed and confirms with "Delete & Purge Data".
3. **Groups**: groups synced from the provider (the "Sync Now" button has no handler and does nothing today), each with a role (Admin, User) and "Routing Rules" with
   "Add Rule": Allow All, Allow Providers, Deny Providers, Allow Models, Deny Models, each with a description.
4. **Audit log**: entries for provider configured or verified, user created or deleted, role changed, group role
   changed, routing updated; filter by action; deletions show their reason.

## UI elements

Tab bar with icons; provider cards; user table (user, role, source, groups, last login, requests, tokens); group
cards with rule lists; audit timeline; add-user and delete-user modals.

## States

- **Loading**: centred indigo spinner.
- **Empty**: the users table and the audit log show an empty message where they have one; the Groups tab renders its
  header and no cards when the list is empty (no empty message), and is absent without a connected provider.
- **Error**: a failed load or change is shown in a dismissible red banner with the alert role above the tabs (the copy
  of the Providers page banner, "Dismiss"); the load error leaves the tabs with empty data. The page reloads its data
  only after a successful change.
- **Not configured**: provider card with "Not configured".
- **Signed-in non-admin** (OAuth session, role `user`, no admin API key): the navigation still lists this page, but the page itself is replaced by the admin access state of the shell ("Admin access required", see `shell/spec.md` States); it makes no admin request. The state offers the admin key field when the instance reports an admin key. A stored key that the server rejects is removed and the state appears without a reload.

## API

Console types: `web/console/src/types/auth.ts`. Client: `web/console/src/api/auth.ts`.

- `GET /admin/auth/providers`, `PUT /admin/auth/providers/{id}`.
- `GET/POST /admin/auth/users`, `PUT /admin/auth/users/{id}/role`, `DELETE /admin/auth/users/{id}`.
- `GET /admin/auth/groups`, `PUT /admin/auth/groups/{id}/role`, `POST /admin/auth/groups/{id}/rules`,
  `DELETE /admin/auth/groups/{id}/rules/{ruleId}`.
- `GET /admin/auth/audit-log`.
- `GET /auth/me`, `POST /auth/logout` (session, used by the shell).

## Accessibility

The tabs are a tab list named "Auth & Users sections" (`role="tablist"`, `aria-selected`, only the selected tab in the
Tab order, ArrowLeft and ArrowRight wrapping, Home and End, a `tabpanel` named by its tab); when "Groups" disappears
while selected, "Auth Provider" becomes selected. The auto-provision toggle is a named switch (`role="switch"`,
`aria-checked`, named by its field label). Visible field labels are tied to their fields (the OAuth and LDAP edit
fields, the add local user dialog's Name, Email and Role). Fields without a visible label are named: "Search users",
"Filter by role", "Filter by source", "Role of {name}" in the user table, "Role of {group}", "Rule type", "Rule values"
and "Rule description" in the groups tab, and "Filter by action" in the audit log. The LDAP "Coming Soon" card is drawn
at full opacity; the amber badge and the disabled fields show its state. "Add User" is named at every width (its text is
hidden below 640 px). The user table's sortable headers hold buttons; the sorted header carries `aria-sort` and the sort
icons are hidden from assistive technology. The user table scrolls sideways inside its own container and is replaced by
cards below 640 px. Text, field borders and switch tracks use the roles checked in `design-system/contrast.md`. Dialogs:
the add local user and delete user ("Delete User — GDPR Data Purge", focus on the reason field) modals carry
`role="dialog"` (`alertdialog` for a confirmation without fields, described by its message) with `aria-modal="true"`,
named by their visible title; opening moves focus to the first control (`data-autofocus`), Tab and Shift+Tab wrap
inside, Escape cancels as the cancel button does, and closing returns focus to the opener, or to `main` when the opener
is gone (`hooks/useDialog.ts`); their close buttons are named "Close". The row actions button is named "Actions for
{name}" and carries `aria-expanded` and `aria-controls`; its one-item menu is a disclosure that closes with Escape
(focus back on the button), and "Delete User" focuses the button first so the dialog returns focus there. Destructive
actions use a dedicated modal with a required reason. Role and status are shown by a word as well as by colour. The
Users page loading spinner is a status message with text. Errors are shown in an alert banner and announced. Current
facts, not a promise.
