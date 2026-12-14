# Design: console-api-tokens

## Context

`GET /auth/tokens` returns `[{id, userId, name, createdAt, lastUsedAt, expiresAt, revoked}]`; `POST /auth/tokens` takes
`{name, expires_in}` and, after `user-token-expiry`, answers `{id, token, name, expiresAt}` once; `DELETE
/auth/tokens/{id}` revokes. The console has no page for them. The console client sends the stored admin key as a
header when one is set, and the server answers the admin identity with `400` on these endpoints. The look of the console
is redone by `console-2`; this page follows its shell and navigation.

## Goals / Non-Goals

**Goals:** a signed-in user manages personal tokens without the API; the token value is shown once and kept nowhere;
every state is announced and keyboard-operable.

**Non-Goals:** admin management of other users' tokens, scopes, rotation, new endpoints.

## Decisions

- **D1 Route and navigation** (decided). `/console/tokens`, navigation item "API tokens" for every signed-in user, not
  behind the admin gate. The route key is `tokens`, the Design OS section `api-tokens`.
- **D2 List** (decided). Columns: name, created, last used ("Never" when `lastUsedAt` is `null`), expires ("Never" when
  `expiresAt` is `null`) and status in words: Revoked when `revoked`, else Expired when `expiresAt` is in the past, else
  Active. Status never relies on colour. An empty list says that no tokens exist and offers "Create token".
- **D3 Create** (decided). A dialog with the name field (required, labelled, the server's `400` shown at the field) and
  a lifetime choice: "Server default" (no `expires_in`), 30 days (`720h`), 90 days (`2160h`), 1 year (`8760h`). A `400`
  naming `expires_in` (the operator's maximum is lower) is shown at the lifetime field.
- **D4 Show once** (decided). The answer's `token` is held in component state only, shown in a second dialog with a copy
  button (a status message announces "Copied" or the failure), and set to empty when the dialog closes. It is never put
  into `localStorage`, `sessionStorage`, the URL, a query cache or a log line. A test renders, closes, and asserts the
  value is gone from the document and from both storages.
- **D5 Revoke** (decided). The existing confirmation (`ConfirmDialog`, alert dialog) names the token; the result is
  announced by a status element; focus returns to the row's button or, when the row is gone, to the heading.
- **D6 Session identity** (decided). Token requests use the session cookie and omit the stored admin key. Signed-in
  detection: the page calls `GET /auth/me` without the `X-API-Key` header and counts a user as signed in only when the
  answer is `200` with `authenticated` true and a real user id (the endpoint answers `200` with `authenticated` false
  when there is no session; with the admin key it reports a made-up admin user, which is why the key is left out of this
  call). Otherwise (admin key only, or OAuth not configured) the page shows a notice that tokens need a signed-in user
  account and renders no table and no "Create token" button.
- **D7 Design gate** (decided). The look is not drawn yet and has no approval line. It is designed in an owner-attended
  Penpot session (Pi skill `design-iteration`) within the `console-2` series; the owner's approval commit records the
  approval line with the frame ids. No agent writes that line. After the approval, an update of this change adds the
  frame ids, the `aria-modal` count of a `console-accessibility` delta for "All dialogs marked" (the two new form
  dialogs count; the confirmation reuses `ConfirmDialog`) and the Design OS section text.
- **D8 Build order** (decided). The build depends on `user-token-expiry` merged, `console-2` M1 (shell and navigation
  look) merged and the approved design merged into `main`; its first task is the gate of the `df-readiness` rule C6,
  read from `origin/main`. This change archives after `console-2`, because both modify "One section per console area";
  the delta here carries the route and section sets of `console-2` plus `tokens` and `api-tokens`.

## Risks / Trade-offs

- [The token value lingers in memory or the clipboard] → state cleared on close, not stored; the clipboard is the user's
  choice and the dialog says so.
- [The look is not drawn yet] → the build cannot start before the approval commit; stated at the gate.
- [Two changes modify one design-os requirement] → D8 fixes the archive order and the delta states the full text.

## Migration Plan

Console only. Deploy the new image. Rollback: previous image.

## PR text

Title: `feat(console): API tokens page`

Body:

```markdown
## Description

OpenSpec change `console-api-tokens`: a console section "API tokens" where a signed-in user lists, creates and revokes
personal API tokens. A new token is shown once and never stored. Needs `user-token-expiry` and the approved design.

## Type of Change

- [x] New feature

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none beyond the embedded console

## How Was This Tested?

`scripts/df-check.sh` (Vitest page tests, design-os drift test, contrast scan) and the Playwright check of the page.
```
