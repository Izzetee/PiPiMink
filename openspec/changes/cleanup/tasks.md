# Tasks: cleanup

## 1. Module path and go.mod

- [ ] 1.1 Run `go mod edit -module github.com/Izzetee/pipimink` and replace every `"PiPiMink/` import with
  `"github.com/Izzetee/pipimink/`; check: `go list -m` prints `github.com/Izzetee/pipimink` and the legacy-import count
  of `specs/go-module/spec.md` prints `0`
- [ ] 1.2 Remove the comment lines and hand-made `require` blocks from `go.mod`, run `go mod tidy`; check:
  `grep -c '^require' go.mod` prints `2` and `go mod tidy && git diff --exit-code -- go.mod go.sum` exits `0`
- [ ] 1.3 Build the console, then verify the Go side; check: `cd web/console && npm ci && npm run build`, then
  `gofmt -l .` prints nothing, `go vet ./...` and `go test -short ./...` pass
- [ ] 1.4 Regenerate Swagger; check: `./scripts/generate-swagger.sh && git diff --exit-code -- docs/` exits `0` (any diff
  is explained in the PR text)

## 2. Scripts

- [ ] 2.1 `scripts/update_models.sh`: require `ADMIN_API_KEY` (`: "${ADMIN_API_KEY:?ADMIN_API_KEY is not set}"` or an
  equivalent message), drop the placeholder fallback, send the header with `-H @-`; check: a new Go test
  `tests/scripts_test.go` runs the script with a stub `curl` first on `PATH` in a temporary directory and asserts the
  scenarios of `specs/admin-scripts/spec.md` (exit code, call count, `0` key occurrences in the arguments); it runs in
  `go test -short ./...` and skips when `bash` is missing
- [ ] 2.2 `scripts/test_chat_request.sh`: pass the optional credential with `-H @-`; check: the same test file covers
  scenario "Chat smoke script with a token"
- [ ] 2.3 Run `shellcheck scripts/*.sh` when installed; check: no new warning

## 3. Stale files and docs

- [ ] 3.1 Delete `scripts/cleanup.sh` and `config.LoadConfig()`; check: `go build ./...` passes and
  `grep -rc 'LoadConfig()' --include='*.go' . | awk -F: '{s+=$2} END {print s+0}'` prints `0`
- [ ] 3.2 If D2 is approved, delete `docker-compose.yml`; check: `./scripts/start-stack.sh` still references only
  `docker-compose-db.yml`, `docker-compose-app.yml` and `docker-compose-authentik.yml`
  (`grep -c 'docker-compose.yml' scripts/start-stack.sh` prints `0`)
- [ ] 3.3 Update `SETUP.md` and `CONTRIBUTING.md` (Go version from `go.mod`, helper-script table without `cleanup.sh`,
  `release-check.sh` marked local and untracked) and `SECURITY.md` (Compose file names); check:
  `grep -c 'Go 1.25' SETUP.md CONTRIBUTING.md` prints `0` per file and `npx markdownlint-cli2 "**/*.md" "#node_modules"`
  passes
- [ ] 3.4 Add a `CHANGELOG.md` `[Unreleased]` entry (module path, script behaviour, removed files); check: markdownlint
  passes

## 4. Final checks

- [ ] 4.1 Secret grep and public text check of `AGENTS.md` on the branch diff print `0`; `openspec validate cleanup
  --strict` passes

## Handoff

- None. No owner action beyond the plan gate and the merge.
