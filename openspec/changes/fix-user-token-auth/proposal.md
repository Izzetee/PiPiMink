# Proposal: fix-user-token-auth

## Why

Personal API tokens (`Authorization: Bearer ppm_…`) were answered with 401 for every request: the user lookup behind a
token selected a column that does not exist. While fixing it, review found that the server log still carried user
prompts, routing reasons, tag output and judge explanations, that deleting a user left that user's tokens unrevoked, and
that a Bearer token could mint further tokens that outlive its own revocation.

## What Changes

- **Token lookup**: `GetUserByID` selects the same columns as `GetUserByEmail`, so a valid token resolves its user.
- **Log privacy**: no log line carries a user prompt, model output, routing reason, extracted tag output or judge
  explanation; lines keep model names, counts, byte lengths and scores.
- **User deletion**: `DeleteUser` revokes the user's API tokens in the same transaction.
- **Token creation**: `POST /auth/tokens` answers `403` to a request authenticated by a Bearer token; a session (or the
  admin key, which already gets `400`) is needed.

## Capabilities

### New Capabilities

- `user-api-tokens`: how personal Bearer tokens authenticate and are created and revoked.
- `log-privacy`: what the server log may and may not contain.

### Modified Capabilities

None.

## Impact

- Code: `internal/database/database.go`, `cmd/server/auth_middleware.go`, `cmd/server/token_handlers.go`,
  `internal/llm/model_selection.go`, `internal/llm/model_tags.go`, `internal/benchmark/scorer.go`, tests next to them,
  `CHANGELOG.md`, `openspec/project.md` (backlog row).
- Database schema: none (queries only). HTTP API: `POST /auth/tokens` may answer `403`. Environment variable names:
  none. `providers.json` fields: none. Docker image: none.

## Out of scope

- A default expiry for tokens (backlog in `openspec/project.md`): tokens still never expire unless revoked.
- Separating an admin user's token from admin rights.
