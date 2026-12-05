# Tasks: ci-hardening

## 1. Console lint

- [ ] 1.1 Add ESLint, `@eslint/js`, `typescript-eslint` and `eslint-plugin-react-hooks` as dev dependencies (lockfile
  updated with `npm install`, then `npm ci` reproduces it), `web/console/eslint.config.js` and the `lint` script (design
  D4); check: `npm ci && npm run lint` runs
- [ ] 1.2 Fix the existing findings without changing behaviour or look; check: `npm run lint` exits `0`, `npx tsc
  --noEmit` and `npm test` pass, `npm run build` passes

## 2. Workflows

- [ ] 2.1 Merge the jobs of `lint.yml`, `security.yml`, `govulncheck.yml` and `codeql.yml` into `ci.yml` under their
  current names, delete the four files, add the triggers and concurrency of design D2; check: `ls .github/workflows`
  shows `ci.yml` and `release.yml` only
- [ ] 2.2 Set `permissions: {}` at workflow level and per-job permissions (D3), `persist-credentials: false` on every
  checkout, pin every action to a full SHA with a version comment; check: the "All actions pinned" command of
  `specs/ci-pipeline/spec.md` prints `0`
- [ ] 2.3 Add `npm run lint` to `Frontend`; pin `golangci-lint` and `govulncheck`, remove `continue-on-error` (D8);
  check: both jobs fail on a scratch branch with a seeded lint error and pass without it
- [ ] 2.4 Replace the gitleaks action with the pinned, checksum-verified binary (D7); check: the job passes on the
  branch and the artifact count of the spec prints `0`
- [ ] 2.5 Add `Image Build And Scan` (D5) and an empty `.trivyignore` with a header comment; check: the job passes on
  the branch; a scratch commit that breaks the arm64 build makes it fail
- [ ] 2.6 Add `Workflow Lint` with zizmor (D9); check: zizmor reports no finding of severity medium or higher, and the
  trigger count of the spec prints `0`
- [ ] 2.7 Add `ci-ok` (D1); check: on the PR, `ci-ok` is green with all jobs green, and red on a scratch commit that
  fails `Frontend`

## 3. Release workflow

- [ ] 3.1 Split `release.yml` into `image` and `release` jobs with the permissions of D10, add tag validation as the
  first step (input via `env:`), SBOM, provenance and cosign signing; check: the extracted-script scenarios of
  `specs/release-artifacts/spec.md` (`v1.0.0;echo` fails, `v1.2.3` passes) and zizmor pass
- [ ] 3.2 Add the cosign verify command to the generated release notes and to `SECURITY.md`; check: markdownlint passes

## 4. Docs

- [ ] 4.1 `.github/BRANCH_PROTECTION.md`: required check `ci-ok` only; `AGENTS.md`: workflow table (one `ci.yml` with its
  job names and `ci-ok`, `release.yml`), helper-script table without `scripts/cleanup.sh`; delete
  `.github/copilot-instructions.md` if D6 is approved; `CHANGELOG.md` line; check: markdownlint passes and
  `grep -c 'lint.yml\|security.yml\|govulncheck.yml\|codeql.yml' AGENTS.md .github/BRANCH_PROTECTION.md` prints `0` per
  file

## 5. Final checks

- [ ] 5.1 Full PR run green on the reviewed head; secret grep and public text check print `0`;
  `openspec validate ci-hardening --strict` passes

## Handoff

- Owner merges this guardrail PR himself (never on a GO line).
- Right after the merge the owner sets the required status checks of `main` to `ci-ok` only (repository setting).
- After the next release tag, the owner (or the `verifier` on his request) runs the cosign verify and attestation
  commands of `specs/release-artifacts/spec.md` against the published image.
