# Proposal: user-token-expiry

## Why

Personal API tokens (`ppm_…`) never expire. A leaked token stays valid until someone notices and revokes it.
`user_api_tokens.expires_at` already exists and the token lookup honours it, but nothing ever sets it. `SETUP.md`
documents an `expires_in` request field that the handler ignores, a Bearer-authenticated token creation that the server
refuses (`403`) and a console path for token management that does not exist.

This change is also the first task of the Dark Factory (DF) pilot (`df-readiness`): one small PR with a spec, a
database touch and a handler, built and checked entirely inside the sandbox.

## What Changes

- **Default lifetime**: a token created without `expires_in` expires after `USER_TOKEN_DEFAULT_TTL` (duration, default
  `2160h`, 90 days).
- **Requested lifetime**: `POST /auth/tokens` accepts the optional `expires_in` (Go duration string, as `SETUP.md`
  documents); it must be positive and at most `USER_TOKEN_MAX_TTL` (duration, default `8760h`, one year), else the
  answer is `400` and no token exists.
- **Consistent settings**: one validation function, used by `Load()` and by the settings PATCH, keeps both values
  non-negative; `USER_TOKEN_MAX_TTL=0` means no cap and only then may `USER_TOKEN_DEFAULT_TTL` be `0` (no expiry); with
  a non-zero maximum the default must be positive and at most the maximum. `Load()` fails on a violation; a PATCH that
  would produce one answers `400` and changes nothing.
- **Response**: the creation response gains `expiresAt` (RFC 3339, or `null` for a token without expiry); the list
  already returns it.
- **Settings**: both values are settings of the registry (type duration), listed in `.env.example` and in the
  configuration reference.
- **Tokens created before** keep `expires_at = NULL`; no migration rewrites them. The upgrade note says so and points to
  revocation.
- **Creation still needs a session**: a Bearer-authenticated request gets `403` whatever `expires_in` says, so a stolen
  token cannot mint successors.
- **Docs**: Swagger annotations for the three token endpoints (absent today); `SETUP.md` "Creating Bearer tokens" says
  that creation needs a signed-in session, shows an `expires_in` example and describes token management through the API
  until `console-api-tokens` lands (the documented console path does not exist).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `user-api-tokens`: ADDED requirements for the default and the requested lifetime, consistent lifetime settings,
  expired tokens and tokens without expiry; MODIFIED "Token creation needs a session" with the `expires_in` scenario.

## Impact

- Code: `internal/config/config.go` and `settings_registry.go` (two fields, one validation function), an
  `internal/config` test, `cmd/server/settings_handlers.go` (PATCH validation), `cmd/server/token_handlers.go`,
  `cmd/server/interfaces.go` (`CreateUserAPIToken` gains the expiry) and its mock, `internal/database/database.go` (the
  insert), `docs/` (Swagger), `SETUP.md`, `.env.example`, `CHANGELOG.md`, tests next to each.
- Database schema: none (the column `expires_at` exists; the insert writes it).
- HTTP API: `POST /auth/tokens` accepts `expires_in` and answers `expiresAt`; new `400` cases on token creation and on
  `PATCH /admin/settings`.
- Environment variable names: `USER_TOKEN_DEFAULT_TTL`, `USER_TOKEN_MAX_TTL` (both optional, with defaults).
- `providers.json` fields: none. Docker image: none.

## Out of scope

- Changing existing tokens (no migration, no bulk expiry), token rotation, an admin view of all tokens, the console page
  (`console-api-tokens`), token scopes.
