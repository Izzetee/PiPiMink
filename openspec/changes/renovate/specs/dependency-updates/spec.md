# Spec Delta: dependency-updates

## Purpose

Defines how PiPiMink receives dependency updates: which tool opens the PRs, which ecosystems it covers, how updates are
classified into classes A, B and C, and which of them may merge without a person.

## ADDED Requirements

### Requirement: One update tool for all ecosystems

Dependency update PRs SHALL be opened by Renovate for Go modules, the console npm packages, Dockerfile and Compose
images and GitHub Actions; Dependabot version updates SHALL be disabled.

#### Scenario: Configuration valid

- **WHEN** `npx --yes --package renovate@<pinned version> -- renovate-config-validator --strict .github/renovate.json`
  runs
- **THEN** it exits `0`

#### Scenario: Dependabot version updates off

- **WHEN** `test -e .github/dependabot.yml; echo $?` runs
- **THEN** it prints `1`

### Requirement: Classified update PRs

Every Renovate update PR SHALL carry exactly one of the labels `deps:class-a`, `deps:class-b`, `deps:class-c`,
`deps:guardrail` or `security`, following the class rules of `.pi/agents/planner.md` (batch mode).

#### Scenario: Every open Renovate PR is classified

- **WHEN** `gh pr list --author app/renovate --state open --json labels --jq '[.[] | select([.labels[].name] |
  map(select(test("^(deps:class-[abc]|deps:guardrail|security)$"))) | length != 1)] | length'` runs
- **THEN** it prints `0`

### Requirement: Major and sensitive updates wait for approval

Class C updates SHALL be opened only after the owner approves them in the Dependency Dashboard issue.

#### Scenario: No unapproved class C PR

- **WHEN** the Dependency Dashboard lists a pending class C update that nobody approved
- **THEN** `gh pr list --label deps:class-c --state open --json number --jq length` does not count a PR for it

### Requirement: Automerge limited to class A

Only class A PRs SHALL request automatic merge, and only after all required status checks pass and the release is at
least 3 days old; class A SHALL be an allowlist of test and lint packages that never reach the console bundle or the
binary; class B (including lock-file maintenance), class C, `deps:guardrail` and `security` PRs SHALL NOT request
automatic merge.

#### Scenario: No automerge outside class A

- **WHEN** `gh pr list --author app/renovate --state open --json labels,autoMergeRequest --jq '[.[] |
  select(.autoMergeRequest != null) | select([.labels[].name] | index("deps:class-a") | not)] | length'` runs
- **THEN** it prints `0`

#### Scenario: No build tool in class A

- **WHEN** `jq '[.packageRules[] | select(.automerge == true) | (.matchPackageNames // [])[] |
  select(test("^(vite|@vitejs/|tailwindcss|@tailwindcss/|typescript$)"))] | length' .github/renovate.json` runs
- **THEN** it prints `0`

#### Scenario: Release age

- **WHEN** `jq -c '[.packageRules[] | select(.minimumReleaseAge == "3 days") | .matchManagers[]] | sort'
  .github/renovate.json` runs
- **THEN** it prints `["gomod","npm"]`

#### Scenario: Lock-file maintenance is class B

- **WHEN** `jq -c '[.lockFileMaintenance.automerge, .lockFileMaintenance.labels]' .github/renovate.json` runs
- **THEN** it prints `[false,["dependencies","deps:class-b"]]`

### Requirement: Pins stay pinned

Renovate SHALL keep Docker images in the form `tag@sha256:<digest>` and GitHub Actions as full 40-character commit SHAs
when it updates them, and SHALL track the tool pins inside workflow steps (container image digests, `govulncheck`,
`golangci-lint`) as `deps:guardrail` updates.

#### Scenario: Action update keeps the SHA form

- **WHEN** a Renovate PR updates a GitHub Action
- **THEN** every changed `uses:` line in its diff matches `@[0-9a-f]{40}`

#### Scenario: Workflow tool pins tracked

- **WHEN** `jq '[.customManagers[] | select(.managerFilePatterns // .fileMatch | tostring | test("workflows"))] | length'
  .github/renovate.json` runs
- **THEN** it prints `3`
