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
- **Error**: a failed change is logged to the browser console only; the page shows no message and reloads its data only
  after a successful change.
- **Not configured**: provider card with "Not configured".
- **Signed-in non-admin** (OAuth session, no admin API key): the `Users` item is still in the navigation. The page loads admin-only data (`/admin/auth/*`), so its first call is answered with 401 and the console leaves for `/auth/login`; there is no permission state and no admin key prompt on this page. Known gap: design a permission state, and show errors on the page instead of the browser console.

## API

Console types: `web/console/src/types/auth.ts`. Client: `web/console/src/api/auth.ts`.

- `GET /admin/auth/providers`, `PUT /admin/auth/providers/{id}`.
- `GET/POST /admin/auth/users`, `PUT /admin/auth/users/{id}/role`, `DELETE /admin/auth/users/{id}`.
- `GET /admin/auth/groups`, `PUT /admin/auth/groups/{id}/role`, `POST /admin/auth/groups/{id}/rules`,
  `DELETE /admin/auth/groups/{id}/rules/{ruleId}`.
- `GET /admin/auth/audit-log`.
- `GET /auth/me`, `POST /auth/logout` (session, used by the shell).

## Accessibility

Tabs are plain buttons without tab roles. The auto-provision toggle is a named switch (`role="switch"`,
`aria-checked`, named by its field label). Text, field borders and switch tracks use the roles checked in `design-system/contrast.md`. Destructive actions use a dedicated modal with a required reason. Role and
status are shown by a word as well as by colour. Table headers are `th` cells; the search fields have placeholders but
no visible labels. The Users page loading spinner is a status message with text. Errors that are only logged to the console are not announced. Current facts, not a promise.
