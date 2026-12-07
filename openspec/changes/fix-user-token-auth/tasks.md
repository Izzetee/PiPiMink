# Tasks: fix-user-token-auth

## 1. Token lookup

- [x] 1.1 `GetUserByID` selects the `GetUserByEmail` columns; check: unit and live-database tests for the lookup

## 2. Log privacy

- [x] 2.1 Remove raw upstream bodies from the log (chat, routing, tagging, judge)
- [x] 2.2 Routing, tagging and judge lines log metadata only (D1); check: captured-log tests assert the prompt, reason,
  tag text and judge reason are absent

## 3. Tokens

- [x] 3.1 `DeleteUser` revokes the user's tokens in the same transaction (D2); check: sqlmock test
- [x] 3.2 `POST /auth/tokens` answers `403` to a Bearer-authenticated request (D3); check: middleware test

## 4. Docs and final checks

- [x] 4.1 `CHANGELOG.md` entries under `[Unreleased]`; backlog row for default token expiry in `openspec/project.md`
- [x] 4.2 `gofmt -l .` empty, `openspec validate --all --strict` passes, secret grep and public text check print `0`

## Handoff

- None. No owner action beyond the merge.
