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
  (`.github/BRANCH_PROTECTION.md` unchanged)
