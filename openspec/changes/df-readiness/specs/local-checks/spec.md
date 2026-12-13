# Spec Delta: local-checks

## Purpose

Defines the one command that runs the repository checks outside CI, in a Dark Factory sandbox or on a maintainer's
machine, and the count-only safety checks it includes.

## ADDED Requirements

### Requirement: One check command

`scripts/df-check.sh` SHALL run, in this order: console install and build, `gofmt -l .`, `go vet ./...`,
`go test -short ./...`, `go mod tidy -diff`, `golangci-lint run`, console lint, type check and tests,
`markdownlint-cli2` over all Markdown files, `openspec validate --all --strict`, `gitleaks` over the commits since the
base, and `scripts/safety-check.sh`. A tool that is not installed SHALL be reported as skipped. The command SHALL leave
tracked files unchanged.

#### Scenario: No tracked change

- **WHEN** `scripts/df-check.sh` has run and `git status --porcelain --untracked-files=no` runs
- **THEN** it prints nothing

### Requirement: Check results and exit status

`scripts/df-check.sh` SHALL print one line `ok <check>`, `fail <check>` or `skip <check> (<reason>)` per check and a last
line `df-check: <n> ok, <m> fail, <k> skip`, and SHALL exit `0` only when no check failed.

#### Scenario: Clean tree

- **WHEN** `scripts/df-check.sh` runs in the sandbox image on an unchanged `main`
- **THEN** the last line reports `0 fail` and the exit status is `0`

#### Scenario: A failing check

- **WHEN** a Go file is left unformatted and `scripts/df-check.sh` runs
- **THEN** the output has `fail gofmt` and the exit status is `1`

### Requirement: Runs without workstation resources

`scripts/df-check.sh` and `scripts/safety-check.sh` SHALL NOT read `.env` or `providers.json`, SHALL NOT call Docker,
SHALL NOT use macOS-only tools or GNU-only options (so they run in the sandbox and on macOS), and SHALL reach no host
other than the Go module proxy, the Go checksum database and the npm registry.

#### Scenario: No forbidden reference

- **WHEN** `grep -cE '(^|[^A-Za-z_.])\.env([^.A-Za-z_]|$)|providers\.json|\bdocker\b|\bsecurity\b|pbcopy|\bbrew\b' scripts/df-check.sh scripts/safety-check.sh`
  runs
- **THEN** it prints `0` for each file

#### Scenario: Offline after the first install

- **WHEN** the Go module cache and `web/console/node_modules` are filled and `scripts/df-check.sh` runs without any
  network
- **THEN** no check fails because of the network

### Requirement: Live database mode

With `--db`, `scripts/df-check.sh` SHALL start a throwaway PostgreSQL server as the current non-root user in a temporary
directory, listening only on a Unix socket there, export `DATABASE_URL` for it, run `go test ./...` instead of
`go test -short ./...`, and stop the server and remove the directory on exit, also after a failure. Without the server
binaries or as root it SHALL report `fail db` with the reason.

#### Scenario: Live tests run

- **WHEN** `scripts/df-check.sh --db` runs in the sandbox image
- **THEN** `internal/database/migrate_live_test.go` runs instead of being skipped (the `go test -v` output of the
  package has no `DATABASE_URL not set` skip) and no `postgres` process remains afterwards

#### Scenario: Root refused

- **WHEN** `scripts/df-check.sh --db` runs as UID `0`
- **THEN** the output has `fail db` and names the reason

### Requirement: Safety checks cover diff, commits and texts

`scripts/safety-check.sh [--base <ref>] [--text <file>]...` SHALL run the secret grep on the branch diff since the base
(default `origin/main`), the staged diff and the commit messages; the public text checks of `AGENTS.md` on the branch
diff, the commit messages and the commit addresses; the local names check when `.public-check.local.txt` exists; and the
secret, address and email checks on every `--text` file. It SHALL exit `1` when a count is not `0`.

#### Scenario: PR text checked

- **WHEN** `scripts/safety-check.sh --text pr.md` runs on a file that holds a private network address
- **THEN** the output counts it under the text check and the exit status is `1`

#### Scenario: Missing base

- **WHEN** the base ref does not exist
- **THEN** the script exits `1` with a message that names `--base`

### Requirement: Safety output is counts only

`scripts/safety-check.sh` SHALL print only check names and counts, never a matching line or value.

#### Scenario: Finding counted, not shown

- **WHEN** a commit on a test repository adds a line with a string that matches the secret grep (built at run time by
  the test) and `scripts/safety-check.sh` runs
- **THEN** the output has `fail secret-diff 1`, does not contain the string, and the exit status is `1`
  (test `tests/df_rules_test.go`)

### Requirement: Safety patterns equal AGENTS.md

The patterns of `scripts/safety-check.sh` SHALL be byte-identical to the patterns of the public text check and the secret
grep in `AGENTS.md`.

#### Scenario: Patterns equal AGENTS.md

- **WHEN** every quoted `grep -E` pattern of at least 10 characters in the sections "Public repository" and "Checks
  before reporting" of `AGENTS.md` is searched in `scripts/safety-check.sh`
- **THEN** each is found verbatim (test `tests/df_rules_test.go`)
