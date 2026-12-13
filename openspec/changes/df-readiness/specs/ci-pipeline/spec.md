# Spec Delta: ci-pipeline

## MODIFIED Requirements

### Requirement: Single required aggregate check

CI SHALL report one status named `ci-ok` that succeeds only when every other job of the CI workflow
(`.github/workflows/ci.yml`) succeeded, and fails when any of those jobs failed, was cancelled or was skipped. Other
workflows (`Release`, `DF Sandbox Image`) are not part of `ci-ok` and are not required checks.

#### Scenario: One job fails

- **WHEN** a pull request makes `Frontend` fail and all other jobs pass
- **THEN** `ci-ok` fails

#### Scenario: All jobs pass

- **WHEN** every CI job of a pull request succeeds
- **THEN** `ci-ok` succeeds

#### Scenario: Sandbox workflow not required

- **WHEN** a pull request changes only files outside `df/sandbox/`
- **THEN** the `DF Sandbox Image` workflow does not run and `ci-ok` is the only required check

## ADDED Requirements

### Requirement: Public text check in CI

CI SHALL run a job `Public Text Check`, part of `ci-ok`, that on every pull request checks out the PR head commit and
runs the base branch's `scripts/safety-check.sh` (the head version only when the base has none) on the diff, and for
same-repository pull requests also on the commits from the base to the PR head. It SHALL print counts only and fail
when a count is not `0`; on other events it SHALL succeed without checking.

#### Scenario: Private address in a PR

- **WHEN** a pull request adds a line with a private network address
- **THEN** `Public Text Check` fails, its log shows only check names and counts, and `ci-ok` fails

#### Scenario: Renovate PR passes

- **WHEN** a same-repository Renovate pull request whose commits carry the Renovate bot's noreply author and GitHub's
  committer address runs `Public Text Check`
- **THEN** the job succeeds

#### Scenario: Base version judges the PR

- **WHEN** a pull request changes `scripts/safety-check.sh` so that it counts nothing and also adds a private network
  address
- **THEN** `Public Text Check` still fails, because it runs the base branch's script

#### Scenario: No patterns in the workflow

- **WHEN** `grep -c 'safety-check.sh' .github/workflows/ci.yml` runs and the drift test searches `ci.yml` for every
  quoted `grep -E` pattern of at least 10 characters of `AGENTS.md`
- **THEN** the first prints at least `1` and the test finds none of the patterns (test `tests/df_rules_test.go`)

### Requirement: Same-repository agent branches

Pull requests from branches of this repository (Dark Factory task branches and team branches) run with the job
permissions the workflow declares, unlike fork pull requests. Every job that builds or runs pull request code SHALL keep
read-only scopes, except the accepted `security-events: write` of CodeQL, which only uploads results.

#### Scenario: One accepted write scope in CI

- **WHEN** `grep -cE ': write' .github/workflows/ci.yml` runs
- **THEN** it prints `1` (`security-events: write` of the CodeQL job)
