# ci-pipeline Specification

## Purpose

Defines the checks a pull request must pass before it can merge, the single aggregate status that branch protection
requires, and the rules that keep untrusted fork PRs from reaching secrets or write permissions.

## Requirements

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

### Requirement: Console lint

CI SHALL run ESLint over the console sources with zero warnings allowed.

#### Scenario: Lint passes on the main branch

- **WHEN** `cd web/console && npm ci && npm run lint` runs
- **THEN** it exits `0`

#### Scenario: A hook rule violation fails

- **WHEN** a pull request adds a React hook call inside a condition
- **THEN** the `Frontend` job fails

### Requirement: Image build and vulnerability scan

CI SHALL build the image for `linux/amd64` and `linux/arm64` on every pull request without pushing it, and SHALL fail
when the scan finds a `HIGH` or `CRITICAL` vulnerability with an available fix that is not listed in `.trivyignore`.

#### Scenario: Dockerfile breaks for one platform

- **WHEN** a pull request makes the `linux/arm64` build fail
- **THEN** `Image Build And Scan` fails

#### Scenario: Accepted finding needs a reason

- **WHEN** `grep -vcE '^(#|$)' .trivyignore` counts N entries
- **THEN** each entry is preceded by a comment line with a reason and an expiry date

### Requirement: Redacted secret scan

CI SHALL scan the full git history of a pull request for secrets with redacted output and SHALL NOT upload the scan
report as an artifact.

#### Scenario: No report artifact

- **WHEN** the `Secret Scan` job of a pull request finishes and
  `gh api repos/{owner}/{repo}/actions/runs/<run id>/artifacts --jq '[.artifacts[] | select(.name | test("gitleaks";
  "i"))] | length'` runs
- **THEN** it prints `0`

### Requirement: Pinned actions and least privilege

Every workflow SHALL pin each action to a full commit SHA, set `permissions: {}` at workflow level and grant each job only
the permissions it needs.

#### Scenario: All actions pinned

- **WHEN** `grep -hE '^\s*(-\s*)?uses:' .github/workflows/*.yml | grep -vcE '@[0-9a-f]{40}'` runs
- **THEN** it prints `0`

#### Scenario: Workflow lint clean

- **WHEN** `zizmor --offline --min-severity medium .github/workflows` runs with the pinned version
- **THEN** it reports no finding

#### Scenario: Online audits outside pull requests

- **WHEN** the `Workflow Lint` job runs on a push to `main` or on the weekly schedule
- **THEN** zizmor runs without `--offline` with a read-only token and reports no finding of severity medium or higher

### Requirement: Fork pull requests stay untrusted

Workflows SHALL NOT use the `pull_request_target` or `workflow_run` triggers, SHALL NOT expand `github.event` values
inside `run:` scripts, and SHALL NOT pass any secret other than `GITHUB_TOKEN` to a job that runs on `pull_request`.

#### Scenario: No dangerous trigger

- **WHEN** `grep -cE 'pull_request_target|workflow_run' .github/workflows/*.yml | awk -F: '{s+=$2} END {print s+0}'`
  runs
- **THEN** it prints `0`

#### Scenario: Only GITHUB_TOKEN

- **WHEN** `grep -ohE 'secrets\.[A-Za-z0-9_]+' .github/workflows/*.yml | grep -cv '^secrets\.GITHUB_TOKEN$'` runs
- **THEN** it prints `0`

#### Scenario: No event expansion in scripts

- **WHEN** zizmor's template-injection audit runs over `.github/workflows/`
- **THEN** it reports `0` findings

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
