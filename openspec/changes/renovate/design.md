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

- **D1 Runner: the hosted Renovate GitHub App** (owner decision Q4; decided-provisional: the recommended default, the
  owner confirms at the plan gate). No token or Actions secret in this repository, no workflow to maintain.
  Alternatives: a self-hosted Renovate workflow (needs a fine-grained token stored as an Actions secret, i.e. a new
  secret and more attack surface); stay on Dependabot and add npm, Docker and SHA pinning there (no Dependency Dashboard
  approvals and weaker grouping).
- **D2 Automerge class A: yes** (owner decision Q5; decided-provisional: the recommended default, the owner confirms at
  the plan gate). `automerge: true` with `platformAutomerge: true` uses GitHub's native auto-merge, so the merge happens only when branch protection is satisfied; if branch protection
  requires an approving review, the owner's approval is the trigger. The owner approves this policy by merging this
  guardrail PR. Alternative: no automerge, everything through batch mode.
- **D3 Config at `.github/renovate.json`** (decided). Keeping it under `.github/` makes every change to the merge policy a
  guardrail change (owner merge only). Plain JSON instead of JSON5 so the spec checks read it with `jq`; each package
  rule carries a `description` instead of comments.
- **D4 Classes as `packageRules`** (decided), evaluated in order, later rules win:
  1. base: `extends: ["config:recommended", "helpers:pinGitHubActionDigests", "docker:pinDigests",
     ":semanticCommits"]`, `schedule: ["before 6am on monday"]`, `timezone: "Etc/UTC"`, `labels: ["dependencies"]`,
     `postUpdateOptions: ["gomodTidy"]`, `lockFileMaintenance` monthly, `dependencyDashboard: true`;
     `internalChecksFilter: "strict"` plus a package rule `matchManagers: ["npm", "gomod"]`,
     `minimumReleaseAge: "3 days"`, so a freshly published (possibly compromised) release is not even proposed for 3
     days; `lockFileMaintenance` gets
     label `deps:class-b` and `automerge: false` explicitly, because it updates transitive runtime packages;
  2. class B default for everything non-major: label `deps:class-b`, group per manager (`go modules`, `console
     packages`, `docker digests`); this includes the console build tools in `devDependencies` (`vite`,
     `@vitejs/plugin-react`, `tailwindcss`, `@tailwindcss/vite`, `typescript`), because their output is the bundle
     embedded in the binary and the image;
  3. class A: an explicit allowlist, never "all devDependencies": `vitest`, `@vitest/*`, `@testing-library/*`, `jsdom`,
     `@types/*`, `eslint`, `@eslint/*`, `typescript-eslint`, `eslint-plugin-*`, `globals`, and the Go test-only modules
     `github.com/stretchr/testify` and `github.com/DATA-DOG/go-sqlmock`; `minor`/`patch` only: label `deps:class-a`,
     group `test and lint tooling`, `automerge: true`. These run only in tests and CI (read-only token, no secret) and
     never reach `web/console/dist` or the binary (S1);
  4. class C: `matchUpdateTypes: ["major"]`, plus by name any update of `lib/pq`, `go-oidc`, `golang.org/x/oauth2`,
     `gorilla/securecookie`, plus the `go` directive and the `golang` image in one group `go toolchain`, plus the `node`
     image and `node-version`: label `deps:class-c`, `dependencyDashboardApproval: true`, no grouping across packages;
  5. `matchManagers: ["github-actions", "custom.regex"]`: label `deps:guardrail`, group `github-actions`,
     `automerge: false`;
  6. `vulnerabilityAlerts` and `osvVulnerabilityAlerts: true`: label `security`, `schedule: ["at any time"]`,
     `minimumReleaseAge: null` (a fix must not wait), `automerge: false`.
  Labels are replaced, not added, per rule (`labels` overrides), so each PR has exactly one class label plus
  `dependencies`.
- **D5 Dependabot security update PRs off, alerts on** (owner decision Q6; decided-provisional: the recommended default,
  the owner confirms at the plan gate). Renovate opens the fix PRs; the Dependabot alerts stay as a second signal in the Security tab. Keeping both doubles the PRs.
- **D6 Batch mode text** (decided). The skill keeps its classes; only the tool name and the rebase instruction change
  (Renovate's "rebase/retry" checkbox in the PR body instead of `@dependabot rebase`).
- **D7 Custom managers for workflow tool pins** (decided). The default managers do not see pins inside `run:` steps or
  action inputs that `ci-hardening` adds. `customManagers` of type `regex` over `.github/workflows/*.yml`: (a) container
  images written as `<image>:<tag>@sha256:<digest>` (Trivy, zizmor, gitleaks; datasource `docker`); (b)
  `golang.org/x/vuln/cmd/govulncheck@v<version>` (datasource `go`, package `golang.org/x/vuln`); (c) the
  `golangci-lint-action` input `version: v<version>` (datasource `github-releases`, `golangci/golangci-lint`). All three
  fall under rule 5 (`deps:guardrail`, no automerge), so the security tools cannot go stale and cannot change without
  the owner (S10).

## Risks / Trade-offs

- [Automerge of a broken or compromised package] → class A is an allowlist of test and lint tooling that never ships,
  the release must be 3 days old, and auto-merge waits for every required check (`ci-ok` after `ci-hardening`).
- [A new console dependency lands in `devDependencies` but ships] → it is class B by default; only the allowlist
  automerges.
- [Do Renovate's vulnerability rules override the package rules as planned] → not verified against the hosted app;
  task 2.2 checks the first Dependency Dashboard and the "No automerge outside class A" count.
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
Actions, pins digests, action SHAs and the workflow tool pins, and labels every PR with its batch class. Class A (an
allowlist of test and lint tooling, patch and minor, releases at least 3 days old) automerges after the required checks; class B goes through batch mode; class C waits for Dependency Dashboard approval;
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

renovate-config-validator --strict on .github/renovate.json; the jq checks of the spec; markdownlint.
```

## Review round 1

| Finding | Resolution |
| --- | --- |
| S1 class A automerges console build tools, no release age | fixed: D4 rules 1-3 (allowlist, `minimumReleaseAge`), requirement "Automerge limited to class A" |
| S10 workflow tool pins invisible to Renovate | fixed: D7 custom managers, requirement "Pins stay pinned" |
| S18 lock-file maintenance without a class | fixed: D4 rule 1 (`deps:class-b`, no automerge) |
