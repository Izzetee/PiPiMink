# Design: user-token-expiry

## Context

`POST /auth/tokens` (`cmd/server/token_handlers.go`) calls `CreateUserAPIToken(userID, name)`; the insert leaves
`user_api_tokens.expires_at` `NULL`. The lookup behind Bearer authentication already rejects a token whose `expires_at`
is in the past. The list endpoint already returns `expires_at`. The settings registry
(`internal/config/settings_registry.go`) holds typed settings with `GetSettingValue` and `SetSettingValue`; the PATCH
handler validates only that the keys exist, writes the file, then sets the in-memory values. `SETUP.md` documents an
`expires_in` field the handler ignores.

## Goals / Non-Goals

**Goals:** tokens expire by default; a caller can ask for a shorter or, within a cap, a longer life; operators can cap
or disable the default; the setting pair cannot be made contradictory at start or at runtime; a stolen token still
cannot create successors.

**Non-Goals:** expiring or rotating existing tokens, an admin view of all tokens, the console page
(`console-api-tokens`), token scopes.

## Decisions

- **D1 Two settings, one rule** (decided). `USER_TOKEN_DEFAULT_TTL` (default `2160h`) and `USER_TOKEN_MAX_TTL` (default
  `8760h`), type duration, category `server` in the settings registry. A function `config.ValidateUserTokenTTL(def, max
  time.Duration) error` states the rule (both non-negative; max `0` means no cap and only then may the default be `0`;
  with a non-zero maximum the default is positive and at most the maximum). `Load()` calls it and fails with an error
  naming both variables, and fails too when either variable is set to something that is not a duration (the existing
  loaders fall back to the default silently; these two must not). The PATCH handler validates before it writes the file:
  every value of the two keys must parse as a non-negative duration, a key sent twice in one request is `400`, and the
  pair the request would produce (the request's value for a key it carries, the running value for the other) must pass
  the function. Only then does it write `.env` and set the in-memory values, so a `400` writes nothing, and the later
  in-memory set cannot fail on these keys. Rejecting a contradictory pair at start is safer than clamping silently, and
  one function keeps both entry points identical. Decided while building: the PATCH takes the two values as JSON
  strings only (a number or `null` is `400`), and a mutex holds validation, file write and in-memory set together, so
  two concurrent patches cannot combine into a pair neither validated. The handler of `POST /auth/tokens` reads the
  pair under the same lock, and `GET /admin/settings` builds its settings under it. A variable that is set but empty
  counts as a value that is not a duration and stops the start; only an absent variable gives the default. The pair
  error of `Load()` adds a hint to check the environment and `.env`.
- **D2 `expires_in` is a Go duration string** (decided; as `SETUP.md` documents). Not parseable, not positive, or longer
  than a non-zero maximum: `400` with a message naming `expires_in`, before any database call. An absent or empty (`""`)
  field uses the default; a default of `0` gives `NULL`. One behaviour: empty means "not requested", a non-empty value
  that does not parse is `400`. Decided while building: only an empty body (or an absent field) means the defaults.
  Any other body that cannot be decoded, including data after the JSON object, is `400` and no token is created, and the
  message names `expires_in` when that field has the wrong type. Ignoring the error, as the handler did before, would
  give `{"expires_in": 3600}` the default lifetime, longer than requested. The body `null`, `"expires_in": null` and
  a field the request does not have (`expiresIn`, say) are `400` too. A body of only white space carries no request and
  counts as empty. Repeated keys follow the JSON rule of Go's decoder (the last one wins) and key letter case stays as
  Go decodes it (matched without regard to case).
- **D3 The expiry is computed in the handler** (decided). `CreateUserAPIToken(userID, name string, expiresAt
  *time.Time)` in `cmd/server/interfaces.go` and `internal/database/database.go` writes `expires_at` (`NULL` for a nil
  pointer); the handler passes `now + ttl` from one `time.Now()` call, so the response `expiresAt` and the stored value
  are equal (cut to microseconds, the precision of the `TIMESTAMPTZ` column). The mock in `cmd/server/handlers_test.go` follows the interface.
- **D4 Existing tokens are untouched** (decided). A migration that set an expiry would log users out without warning.
  The upgrade note in `SETUP.md` says old tokens keep working until revoked and tells operators to revoke and recreate
  them for an expiry.
- **D5 The `403` for Bearer callers stays** (decided; unchanged behaviour, now covered with and without `expires_in`).
  The check runs before the body is read, so `expires_in` cannot influence it.
- **D6 Swagger and docs** (decided). Annotations for `POST /auth/tokens`, `GET /auth/tokens` and `DELETE
  /auth/tokens/{id}` (absent today), then `./scripts/generate-swagger.sh`. `SETUP.md` "Creating Bearer tokens": creation
  needs a signed-in session, an `expires_in` example, token management through the API until `console-api-tokens` lands;
  the configuration reference lists both variables; `.env.example` gets the two names with the defaults as comments.

## Risks / Trade-offs

- [Scripts and integrations break after 90 days] → intended; the default can be raised or disabled with the settings,
  and the response carries `expiresAt` so clients can plan a renewal. The release notes carry an upgrade line.
- [A PATCH changes one value of the pair] → D1 validates the pair the request would produce, so changing only the
  maximum below the current default fails with `400` until both are patched together.
- [In-memory settings are read while a PATCH writes them] → for the lifetime pair, token creation and
  `GET /admin/settings` read under the lock the PATCH writes under (D1), so no read is torn. Other settings are read
  without it, as before this change.

## Migration Plan

No schema change. Deploy the new image; new tokens get the default expiry, existing tokens keep `expires_at NULL`.
Rollback: the previous image ignores the new variables and `expires_in`; tokens created meanwhile keep their stored
expiry, which the old lookup also honours.

## PR text

Title: `feat(auth): default and bounded lifetime for personal API tokens`

Body:

```markdown
## Description

OpenSpec change `user-token-expiry`: `POST /auth/tokens` gives every new token an expiry (`USER_TOKEN_DEFAULT_TTL`,
default 90 days) and accepts `expires_in` up to `USER_TOKEN_MAX_TTL` (default one year). Both settings are validated
together at start and on `PATCH /admin/settings`. The creation response carries `expiresAt`. Tokens created before keep
no expiry; revoke and recreate them to give them one. Creation still needs a signed-in session. Swagger now documents
the three token endpoints.

## Type of Change

- [x] New feature

## Impact

- Database schema: none (the column `expires_at` exists)
- HTTP API: `POST /auth/tokens` accepts `expires_in` and returns `expiresAt`; new `400` cases on token creation and on
  `PATCH /admin/settings`
- Environment variable names: `USER_TOKEN_DEFAULT_TTL`, `USER_TOKEN_MAX_TTL`
- providers.json fields: none
- Docker image: none

## How Was This Tested?

`scripts/df-check.sh --db` (unit tests for the settings rule, the PATCH validation, the handler and the insert; live
database tests for the expiry check).
```
