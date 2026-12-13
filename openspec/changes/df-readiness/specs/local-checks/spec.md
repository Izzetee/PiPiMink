# Spec Delta: local-checks

## Purpose

Defines the one command that runs the repository checks outside CI, in a Dark Factory sandbox or on a maintainer's
machine, and the count-only safety checks it includes.

## ADDED Requirements

### Requirement: One check command

`scripts/df-check.sh` SHALL run, in this order: console install and build, `gofmt -l .`, `go vet ./...`,
`go test -short ./...`, `go mod tidy -diff`, `golangci-lint run`, console lint, type check and tests,
`markdownlint-cli2` over all Markdown files, `openspec validate --all --strict`, `gitleaks` over the commits since the
base, and `scripts/safety-check.sh`. It SHALL leave tracked files unchanged.

#### Scenario: No tracked change

- **WHEN** `scripts/df-check.sh` has run and `git status --porcelain --untracked-files=no` runs
- **THEN** it prints nothing

### Requirement: Mandatory tools fail, optional tools skip

Before any check, `scripts/df-check.sh` SHALL verify the mandatory tools (`git`, `go`, `gofmt`, `node`, `npm`,
`openspec`, `markdownlint-cli2`, and with `--db` the PostgreSQL commands); a missing one SHALL give
`fail preflight (missing: <names>)`, run no check and exit `1`. Only the tools `AGENTS.md` names as "when installed"
(`golangci-lint`, `gitleaks`) SHALL be reported as `skip <tool> (not installed)` when missing.

#### Scenario: Missing mandatory tool

- **WHEN** `scripts/df-check.sh` runs with a `PATH` of stub tools that lacks `openspec`
- **THEN** the output has `fail preflight (missing: openspec)`, no stub is called and the exit status is `1`
  (test `tests/df_check_test.go`)

#### Scenario: Missing optional tool

- **WHEN** every stub passes and `golangci-lint` is missing
- **THEN** the output has `skip golangci-lint (not installed)` and the exit status is `0`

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
SHALL NOT use macOS-only tools or GNU-only options (so they run in the sandbox and on macOS), SHALL fetch nothing outside
the lockfiles (`npm ci`, `npx --no-install`), and SHALL reach no host other than the egress contract of stage 1:
`proxy.golang.org`, `sum.golang.org` and `registry.npmjs.org`.

#### Scenario: No forbidden reference

- **WHEN** `grep -cE '(^|[^A-Za-z_.])\.env([^.A-Za-z_]|$)|providers\.json|\bdocker\b|\bsecurity\b|pbcopy|\bbrew\b' scripts/df-check.sh scripts/safety-check.sh`
  runs
- **THEN** it prints `0` for each file, and `grep -cE 'npx [^-]' scripts/df-check.sh` prints `0`

#### Scenario: Offline after the first install

- **WHEN** the Go module cache and `web/console/node_modules` are filled and `scripts/df-check.sh` runs without any
  network
- **THEN** no check fails because of the network

#### Scenario: Cold cache under the egress contract

- **WHEN** the first Dark Factory run of the project starts with an empty task volume and only the three stage 1 hosts
  allowed, and `scripts/df-check.sh` runs
- **THEN** it reports `0 fail` and the network traffic page shows no blocked host (owner check, Handoff)

### Requirement: Live database mode

With `--db`, `scripts/df-check.sh` SHALL start a throwaway PostgreSQL server as the current non-root user (also for a
UID without a passwd entry) in a temporary directory listening only on a Unix socket, export its `DATABASE_URL`, run
`go test ./...` instead of `go test -short ./...`, and stop the server and remove the directory on every exit.

#### Scenario: Live tests run

- **WHEN** `scripts/df-check.sh --db` runs in the sandbox image
- **THEN** `internal/database/migrate_live_test.go` runs instead of being skipped (the `go test -v` output of the
  package has no `DATABASE_URL not set` skip) and no `postgres` process remains afterwards

### Requirement: Database mode never uses another database

With `--db`, `scripts/df-check.sh` SHALL unset any inherited `DATABASE_URL` before the setup and export only the
throwaway one. On setup failure or as root it SHALL report `fail db` with the reason, keep `DATABASE_URL` unset and run
the Go tests with `-short`.

#### Scenario: Setup failure never uses an inherited database

- **WHEN** `scripts/df-check.sh --db` runs with an inherited dummy `DATABASE_URL` and an `initdb` stub that fails
- **THEN** the output has `fail db`, the `go` stub runs `test -short` and sees no `DATABASE_URL`, and the exit status is
  `1` (test `tests/df_check_test.go`)

#### Scenario: Root refused

- **WHEN** `scripts/df-check.sh --db` runs as UID `0`
- **THEN** the output has `fail db` and names the reason

### Requirement: Safety checks cover diff, staged changes, commits and texts

`scripts/safety-check.sh [--base <ref>] [--only <groups>] [--text <file>]...` SHALL run the secret grep, the
private-address check, the email check and, when the local names file exists, the local names check on the branch diff
since the base (default `origin/main`), the staged diff, the commit messages and every `--text` file. `--only` limits
the run to the groups `diff`, `staged`, `commits` and `text`. It SHALL exit `1` when a count is not `0`.

#### Scenario: PR text checked

- **WHEN** `scripts/safety-check.sh --only text --text pr.md` runs on a file that holds a private network address
- **THEN** the output counts it under the text check and the exit status is `1`

#### Scenario: Staged diff before a commit

- **WHEN** a private network address is staged and `scripts/safety-check.sh --only staged` runs
- **THEN** the output has `fail private-staged 1` and the exit status is `1`

#### Scenario: Missing base

- **WHEN** a group that needs the base runs and the base ref does not exist
- **THEN** the script exits `1` with a message that names `--base`

### Requirement: Safety checks cover commit identities

In the `commits` group `scripts/safety-check.sh` SHALL also check the author emails of the commits since the base with
the commit author check of `AGENTS.md`, the committer emails with the committer check (which also allows GitHub's own
committer address), and author and committer names with the private-address check and, when the local names file
exists, the local names check.

#### Scenario: Personal address of a commit author counted

- **WHEN** a commit on a test repository has an author email at a domain that is neither noreply nor a persona address
  (built at run time) and `scripts/safety-check.sh --only commits` runs
- **THEN** the output has `fail author-email 1` without the address

#### Scenario: Commit made by GitHub

- **WHEN** a commit on a test repository has a noreply author and GitHub's committer address (built at run time) and
  `scripts/safety-check.sh --only commits` runs
- **THEN** the output has `ok author-email` and `ok committer-email`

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
