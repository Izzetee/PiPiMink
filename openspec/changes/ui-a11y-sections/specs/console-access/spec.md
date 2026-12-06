# Spec Delta: console-access

## Purpose

Defines what the console shows a signed-in user who may not use its admin APIs, and how it treats an admin API key the
server rejects, without changing who the server lets read or change what.

## ADDED Requirements

### Requirement: Admin access state replaces the console pages

When OAuth sign-in is enabled and a signed-in user without the admin role has no admin API key in the browser, each
console page under the shell SHALL be replaced by an admin access state; the page SHALL not render and send no admin
API request. The navigation and the user menu SHALL stay. Admins, browsers with an admin API key and instances without
OAuth SHALL see the pages as before.

#### Scenario: Every page

- **WHEN** OAuth is enabled, a user with role `user` is signed in, no admin API key is stored and the paths
  `/console/models`, `/console/providers`, `/console/config`, `/console/settings`, `/console/analytics` and
  `/console/users` are opened in turn (`web/console/src/App.test.tsx`)
- **THEN** each shows the heading "Admin access required" and none of the six page components is rendered, while the
  navigation named "Main" still lists six items

#### Scenario: Admin role, stored key or no OAuth

- **WHEN** the signed-in user has role `admin`, or the browser holds an admin API key, or OAuth is disabled
- **THEN** the page of the path is rendered and the heading "Admin access required" is absent

### Requirement: Admin access state content

The admin access state SHALL have a level-one heading "Admin access required", name the signed-in user and say that the
page needs an administrator. Only when the instance reports a configured admin API key SHALL it offer a password field
with the visible label "Admin API key" and a "Use key" button that stores the key and shows the page.

#### Scenario: Signed-in user without admin role

- **WHEN** OAuth is enabled, the user "Ada" with role `user` is signed in, the browser holds no admin API key, the
  instance reports an admin API key and the path is `/console/providers` (`web/console/src/App.test.tsx`)
- **THEN** a level-one heading "Admin access required" and the text "Ada" are shown, a password field named "Admin API
  key" and a button "Use key" are present, and the Providers page is not rendered

#### Scenario: Instance without admin API key

- **WHEN** the signed-in user has role `user` and the instance reports no admin API key
- **THEN** the admin access state is shown without a field named "Admin API key"

#### Scenario: Entering the key

- **WHEN** the user types `your-api-key` into the field named "Admin API key" and activates "Use key"
- **THEN** `localStorage.getItem('pipimink-api-key')` returns `your-api-key` and the page of the path is rendered
  without a reload

### Requirement: A rejected admin API key does not leave the console

When a console API request that carried the stored admin API key is answered with `401`, the console SHALL remove the
stored key only if it still equals the sent key, SHALL NOT navigate to the sign-in page and SHALL fail the request with
an error naming the status. A signed-in user without the admin role SHALL then see the admin access state without a
reload. A `401` to a request without a key SHALL still navigate to `/auth/login`.

#### Scenario: Rejected key

- **WHEN** the stored admin API key is `test-key` and a GET request is answered with `401`
  (`web/console/src/api/client.test.ts`)
- **THEN** the request rejects with an error containing `401`, `window.location.href` is unchanged and the stored key
  is empty

#### Scenario: Key replaced meanwhile

- **WHEN** a GET request is sent with the stored key `old-key`, the key `new-key` is stored before its answer arrives
  and the answer is `401` (`web/console/src/api/client.test.ts`, deferred `fetch`)
- **THEN** the request rejects with an error containing `401`, `window.location.href` is unchanged and
  `localStorage.getItem('pipimink-api-key')` returns `new-key`

#### Scenario: No stored key

- **WHEN** no admin API key is stored and a GET request is answered with `401`
- **THEN** the request rejects with an error containing `401` and `window.location.href` is `/auth/login`

### Requirement: The signed-in identity does not depend on the admin API key

The console SHALL ask the server for the signed-in user without sending the stored admin API key, so a stored key,
accepted or rejected, SHALL neither hide nor replace the identity of the OAuth session. When the stored key is removed,
the console SHALL decide between the page and the admin access state from that session identity without a reload.

#### Scenario: Start with a rejected key

- **WHEN** OAuth is enabled, the session user "Ada" has role `user`, the stored admin API key `stale-key` is rejected by
  the server (`/auth/me` answers `200` with `authenticated:false` to a request carrying it, `/providers` answers `401`)
  and the console opens `/console/providers` (`web/console/src/App.auth.test.tsx`, real `useAuth`, stubbed `fetch`)
- **THEN** the sign-in page is not shown, the heading "Admin access required" appears, the stored key is empty,
  `window.location.href` is unchanged and the `/auth/me` request carried no `X-API-Key` header

#### Scenario: Key rejected after start

- **WHEN** OAuth is enabled, the session user "Ada" has role `user`, the stored key `good-key` is accepted at start and
  the Providers page is shown, then the server rejects `good-key` and the page's next request is answered with `401`
  (`web/console/src/App.auth.test.tsx`, real `useAuth`)
- **THEN** the heading "Admin access required" replaces the Providers page without a reload, the sign-in page is not
  shown and the state names "Ada"; an alert "Key rejected (401)" is announced and the key field is described by it, and
  focus moves to the page content

#### Scenario: Key rejected with OAuth off

- **WHEN** OAuth is off, a stale admin key is stored and the Providers page's request is answered with `401`
  (`web/console/src/pages/ProvidersPage.test.tsx`)
- **THEN** the key is removed, the page shows its "Admin API key required" prompt without a reload, and Save stores a
  replacement key; the same holds for the Models, Config and Settings pages
