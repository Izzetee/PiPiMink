# Proposal: ci-hardening

## Why

CI has gaps that matter for a public repository with an autonomous agent team: the console has no linter; the image is
built only at release time, so a broken Dockerfile or a vulnerable base image is found after the tag; branch protection
must list six separately named checks from five workflows; actions are pinned by major tag; `govulncheck` is installed
from `@latest` and runs with `continue-on-error`; `golangci-lint` runs `version: latest`; the gitleaks step uploads its
report as an artifact (public on a public repository); and `release.yml` expands `github.event.inputs.tag` inside a
`run:` script. Releases carry no SBOM, provenance or signature.

## What Changes

- **One PR workflow** `ci.yml` with the jobs `Quality And Tests`, `Frontend` (now with ESLint), `Markdown Lint`,
  `Go Lint`, `Go Vulnerability Check`, `Secret Scan`, `CodeQL Analysis`, `Workflow Lint` and `Image Build And Scan`, plus
  the aggregate job **`ci-ok`** that succeeds only when every other job succeeded. It runs on `pull_request`, on pushes
  to `main` and weekly. `lint.yml`, `security.yml`, `govulncheck.yml` and `codeql.yml` are deleted (named deletions);
  their jobs move into `ci.yml` unchanged in name.
- **ESLint** for `web/console` (flat config, `@eslint/js`, `typescript-eslint`, `eslint-plugin-react-hooks`),
  `npm run lint` with `--max-warnings 0`, existing findings fixed in this change.
- **Image Build And Scan**: builds the Dockerfile for `linux/amd64` and `linux/arm64` without pushing, scans the amd64
  image and the Dockerfile with Trivy (fails on fixable `HIGH`/`CRITICAL`; accepted findings in `.trivyignore` with a
  reason and an expiry date).
- **Secret Scan**: gitleaks from its container image pinned by digest, `--redact`, no artifact upload, full history.
- **Workflow Lint**: `zizmor` (pinned by digest) over `.github/workflows/` fails on template injection, unpinned
  actions, excessive permissions and dangerous triggers; on pushes to `main` and the weekly run it also runs its online
  audits (impostor commits, ref confusion, known-vulnerable actions) with the read-only `GITHUB_TOKEN`.
- **Least privilege and pins**: `permissions: {}` at workflow level, minimal per job; every action pinned to a full
  commit SHA; `persist-credentials: false` on every checkout; `govulncheck` and `golangci-lint` pinned and blocking.
- **Fork-PR safety**: only `pull_request` (never `pull_request_target` or `workflow_run`), no secret other than the
  read-only `GITHUB_TOKEN` reaches a PR job, no `${{ github.event.* }}` inside `run:`.
- **Release** (`release.yml`): two jobs (image: `packages: write`, `id-token: write`; GitHub Release: `contents: write`),
  BuildKit SBOM and `mode=max` provenance attestations, keyless cosign signature of the pushed index digest, no build
  cache. The release runs only on a tag ref: the `workflow_dispatch` tag input is removed (a manual re-run is
  dispatched on the tag itself), and the first step fails unless the ref is a tag matching `^v[0-9]+\.[0-9]+\.[0-9]+$`,
  so the signature identity is always `release.yml@refs/tags/v…`.
- Docs: `.github/BRANCH_PROTECTION.md` requires only `ci-ok`; `AGENTS.md` workflow table and helper-script table updated
  (stale `scripts/cleanup.sh` row removed); `.github/copilot-instructions.md` removed (design D6);
  `SECURITY.md` documents how to verify a release signature.

## Capabilities

### New Capabilities

- `ci-pipeline`: the checks every pull request must pass and how they protect against forks.
- `release-artifacts`: what a release publishes besides the image (SBOM, provenance, signature) and how to verify it.

### Modified Capabilities

None.

## Impact

- Files: `.github/workflows/*.yml`, `.github/BRANCH_PROTECTION.md`, `.github/copilot-instructions.md` (deleted, D6),
  `AGENTS.md`, `SECURITY.md`, `web/console/package.json`, `web/console/package-lock.json`,
  `web/console/eslint.config.js` (new), console source files with lint fixes, `.trivyignore` (new, may be empty),
  `CHANGELOG.md`.
- **Guardrail PR** (`.github/`, `AGENTS.md`): owner merge only.
- Database schema, HTTP API, environment variable names, `providers.json` fields: none. Docker image: content unchanged;
  releases gain attestations and a signature.
- Repository side (owner): switch the required status check to `ci-ok` (Handoff).

## Out of scope

- `eslint-plugin-jsx-a11y` (follow-up change; its fixes can alter markup and need the a11y reviewer).
- Dependency update automation (`renovate`).
- Integration tests against a PostgreSQL service in CI (backlog; `versioned-migrations` tests run locally first).
- Publishing the image on pull requests or from any branch other than a release tag.
