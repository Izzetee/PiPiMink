# Design: fix-user-token-auth

## Context

`identifyCaller` resolves a Bearer token with `GetUserByAPIToken`, which calls `GetUserByID`; that query named a column
the `users` table does not have, so the error path returned `AuthPublic` and every token request got 401. Earlier
commits of this branch fix the query and remove raw upstream response bodies from the log. Review round 1 listed what
was left.

## Decisions

- **D1 Metadata-only logs** (decided). Routing, tagging and judge lines log byte lengths and scores. The prompt, the
  routing `reason`, extracted tag JSON and the judge `reason` are never logged. Regression tests capture the standard
  logger and assert the text is absent on the routing, tagging and judge-success paths.
- **D2 Revoke on delete** (decided, reversible). `user_api_tokens` has no foreign key; `DeleteUser` runs
  `UPDATE user_api_tokens SET revoked = TRUE` and the `DELETE` in one transaction. Revoking keeps the audit rows and is
  additive; a reused user ID can no longer revive old tokens.
- **D3 No token minting by token** (decided, reversible). `authMiddleware` sets a Bearer flag in the context when the
  caller was resolved from a Bearer header (a Bearer header decides the caller before any cookie), and
  `handleCreateToken` answers `403`. Listing and revoking stay open to the token holder.
- **D4 Expiry stays out** (decided). A default expiry changes the behaviour of every existing token and needs a console
  design; it is a backlog row.

## Risks / Trade-offs

- [Scripts that create tokens with a token break] → they must use a session; intended.
- [Fewer details in the log for debugging] → lengths and scores remain; content is in the database where stored.

## Migration Plan

Deploy the new image. Rollback: previous image (no schema change).

## Review round 1

| Finding | Resolution |
| --- | --- |
| R1 prompt and routing reason logged | fixed (D1) |
| R2 tag output logged on three paths | fixed (D1), test |
| R3 judge reason logged | fixed (D1), test |
| R4 OpenSpec change missing | fixed: this change |
| S1 same as R1 | fixed (D1) |
| S2 Bearer token can mint tokens; no expiry | minting fixed (D3); expiry in the backlog (D4) |
| S3 deleted user's tokens stay valid | fixed (D2), test |
| S4 same as R2, R3 | fixed (D1) |

## PR text

Title: `fix(auth): personal API tokens authenticate again and logs carry no user content`

Body:

```markdown
## Description

OpenSpec change `fix-user-token-auth`: personal Bearer tokens resolve their user again (the lookup selected a
non-existent column). The server log no longer carries prompts, model output, routing reasons, tag output or judge
explanations (names, counts, byte lengths and scores only). Deleting a user revokes that user's API tokens. A request
authenticated by a Bearer token can no longer create tokens (403); a session is required.

## Type of Change

- [x] Bug fix

## Impact

- Database schema: none
- HTTP API: POST /auth/tokens answers 403 to a Bearer-authenticated request
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

go test -short ./... (sqlmock for DeleteUser, captured-log tests for routing, tagging and judge, middleware test for
token creation); live PostgreSQL test for the token lookup.
```
