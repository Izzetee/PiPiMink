# Branch Protection Recommendations

Use these settings on your default branch (`main` or `master`) to align with this repository's CI guardrails.

## Required status checks

Require this one check to pass before merging:

- `ci-ok`

`ci-ok` is the aggregate job of `.github/workflows/ci.yml`. It succeeds only when every other job of the workflow
succeeded: `Quality And Tests`, `Frontend`, `Markdown Lint`, `Go Lint`, `Go Vulnerability Check`, `Secret Scan`,
`CodeQL Analysis`, `Workflow Lint`, `Image Build And Scan` and `Public Text Check`. Do not list the single jobs: a new job is covered by
`ci-ok` without a settings change.

## Pull request protections

Recommended settings:

- Require a pull request before merging
- Require approvals: at least 1
- Dismiss stale pull request approvals when new commits are pushed
- Require conversation resolution before merging
- Require branches to be up to date before merging

## Merge strategy

- Enable **Squash merging** only (disable merge commits and rebase merging)
- Enable **Automatically delete head branches** after merge

## Additional protections

Recommended settings:

- Restrict who can push to matching branches
- Do not allow force pushes
- Do not allow deletions

## Code security settings

Enable under Settings > Code security and analysis:

- **Dependency graph** (default on for public repos)
- **Dependabot alerts** — CVE notifications for vulnerable dependencies (kept as a second signal)
- **Dependabot security updates** — off; Renovate opens the security fix PRs (see below)
- **Secret scanning** — detects leaked credentials in commits
- **Push protection** — blocks pushes containing secrets before they enter the repo

## Dependency updates

Renovate (the hosted Renovate GitHub App, installed for this repository only) opens all dependency update PRs for Go
modules, console npm packages, Dockerfile and Compose images, GitHub Actions and the tool pins inside workflow steps.
Its configuration is `.github/renovate.json`; Dependabot version updates are off.

- Enable **Allow auto-merge** in the repository settings: only class A PRs (`deps:class-a`, an allowlist of test and
  lint tooling, patch and minor) request it, and GitHub merges them only when every required check above has passed
  (the aggregate check `ci-ok`) and the required approval is given.
- `deps:class-b` PRs go through batch mode, `deps:class-c` PRs are created only after approval in the Dependency
  Dashboard issue, `deps:guardrail` PRs (GitHub Actions and workflow tool pins) and `security` PRs are never
  automerged.

## Why this maps correctly

The check name corresponds to the job `ci-ok` in `.github/workflows/ci.yml`, the only workflow that runs on pull
requests. `.github/workflows/release.yml` runs on version tags only.
