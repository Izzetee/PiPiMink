# Design: ci-hardening

## Context

See proposal.md. Workflows today: `ci.yml` (`Quality And Tests`, `Frontend`, `Markdown Lint`), `lint.yml` (`Go Lint`,
`golangci-lint-action` with `version: latest`), `security.yml` (`Secret Scan`, `gitleaks-action` with
`GITLEAKS_ENABLE_UPLOAD_ARTIFACT: true`), `govulncheck.yml` (`go install …@latest`, `continue-on-error: true`),
`codeql.yml` (Go only), `release.yml` (tag or `workflow_dispatch`, QEMU plus buildx, push to GHCR, release notes from
`CHANGELOG.md`). All actions use major tags. Top-level permissions are `contents: read` (release: `contents: write`,
`packages: write`). The console has `tsc` and Vitest but no linter. `container-hardening` (earlier in the roadmap) makes
the Dockerfile cross-compile, so a two-platform PR build no longer runs Go under QEMU.

## Goals / Non-Goals

**Goals:** one required check; every check blocking and pinned; image problems found on the PR; release provenance;
fork PRs cannot reach write tokens or secrets.

**Non-Goals:** new test suites, CI database services, dependency automation, publishing images outside a tag.

## Decisions

- **D1 One workflow, aggregate job** (decided). A job can only `needs:` jobs of its own workflow, so the PR jobs move
  into `ci.yml`; the job names stay, so history and docs keep their meaning. `ci-ok` uses `needs: [all jobs]`,
  `if: always()`, and fails unless every `needs.<job>.result` is `success` (read from `toJSON(needs)` through an `env:`
  variable, not inline). Reusable workflows were the alternative; they add files and indirection for no gain here.
- **D2 Triggers** (decided). `pull_request`, `push` to `main`, `schedule` weekly (CodeQL, govulncheck and Trivy find new
  issues without a code change), `concurrency` per ref with cancel-in-progress for PRs. The `master` branch triggers go
  (the repository has no `master`).
- **D3 Permissions** (decided). Workflow: `permissions: {}`. Jobs: `contents: read`; `CodeQL Analysis` adds
  `security-events: write` and `actions: read`; nothing else writes. Every `actions/checkout` sets
  `persist-credentials: false`.
- **D4 ESLint** (decided). Flat config with `@eslint/js` recommended, `typescript-eslint` recommended (type-aware rules
  off for speed), `eslint-plugin-react-hooks` recommended; script `"lint": "eslint . --max-warnings 0"`; the `Frontend`
  job runs it after `npm ci`. Findings in existing code are fixed here; if more than about 50 need manual work, the
  rules stay but the fixes split into a preparatory PR and this change waits for it.
- **D5 Image Build And Scan** (decided). `docker/setup-buildx-action` and `docker/build-push-action` (SHA-pinned) build
  `linux/amd64,linux/arm64` with `push: false` and GitHub Actions cache, then a second build loads `linux/amd64` as
  `pipimink:ci` (cache hit). Trivy runs from its official image pinned by digest
  (`docker run --rm -v "$PWD":/src:ro aquasec/trivy@sha256:…`) on an image tarball (`docker save`) and on the Dockerfile
  (`trivy config`), `--severity HIGH,CRITICAL --ignore-unfixed --exit-code 1`. Running the image avoids a third-party
  action with a mutable tag; Renovate maintains the digest. QEMU is still set up for the arm64 `RUN` steps of the final
  stage (none in a distroless stage, so the cost is small).
- **D6 Remove `.github/copilot-instructions.md`** (owner decision, recommended: remove). It is a second, older copy of
  `AGENTS.md` (which Copilot reads as well) and already disagrees with it. Alternatives: keep; replace with a one-line
  pointer to `AGENTS.md`.
- **D7 gitleaks binary** (decided). Download a pinned release, verify its SHA-256 against a value in the workflow, run
  `gitleaks git --no-banner --redact --exit-code 1` on the full history (`fetch-depth: 0`). This keeps the existing
  `.gitleaks.toml`, removes the artifact upload, and matches the command in `AGENTS.md`.
- **D8 Pinned and blocking Go checks** (decided). `govulncheck` via `go run golang.org/x/vuln/cmd/govulncheck@vX.Y.Z`
  without `continue-on-error`; `golangci-lint-action` with a fixed `version:`. A vulnerability in a called function now
  blocks merges; that is the intent.
- **D9 zizmor** (decided). `Workflow Lint` runs zizmor from its container image pinned by digest with `--offline` and
  `--min-severity medium`. It enforces SHA pins, template-injection freedom, permissions and trigger rules
  mechanically, so a later workflow edit cannot silently weaken them.
- **D10 Release** (decided). Job `image` (`packages: write`, `id-token: write`, `contents: read`): first step validates the
  tag (from `github.ref_name` or the dispatch input, both passed via `env:`) against `^v[0-9]+\.[0-9]+\.[0-9]+$`, then
  QEMU, buildx, login with `GITHUB_TOKEN`, `build-push-action` with `sbom: true` and `provenance: mode=max`, then
  `sigstore/cosign-installer` and `cosign sign --yes ghcr.io/…@<index digest>` (keyless, OIDC). Job `release`
  (`contents: write`, `needs: image`) writes the notes and creates the GitHub Release, adding the cosign verify command
  to the notes. `workflow_dispatch` stays for the owner's re-runs.

## Risks / Trade-offs

- [Required check rename locks merges] → the owner switches branch protection to `ci-ok` right after merging (Handoff);
  until then the old job names still exist inside `ci.yml` and keep reporting.
- [Trivy fails on base-image CVEs without a fix] → `--ignore-unfixed`; a fixable one is fixed by a digest bump
  (Renovate) or recorded in `.trivyignore` with an expiry.
- [Longer PR runs] → caches; jobs run in parallel; arm64 Go compiles natively thanks to `container-hardening`.
- [govulncheck now blocks] → intended; a finding in an unused symbol does not block (govulncheck reports call-reachable
  vulnerabilities only).
- [The gitleaks action had features we drop] → only the artifact upload and the PR comment, both unwanted on a public
  repository.

## Migration Plan

Owner merges; owner changes the required check to `ci-ok`; the next PR shows the new jobs. Rollback: revert the PR and
restore the required check list.

## PR text

Title: `ci: single ci-ok gate, console ESLint, image scan, pinned actions, signed releases`

Body:

```markdown
## Description

OpenSpec change `ci-hardening`: all PR checks run in ci.yml behind one aggregate status `ci-ok`; the console gets
ESLint; every PR builds the image for amd64 and arm64 and scans it with Trivy; gitleaks runs redacted without an
artifact; zizmor lints the workflows; every action is pinned by SHA with least-privilege permissions; govulncheck and
golangci-lint are pinned and blocking. Releases get SBOM and provenance attestations and a keyless cosign signature;
the manual release input is validated and no longer expanded inside a script.

Guardrail PR (`.github/`, `AGENTS.md`): owner merge only. After merging, set the required status check to `ci-ok`.

## Type of Change

- [x] CI / tooling

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: unchanged content; releases are signed and carry SBOM and provenance

## How Was This Tested?

npm run lint, zizmor, the pin and trigger counts (0), a PR run with a deliberately failing job turning ci-ok red, the
release tag-validation step run locally with valid and invalid input.
```
