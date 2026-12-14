# Proposal: console-api-tokens

## Why

Users can create, list and revoke personal API tokens only through the HTTP API. `SETUP.md` points to a console page for
it that does not exist. With `user-token-expiry` every new token has an expiry, so users need a place to see when their
tokens run out and to replace them.

## What Changes

- **A console section "API tokens"** at `/console/tokens` with a navigation item for every signed-in user (not behind
  the admin gate): the user's tokens with name, created, last used, expires ("Never" when unset) and a status in words
  (Active, Expired, Revoked).
- **"Create token" dialog**: name (required) and lifetime ("Server default", 30 days, 90 days, 1 year, sent as
  `expires_in` `720h`, `2160h`, `8760h`; "Server default" sends no `expires_in`); a `400` from the server is shown as
  the field error. The new token is shown once in a dialog with a copy button and an announced result, is cleared from
  memory when the dialog closes and is never written to storage, the URL or a log.
- **Revoke** with a confirmation that names the token and an announced result.
- **Session only**: token requests carry the session cookie and never the stored admin key, because the server answers
  the admin identity with `400`. Without a signed-in user (admin key only, or OAuth not configured) the page explains
  that tokens need a signed-in user account.
- **Docs**: `SETUP.md` points to the page; the Design OS section `api-tokens` (`product/sections/api-tokens/spec.md`)
  and its route entry.

## Capabilities

### New Capabilities

- `console-api-tokens`: the page, its states and its accessibility.

### Modified Capabilities

- `design-os`: the route `tokens` and the section `api-tokens` join "One section per console area".

## Impact

- Code: `web/console/src/App.tsx` (route), the navigation item (`components/shell/`), a new page
  `pages/TokensPage.tsx` with its components, `api/tokens.ts`, `types/tokens.ts`, `design-os.test.ts` (route map),
  `product/sections/api-tokens/spec.md`, `SETUP.md`, `CHANGELOG.md`, tests next to each.
- Database schema: none. HTTP API: none (uses the endpoints of `user-token-expiry`). Environment variable names: none.
  `providers.json` fields: none. Docker image: none beyond the embedded console.
- Console: one new section, designed in Penpot first (owner-attended `design-iteration` within the `console-2` series).

## Out of scope

- Admin management of other users' tokens, token scopes, rotation, the Penpot design step in the build, changes to
  the token endpoints.
