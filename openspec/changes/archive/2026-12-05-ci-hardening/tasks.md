# Tasks: ci-hardening

## 1. Console lint

- [x] 1.1 Add ESLint, `@eslint/js`, `typescript-eslint` and `eslint-plugin-react-hooks` as dev dependencies (lockfile
  updated with `npm install`, then `npm ci` reproduces it), `web/console/eslint.config.js` and the `lint` script (design
  D4); check: `npm ci && npm run lint` runs
- [x] 1.2 Fix the existing findings without changing behaviour or look; check: `npm run lint` exits `0`, `npx tsc
  --noEmit` and `npm test` pass, `npm run build` passes

## 2. Workflows

- [x] 2.1 Merge the jobs of `lint.yml`, `security.yml`, `govulncheck.yml` and `codeql.yml` into `ci.yml` under their
  current names, delete the four files, add the triggers and concurrency of design D2; check: `ls .github/workflows`
  shows `ci.yml` and `release.yml` only
- [x] 2.2 Set `permissions: {}` at workflow level and per-job permissions (D3), `persist-credentials: false` on every
  checkout, pin every action to a full SHA with a version comment; check: the "All actions pinned" and
  "Only GITHUB_TOKEN" commands of `specs/ci-pipeline/spec.md` print `0`
- [x] 2.3 Add `npm run lint` to `Frontend`; pin `golangci-lint` and `govulncheck`, remove `continue-on-error` (D8);
  check: both jobs fail on a scratch branch with a seeded lint error and pass without it
- [x] 2.4 Replace the gitleaks action with the digest-pinned gitleaks image (D7); check: the job passes on the branch
  and the artifact count of the spec prints `0`
- [x] 2.5 Add `Image Build And Scan` (D5) and an empty `.trivyignore` with a header comment; check: the job passes on
  the branch; a scratch commit that breaks the arm64 build makes it fail
- [x] 2.6 Add `Workflow Lint` with zizmor (D9, offline on `pull_request`, online on `push` and `schedule`); check: zizmor
  reports no finding of severity medium or higher, the trigger count of the spec prints `0`, and the first `push` run
  on `main` after the merge shows the online audits in the job log (checked by the `verifier`)
- [x] 2.7 Add `ci-ok` (D1); check: on the PR, `ci-ok` is green with all jobs green, and red on a scratch commit that
  fails `Frontend`

## 3. Release workflow

- [x] 3.1 Split `release.yml` into `image` and `release` jobs with the permissions of D10, remove the dispatch input, add
  the tag-ref check as the first step, SBOM, provenance, no build cache and cosign signing; check: the scenarios of
  requirement "Release only from a version tag" (branch ref fails, `v1.0.0;echo` fails, `v1.2.3` passes), "No build
  cache in the release" and zizmor pass
- [x] 3.2 Add the cosign verify command to the generated release notes and to `SECURITY.md`; check: markdownlint passes

## 4. Docs

- [x] 4.1 `.github/BRANCH_PROTECTION.md`: required check `ci-ok` only; `AGENTS.md`: workflow table (one `ci.yml` with its
  job names and `ci-ok`, `release.yml`), helper-script table without `scripts/cleanup.sh`; delete
  `.github/copilot-instructions.md` (D6); `CHANGELOG.md` line; check: markdownlint passes and
  `grep -c 'lint.yml\|security.yml\|govulncheck.yml\|codeql.yml' AGENTS.md .github/BRANCH_PROTECTION.md` prints `0` per
  file

## 5. Final checks

- [x] 5.1 Full PR run green on the reviewed head; secret grep and public text check print `0`;
  `openspec validate ci-hardening --strict` passes
  - Done 2026-12-05: PR #98 ci-ok green on the merged head c73464e.

## Handoff

- Owner merges this guardrail PR himself (never on a GO line).
- Right after the merge the owner sets the required status checks of `main` to `ci-ok` only (repository setting).
- After the next release tag, the owner (or the `verifier` on his request) runs the cosign verify and attestation
  commands of `specs/release-artifacts/spec.md` against the published image.
