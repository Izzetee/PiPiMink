# Spec: console-api-tokens

## Purpose

Defines the console page where a signed-in user manages personal API tokens.

## ADDED Requirements

### Requirement: Approved frames before the UI build

The page SHALL be built only after the owner has approved its frames in a Penpot design session and the approval is
merged into `main`; the build SHALL read the gate from `origin/main`, never from its working tree.

#### Scenario: Gate check

- **WHEN** the build starts
- **THEN** after `git fetch origin main`, `git show origin/main:openspec/changes/console-api-tokens/design.md | grep -c
  '^design: approved '` prints `1`, and `git log origin/main --format='%ae%n%B' -G'^design: approved ' --
  openspec/changes/console-api-tokens/design.md` lists at least one commit while `grep -c '@dark-factory\.localhost'` on
  that output prints `0` (author and `Co-authored-by` trailers carry no persona address); otherwise the build stops with
  `BLOCKED`

### Requirement: Token list

The console SHALL offer a section "API tokens" at `/console/tokens` through a navigation item for every signed-in user,
not behind the admin gate, listing the user's tokens with name, created, last used, expires and a status in words.

#### Scenario: Statuses in words

- **WHEN** the list holds a token with `revoked` true, one with `expiresAt` in the past and one with `expiresAt`
  `null` (`web/console/src/pages/TokensPage.test.tsx`)
- **THEN** the rows read "Revoked", "Expired" and "Active", the empty expiry reads "Never", and no status relies on
  colour alone

#### Scenario: Navigation for a user

- **WHEN** a signed-in non-admin user opens the console
- **THEN** the navigation has the item "API tokens" and the route renders the page

### Requirement: Create a token

The page SHALL open a dialog named "Create token" with a required name and a lifetime choice ("Server default", 30 days,
90 days, 1 year) and SHALL send `expires_in` `720h`, `2160h` or `8760h` for the three fixed choices and none for the
default. A `400` answer SHALL be shown at the field it names.

#### Scenario: Create with a lifetime

- **WHEN** the user enters the name "ci", chooses "90 days" and submits
- **THEN** `POST /auth/tokens` carries `{"name":"ci","expires_in":"2160h"}` and the list reloads

#### Scenario: Server default

- **WHEN** the user submits with "Server default"
- **THEN** the request body has no `expires_in`

#### Scenario: Server refuses the lifetime

- **WHEN** the server answers `400` with a message naming `expires_in`
- **THEN** the lifetime field is marked invalid and its description holds the message

### Requirement: The token value is shown once

The new token SHALL be shown once in a dialog with a copy button and an announced result, SHALL be cleared from memory
when that dialog closes and SHALL never be written to local or session storage, the URL or a log line.

#### Scenario: Cleared on close

- **WHEN** a token is created, shown, copied and the dialog is closed
- **THEN** a status message announced "Copied", and afterwards the value is in neither the document, `localStorage`
  nor `sessionStorage`

### Requirement: Revoke a token

Revoking SHALL need a confirmation that names the token, and its result SHALL be announced.

#### Scenario: Confirm and cancel

- **WHEN** the user activates "Revoke ci", once confirming and once pressing Escape
- **THEN** an alert dialog named "Revoke token" names "ci"; only the confirmed run sends `DELETE /auth/tokens/<id>`, a
  status element announces the result, and after Escape focus is back on "Revoke ci"

### Requirement: Session identity only

Token requests SHALL carry the session cookie and SHALL NOT carry the stored admin key. The page SHALL treat a user as
signed in only when `GET /auth/me`, called without `X-API-Key`, answers `authenticated` true with a real user id.
Without a signed-in user the page SHALL explain that tokens need a signed-in user account and SHALL show no table or
button.

#### Scenario: No admin key sent

- **WHEN** an admin key is stored in the console and the page checks the session and loads the list
- **THEN** neither the `GET /auth/me` request nor the list request carries an `X-API-Key` header

#### Scenario: No session

- **WHEN** `GET /auth/me` (without `X-API-Key`) answers `200` with `authenticated` false, as with an admin key only or
  without OAuth configured
- **THEN** the page shows the notice and renders no table and no "Create token" button

### Requirement: Accessible page

Both dialogs SHALL have the dialog role, be modal, be named by their visible title and return focus to their trigger
when closed; results SHALL be announced by elements with the status role (errors with the alert role); every field SHALL
be labelled; the whole flow SHALL work with the keyboard alone.

#### Scenario: Keyboard flow

- **WHEN** the user creates and revokes a token with the keyboard only
- **THEN** every step is reachable, focus is never lost, and the rule check of the console tests (`axe-core`) reports no
  violation for the page in any state (`web/console/src/pages/TokensPage.test.tsx`, `web/console/src/a11y.test.tsx`)
