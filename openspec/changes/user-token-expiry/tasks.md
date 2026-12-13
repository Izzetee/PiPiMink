# Tasks: user-token-expiry

Section 1 is this planning change. Sections 2 to 8 are the build tasks, one pull request, size S. The change is the
pilot of the Dark Factory (section "Dark Factory execution"). "Test first" means the named test is written and seen
failing before the code.

## Dark Factory execution

The build runs in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of the
`AGENTS.md` section "Dark Factory runs". This is a small change (one PR, no milestones; delegation protocol rule 6):

- Units: one `implementer` task owns the pull request on its own task, without `base_task`, and works through sections
  2 to 8; `reviewer` and `security` run with `base_task` = the implementer task (`security` is required: the change
  touches tokens and configuration write-back); the `coordinator` completes with a delegation summary; the owner merges.
- Preconditions: `df-readiness` merged (PRs (a) to (c)) and the sandbox image digest pinned in the DF project; the
  coordinator task `depends_on` that merge with kind `done`.
- Final checks (section 8): `scripts/df-check.sh --db` (live database tests exist) and
  `scripts/safety-check.sh --only text --text <PR text file>`; each must report `0 fail` or only `ok` lines. Completion
  per role as in the `AGENTS.md` section: the PR owner sets and checks the PR text and sees `ci-ok` green on the pushed
  head with `read_ci_status`.
- Diff checks that compare with `origin/main` start with `git fetch origin main`.
- Owner items: none of the tasks touches a guardrail or DF-protected path. The `AGENTS.md` defaults table gains the two
  variable names in the consolidated update of `release-2-0`; see the Handoff.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (decisions D1 to D6, PR text), delta spec `user-api-tokens` and tasks written; check:
  `openspec validate user-token-expiry --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`

## 2. Settings rule and configuration

- [ ] 2.1 Test first: `internal/config/user_token_ttl_test.go` (spec "Lifetime settings are consistent" scenarios
  "Default zero with a cap" and "Unparseable value at start", a table of valid and invalid pairs, the defaults `2160h`
  and `8760h`), then `ValidateUserTokenTTL`, the two `Config` fields, the `Load()` rule and the two registry entries
  (type duration, category `server`, `GetSettingValue` and `SetSettingValue` cases) per design D1; check: `go test
  -short ./internal/config/...` passes

## 3. Settings PATCH

- [ ] 3.1 Test first: `cmd/server/settings_handlers_test.go` (spec "Lifetime settings are consistent" scenarios "PATCH
  that breaks the rule", "PATCH with a value that is not a duration" and "PATCH of both values": `400` with unchanged
  values and an unchanged file, `200` for the valid pair), then the validation in `handlePatchSettings` that parses
  every value, rejects a duplicate key and applies the pair rule before `.env` is written (D1); check: the named tests
  pass

## 4. Database insert

- [ ] 4.1 Test first: a sqlmock test of the insert in `internal/database/` (spec "Default token lifetime" scenario
  "Default expiry", row part: the statement carries `expires_at`, `NULL` for a nil expiry), then
  `CreateUserAPIToken(userID, name, expiresAt *time.Time)`, the interface in `cmd/server/interfaces.go` and the mock in
  `cmd/server/handlers_test.go` (D3), and in the same task every existing caller so nothing is red between tasks:
  `handleCreateToken` passes `nil` until task 5.1, `cmd/server/auth_middleware_test.go` asserts the call with three
  arguments, and `internal/database/migrate_live_test.go` passes the extra argument; check: `go build ./...` and
  `go test -short ./internal/database/... ./cmd/server/...` pass
- [ ] 4.2 Live tests in `internal/database/` (spec "Expired tokens are rejected" and "Tokens without expiry stay
  valid"); check: they pass under `scripts/df-check.sh --db` (with PostgreSQL)

## 5. Handler

- [ ] 5.1 Test first: `cmd/server/token_handlers_test.go` (spec "Default token lifetime" both scenarios, "Requested
  lifetime is bounded" all scenarios including "Empty requested lifetime", "Token creation needs a session" both
  scenarios including "Bearer-authenticated token creation stays 403" with and without `expires_in`), then
  `handleCreateToken` with D2, D3 and D5 and the `expiresAt` response field (existing token handler tests are updated
  for the new field and the default expiry in the same task); check: the named tests pass and `go test -short
  ./cmd/server/...` passes

## 6. Swagger

- [ ] 6.1 Swagger annotations for `POST /auth/tokens`, `GET /auth/tokens` and `DELETE /auth/tokens/{id}` (D6), then
  `./scripts/generate-swagger.sh` and commit `docs/`; check: `grep -c '"/auth/tokens"' docs/swagger.json` prints `1`

## 7. Docs and changelog

- [ ] 7.1 `SETUP.md` "Creating Bearer tokens" and the upgrade note (D4, D6), the configuration reference rows, the two
  names in `.env.example` with their defaults as comments, `CHANGELOG.md` entry under `[Unreleased]`; check:
  `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes and `grep -c 'USER_TOKEN_DEFAULT_TTL' .env.example SETUP.md`
  prints at least `1` per file

## 8. Final checks

- [ ] 8.1 `scripts/df-check.sh --db` covers the `AGENTS.md` check list (gofmt, vet, tests with PostgreSQL,
  `go mod tidy`, lint, markdownlint, `openspec validate --all --strict`, secret scan); `./scripts/generate-swagger.sh`
  leaves `docs/` unchanged; check: `scripts/df-check.sh --db` reports `0 fail`
- [ ] 8.2 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines

## Handoff

- Owner, in the consolidated `AGENTS.md` update before the 2.0 tag (`release-2-0` Handoff): the defaults table gains
  `USER_TOKEN_DEFAULT_TTL` and `USER_TOKEN_MAX_TTL`; a guardrail edit DF cannot push.
- Operators: tokens created before this change keep no expiry; revoke and recreate them to give them one.
- Release tag and release notes stay with the owner.
