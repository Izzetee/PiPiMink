# Branch Protection Recommendations

Use these settings on your default branch (`main` or `master`) to align with this repository's CI guardrails.

## Required status checks

Require this one check to pass before merging:

- `ci-ok`

`ci-ok` is the aggregate job of `.github/workflows/ci.yml`. It succeeds only when every other job of the workflow
succeeded: `Quality And Tests`, `Frontend`, `Markdown Lint`, `Go Lint`, `Go Vulnerability Check`, `Secret Scan`,
`CodeQL Analysis`, `Workflow Lint` and `Image Build And Scan`. Do not list the single jobs: a new job is covered by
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
- **Dependabot alerts** — CVE notifications for vulnerable dependencies
- **Dependabot security updates** — auto-PRs to fix vulnerable dependencies
- **Secret scanning** — detects leaked credentials in commits
- **Push protection** — blocks pushes containing secrets before they enter the repo

## Why this maps correctly

The check name corresponds to the job `ci-ok` in `.github/workflows/ci.yml`, the only workflow that runs on pull
requests. `.github/workflows/release.yml` runs on version tags only.
