# Design: renovate

## Context

See proposal.md. Today `.github/dependabot.yml` updates `gomod` and `github-actions` weekly; console npm packages and
Docker images are not covered; workflow actions use major tags (`@v7`). The batch mode of the team
(`.pi/skills/run-iteration/SKILL.md`, `.pi/agents/planner.md`) defines classes A, B and C and asks for one GO per batch;
GitHub Actions updates are owner merges because they edit `.github/`. Branch protection lists six required checks
(`.github/BRANCH_PROTECTION.md`); `ci-hardening` replaces them with one aggregate check `ci-ok`.

## Goals / Non-Goals

**Goals:** every ecosystem covered; PRs arrive pre-classified; only class A merges without a person; digests and SHAs
maintained.

**Non-Goals:** a self-hosted Renovate runner; changing the team's batch rules; updating anything in this change itself.

## Decisions

- **D1 Runner: the hosted Renovate GitHub App** (owner decision, recommended). No token or Actions secret in this
  repository, no workflow to maintain. Alternatives: a self-hosted Renovate workflow (needs a fine-grained token stored as
  an Actions secret, i.e. a new secret and more attack surface); stay on Dependabot and add npm, Docker and SHA pinning
  there (no Dependency Dashboard approvals and weaker grouping).
- **D2 Automerge class A** (owner decision, recommended: yes). `automerge: true` with `platformAutomerge: true` uses
  GitHub's native auto-merge, so the merge happens only when branch protection is satisfied; if branch protection
  requires an approving review, the owner's approval is the trigger. The owner approves this policy by merging this
  guardrail PR. Alternative: no automerge, everything through batch mode.
- **D3 Config at `.github/renovate.json5`** (decided). Keeping it under `.github/` makes every change to the merge policy a
  guardrail change (owner merge only).
- **D4 Classes as `packageRules`** (decided), evaluated in order, later rules win:
  1. base: `extends: ["config:recommended", "helpers:pinGitHubActionDigests", "docker:pinDigests",
     ":semanticCommits"]`, `schedule: ["before 6am on monday"]`, `timezone: "Etc/UTC"`, `labels: ["dependencies"]`,
     `postUpdateOptions: ["gomodTidy"]`, `lockFileMaintenance` monthly, `dependencyDashboard: true`;
  2. class B default for everything non-major: label `deps:class-b`, group per manager (`go modules`, `console runtime`,
     `docker digests`);
  3. class A: npm `devDependencies` and the Go test-only modules (`github.com/stretchr/testify`,
     `github.com/DATA-DOG/go-sqlmock`), `minor`/`patch`: label `deps:class-a`, group `dev dependencies`,
     `automerge: true`;
  4. class C: `matchUpdateTypes: ["major"]`, plus by name any update of `lib/pq`, `go-oidc`, `golang.org/x/oauth2`,
     `gorilla/securecookie`, plus the `go` directive and the `golang` image in one group `go toolchain`, plus the `node`
     image and `node-version`: label `deps:class-c`, `dependencyDashboardApproval: true`, no grouping across packages;
  5. `matchManagers: ["github-actions"]`: label `deps:guardrail`, group `github-actions`, `automerge: false`;
  6. `vulnerabilityAlerts` and `osvVulnerabilityAlerts: true`: label `security`, `schedule: ["at any time"]`,
     `automerge: false`.
  Labels are replaced, not added, per rule (`labels` overrides), so each PR has exactly one class label plus
  `dependencies`.
- **D5 Dependabot security update PRs off, alerts on** (owner decision, recommended). Renovate opens the fix PRs; the
  Dependabot alerts stay as a second signal in the Security tab. Keeping both doubles the PRs.
- **D6 Batch mode text** (decided). The skill keeps its classes; only the tool name and the rebase instruction change
  (Renovate's "rebase/retry" checkbox in the PR body instead of `@dependabot rebase`).

## Risks / Trade-offs

- [Automerge of a broken dev dependency] → class A covers only dev and test packages, and auto-merge waits for every
  required check (`ci-ok` after `ci-hardening`).
- [The hosted app gets write access to the repository] → that is the price of D1; it cannot bypass branch protection,
  and guardrail paths need the owner's merge anyway.
- [Renovate's `go` directive handling differs from the plan] → the first Dependency Dashboard is checked against D4
  (task 2.2); the config is adjusted in a follow-up guardrail PR if needed.
- [Many PRs at first run] → `prConcurrentLimit: 5`, `prHourlyLimit: 2`; the Dependency Dashboard shows the rest.

## Migration Plan

Merge (owner), install the app (owner), let Renovate run once, compare the Dashboard with D4, then close the remaining
Dependabot PRs. Rollback: revert the PR (restores `dependabot.yml`) and uninstall the app.

## PR text

Title: `chore(deps): replace Dependabot with Renovate (classes A/B/C)`

Body:

```markdown
## Description

OpenSpec change `renovate`: Renovate covers Go modules, console npm packages, Docker and Compose images and GitHub
Actions, pins digests and action SHAs and labels every PR with its batch class. Class A (dev/test patch and minor)
automerges after the required checks; class B goes through batch mode; class C waits for Dependency Dashboard approval;
GitHub Actions updates stay owner merges. `.github/dependabot.yml` is removed.

Guardrail PR (`.github/`, `.pi/`): owner merge only.

## Type of Change

- [x] CI / tooling
- [x] Dependency update

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

renovate-config-validator --strict on .github/renovate.json5; markdownlint.
```
