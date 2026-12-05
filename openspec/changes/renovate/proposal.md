# Proposal: renovate

## Why

Dependabot covers only Go modules and GitHub Actions: console npm packages and Docker base images get no update PRs,
digests are not maintained, and actions stay on major tags. The team's batch mode already sorts dependency PRs into
classes A, B and C (`.pi/agents/planner.md`); the update tool should produce PRs in exactly those classes so that class A
can merge on green checks and B and C reach the owner in reviewable groups.

## What Changes

- New `.github/renovate.json` (Renovate config, plain JSON so checks can read it with `jq`) for the managers `gomod`,
  `npm` (`web/console`), `dockerfile`, `docker-compose` and `github-actions`, plus custom managers for the tool pins
  inside workflow steps (Trivy, zizmor and gitleaks image digests, `govulncheck`, `golangci-lint`):
  - digests: Docker `FROM` and Compose images pinned and kept as `tag@digest`; GitHub Actions pinned to full commit SHAs
    with the version as a comment;
  - `gomod` runs `go mod tidy` after updates; npm updates the lockfile; monthly lock-file maintenance (class B, no
    automerge);
  - a minimum release age of 3 days for npm and Go modules before a PR is opened (security fixes exempt);
  - weekly schedule, Conventional Commit titles (`chore(deps): …`), a Dependency Dashboard issue;
  - **class A** (test and lint tooling that never reaches the console bundle or the binary, patch and minor: Vitest,
    Testing Library, jsdom, `@types/*`, ESLint packages, testify, sqlmock): grouped, label `deps:class-a`, automerge
    after the required checks pass (design D2);
  - **class B** (runtime dependencies patch and minor, the console build tools such as Vite, its React plugin,
    Tailwind and TypeScript, base-image digests, lock-file maintenance): grouped per ecosystem, label `deps:class-b`, no
    automerge, merged through batch mode (one GO);
  - **class C** (any major, the `go` line together with the `golang` builder image, the Node major, React, React
    Router, Vite, Tailwind majors, `lib/pq`, `go-oidc`, `oauth2`, `securecookie`): one PR each, label `deps:class-c`,
    created only after approval in the Dependency Dashboard, never automerged;
  - GitHub Actions and the workflow tool pins: label `deps:guardrail`, never automerged, owner merge (they edit
    `.github/`);
  - security fixes from GitHub advisories and OSV: label `security`, opened immediately, outside the schedule, no
    automerge.
- `.github/dependabot.yml` is deleted (named deletion); open Dependabot PRs are closed after Renovate's first run.
- `.github/BRANCH_PROTECTION.md` and the batch mode of `.pi/skills/run-iteration/SKILL.md` name Renovate instead of
  Dependabot (`@dependabot rebase` becomes the Renovate rebase checkbox).

## Capabilities

### New Capabilities

- `dependency-updates`: how dependency update PRs are created, classified, grouped and merged.

### Modified Capabilities

None.

## Impact

- Files: `.github/renovate.json` (new), `.github/dependabot.yml` (deleted), `.github/BRANCH_PROTECTION.md`,
  `.pi/skills/run-iteration/SKILL.md`, `CHANGELOG.md`.
- **Guardrail PR**: it touches `.github/` and `.pi/`, so only the owner merges it; never on a GO line or in a lead packet.
- Database schema, HTTP API, environment variable names, `providers.json` fields, Docker image: none.
- Repository side (owner): install the Renovate GitHub App for this repository, allow auto-merge, adjust the Dependabot
  security-update setting (Handoff).

## Out of scope

- The required aggregate check `ci-ok` (`ci-hardening`); until it exists, class A automerge waits for the checks that
  branch protection lists today.
- Pinning the existing workflow actions by SHA by hand (`ci-hardening` does it; Renovate keeps them current).
- Changing Node or Go versions (class C PRs, one change each).
