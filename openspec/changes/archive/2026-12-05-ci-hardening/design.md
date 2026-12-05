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
  `ci-ok` runs no tool and needs no token beyond reading `needs`.
- **D2 Triggers** (decided). `pull_request`, `push` to `main`, `schedule` weekly (CodeQL, govulncheck and Trivy find new
  issues without a code change), `concurrency` per ref with cancel-in-progress for PRs. The `master` branch triggers go
  (the repository has no `master`).
- **D3 Permissions** (decided). Workflow: `permissions: {}`. Jobs: `contents: read`; `CodeQL Analysis` adds
  `security-events: write` and `actions: read`; nothing else writes. Every `actions/checkout` sets
  `persist-credentials: false`.
- **D4 ESLint** (decided). Flat config with `@eslint/js` recommended, `typescript-eslint` recommended (type-aware rules
  off for speed), `eslint-plugin-react-hooks` recommended; script `"lint": "eslint . --max-warnings 0"`; the `Frontend`
  job runs it after `npm ci`. Findings in existing code are fixed here; if more than about 50 need manual work, the
  rules stay but the fixes split into a preparatory PR and this change waits for it. The `recommended` preset flags
  16 places: 6 are fixed (`static-components`, `immutability`), the 10 `set-state-in-effect` findings are mount-time
  data loaders. **Backlog**: `react-hooks/set-state-in-effect` is off in `eslint.config.js` until those loaders move to
  a data layer (follow-up change).
- **D5 Image Build And Scan** (decided). `docker/setup-buildx-action` and `docker/build-push-action` (SHA-pinned) build
  `linux/amd64,linux/arm64` with `push: false` and GitHub Actions cache, then a second build loads `linux/amd64` as
  `pipimink:ci` (cache hit). Trivy runs from its official image pinned by digest
  (`docker run --rm -v "$PWD":/src:ro aquasec/trivy@sha256:…`) on an image tarball (`docker save`) and on the Dockerfile
  (`trivy config`), `--severity HIGH,CRITICAL --ignore-unfixed --exit-code 1`. Running the image avoids a third-party
  action with a mutable tag; Renovate maintains the digest through a custom manager (`renovate` change, D7 there). No QEMU (S21): the Dockerfile
  cross-compiles on the build platform and its final stage has no `RUN`; setup-buildx pins the BuildKit image with
  `driver-opts: image=moby/buildkit:<version>@sha256:<digest>`.
- **D6 Remove `.github/copilot-instructions.md`** (owner decision Q7; decided 2026-12-05). It is a second, older copy of
  `AGENTS.md` (which Copilot reads as well) and already disagrees with it. Alternatives: keep; replace with a one-line
  pointer to `AGENTS.md`.
- **D7 gitleaks container image** (decided). Run the official gitleaks image pinned by digest (the same pattern as Trivy
  and zizmor) with the checkout mounted read-only: `gitleaks git --no-banner --redact --exit-code 1` on the full history
  (`fetch-depth: 0`). This keeps the existing `.gitleaks.toml`, removes the artifact upload, matches the command in
  `AGENTS.md`, and gives Renovate one digest to maintain instead of a version plus a hand-copied checksum (S10). If
  git's ownership check refuses the mounted repository, the container runs with the runner's UID
  (`--user "$(id -u):$(id -g)"`).
- **D8 Pinned and blocking Go checks** (decided). `govulncheck` via `go run golang.org/x/vuln/cmd/govulncheck@vX.Y.Z`
  without `continue-on-error`; `golangci-lint-action` with a fixed `version:`. A vulnerability in a called function now
  blocks merges; that is the intent. Both version strings are kept current by the Renovate custom managers of the
  `renovate` change, labelled `deps:guardrail`.
- **D9 zizmor** (decided). `Workflow Lint` runs zizmor from its container image pinned by digest with
  `--min-severity medium`. It enforces SHA pins, template-injection freedom, permissions and trigger rules
  mechanically, so a later workflow edit cannot silently weaken them. On `pull_request` it runs `--offline` (no token
  handed to a tool on fork-PR runs); on `push` to `main` and `schedule` it runs online with `GH_TOKEN` set from the
  job's read-only `GITHUB_TOKEN` (`contents: read`), which adds the audits that need the GitHub API (impostor commits:
  a pinned SHA that is not in the upstream repository; ref confusion; known-vulnerable actions). The event selects the
  flag through an `env:` variable, never through an expression inside `run:`.
- **D10 Release** (decided). Job `image` (`packages: write`, `id-token: write`, `contents: read`): the first step fails
  unless `GITHUB_REF_TYPE` is `tag` and `GITHUB_REF_NAME` matches `^v[0-9]+\.[0-9]+\.[0-9]+$` (both read from the
  runner's environment, no expression in `run:`), then buildx (BuildKit pinned by digest, no QEMU; S21), login with `GITHUB_TOKEN`, `build-push-action` with
  `sbom: true`, `provenance: mode=max` and no `cache-from`/`cache-to` (a release never reads the Actions cache that PR
  runs write, so a poisoned cache entry cannot reach a release; S19), then `sigstore/cosign-installer` and
  `cosign sign --yes ghcr.io/…@<index digest>` (keyless, OIDC). Job `release` (`contents: write`, `needs: image`) writes
  the notes and creates the GitHub Release, adding the cosign verify command to the notes. `workflow_dispatch` stays
  without inputs: the owner re-runs a release by dispatching on the tag (the "Use workflow from" ref), so the build, the
  checkout and the certificate identity all come from that tag (`release.yml@refs/tags/v…`), which the documented
  verify command expects. A dispatch on a branch fails in the first step.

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
- [Online zizmor audits hit the API rate limit] → they run only on `push` to `main` and weekly, not per PR.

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
releases run only from a v*.*.* tag ref (the dispatch input is gone) and never read the build cache.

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

npm run lint, zizmor, the pin, trigger and secret counts (0), a PR run with a deliberately failing job turning ci-ok
red, the release ref-validation step run locally with a branch ref, a malformed tag and a valid tag.
```

## Review round 1

| Finding | Resolution |
| --- | --- |
| R6 / S8 dispatch can sign outside the tag identity | fixed: dispatch input removed, tag-ref check (D10, task 3.1, requirement "Release only from a version tag") |
| S9 zizmor offline only | fixed: online on `push` and `schedule` (D9, task 2.6) |
| S10 tool pins invisible to Renovate | fixed: gitleaks as a digest-pinned image (D7); custom managers in `renovate` (D7 there) |
| S11 "no secret other than `GITHUB_TOKEN`" unchecked | fixed: scenario "Only GITHUB_TOKEN", task 2.2 |
| S19 release may read the Actions cache | fixed: D10, scenario "No build cache in the release" |
