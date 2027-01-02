# df-sandbox-image Specification

## Purpose

Defines the development image a Dark Factory run of this repository works in: what it contains, how it is pinned, and
how the workflow builds, scans, publishes and signs it without touching the PiPiMink release image.

## Requirements

### Requirement: Pinned sandbox image definition

`df/sandbox/Dockerfile` SHALL reference every base and tool image as `tag@sha256:<digest>`, SHALL target `linux/amd64`
only, SHALL take from the build context only `package.json` and `package-lock.json` of `df/sandbox/`, and SHALL hold no
secret, `.env` or `providers.json`.

#### Scenario: All bases pinned

- **WHEN** `grep -E '^FROM ' df/sandbox/Dockerfile | grep -vcE '@sha256:[0-9a-f]{64}'` runs
- **THEN** it prints `0`

#### Scenario: Only the npm manifests copied from the context

- **WHEN** `grep -E '^(COPY|ADD) ' df/sandbox/Dockerfile | grep -v -- '--from='` runs
- **THEN** it prints exactly one line, which copies `package.json` and `package-lock.json`

### Requirement: Locked npm tools

The OpenSpec CLI and `markdownlint-cli2` SHALL be installed from `df/sandbox/package-lock.json` with `npm ci
--ignore-scripts`; no global install with floating dependencies SHALL be used.

#### Scenario: No floating install

- **WHEN** `grep -cE 'npm (install|i) -g|npx [^-]' df/sandbox/Dockerfile` runs
- **THEN** it prints `0`, and `grep -c 'npm ci --ignore-scripts' df/sandbox/Dockerfile` prints `1`

### Requirement: Go toolchain of the sandbox

The image SHALL provide Go in the version of the `toolchain` line of `go.mod`, with `GOTOOLCHAIN=local` and
`GOPROXY=https://proxy.golang.org` (no direct fallback), and a C compiler so that `go test -race` works.

#### Scenario: Go matches go.mod

- **WHEN** the version in the `golang:` image tag of `df/sandbox/Dockerfile` is compared with
  `sed -n 's/^toolchain go//p' go.mod`
- **THEN** they are equal

#### Scenario: Race detector

- **WHEN** `go test -race -short ./internal/llm/...` runs in the image
- **THEN** it does not fail for a missing C compiler

### Requirement: Check tools of the sandbox

The image SHALL provide git 2.27 or newer, bash, Node 26 with npm, PostgreSQL server and client binaries, libnss-wrapper,
`golangci-lint` and `gitleaks` in the versions CI uses, `swag` in the version of `go.mod`, `markdownlint-cli2`, the
OpenSpec CLI, `python3` with YAML support and `jq`. It SHALL contain no browser until the first change that
needs one adds it, pinned, as that change's first task.

#### Scenario: Versions checked at build time

- **WHEN** a tool version pin in `df/sandbox/Dockerfile` is changed without changing the installed tool
- **THEN** `docker buildx build --platform linux/amd64 df/sandbox` fails in the version check step

#### Scenario: No browser

- **WHEN** `sh -c 'command -v chromium firefox; true' | wc -l` runs in the image
- **THEN** it prints `0`

### Requirement: Rust toolchain of the sandbox

The image SHALL provide a pinned Rust toolchain with `cargo`, `clippy` and `rustfmt` and without `rustup`, so that no run
downloads another toolchain.

#### Scenario: Rust works offline without rustup

- **WHEN** `cargo build`, `cargo clippy` and `cargo fmt --check` run on a new package without dependencies as an
  arbitrary UID without network, and `sh -c 'command -v rustup; true' | wc -l` runs in the image
- **THEN** the three commands exit `0` and the last one prints `0`

### Requirement: Model files for the router spike

While variant b2 of `router-decision-api` is open or chosen, the image SHALL hold the two files of the approved model
below `/opt/models/paraphrase-multilingual-MiniLM-L12-v2/`, taken from a package of this project by digest and checked
against the SHA-256 values of the owner's approval, so that no run needs a model host. They SHALL be removed when b2 is
not chosen.

#### Scenario: Files present and unchanged

- **WHEN** `sha256sum model.onnx sentencepiece.bpe.model` runs in that directory as an arbitrary UID
- **THEN** it prints `783fea82d71a58179b830a4dbd2d58447e640609e98eedf9ffa12622d375a672` and
  `cfc8146abe2a0488e9e2a0c56de7952f7c11ab059eca145a0a727afce0db2865`

### Requirement: Any non-root user, database included

The image SHALL run as a non-root user by default, and every tool, the throwaway database of `scripts/df-check.sh --db`
included, SHALL work for an arbitrary non-root UID with `HOME` on a writable directory, because Dark Factory mounts the
task volume as the home directory and may choose the UID.

#### Scenario: Default user

- **WHEN** `docker run --rm <image> id -u` runs in the workflow
- **THEN** it prints a number other than `0`

#### Scenario: Database as UID 1000 and as an arbitrary UID

- **WHEN** `scripts/df-check.sh --db-selftest` runs from the read-only checkout in the image once as UID `1000` and once
  as UID `4242` with `HOME=/tmp`
- **THEN** both print `ok db` after a real `initdb`, server start, `select 1`, stop and cleanup, and exit `0`

### Requirement: Sandbox image build on pull requests

`.github/workflows/df-sandbox.yml` SHALL run only for changes below `df/sandbox/`. On a pull request it SHALL build the
image without pushing and with read-only contents permission, run the smoke checks and scan the image in a failing gate
run and a report-only run (owner decision 2026-12-14, split gate).

#### Scenario: Gate scope

- **WHEN** the gate run scans the image
- **THEN** it fails on fixable `HIGH` or `CRITICAL` findings that `.github/df-sandbox.trivyignore` does not list with a
  reason and an expiry, in the Debian packages, the Go toolchain `/usr/local/go` and `/opt/df-tools`, and skips exactly
  `/usr/local/bin/gitleaks`, `/usr/local/bin/golangci-lint`, `/usr/local/bin/swag` (third-party Go tools whose fixes come
  with a new release of the tool; Renovate tracks the `FROM tag@digest` of gitleaks and golangci-lint, but not the
  `go install` pin of swag, which is bumped by hand) and `/usr/local/lib/node_modules/npm` (the npm bundled in the node
  base image, a deliberate exception: Node's own distribution component; install scripts of lockfile packages already
  run code, for example `npm ci` of `web/console` in `scripts/df-check.sh`, so a node-tar path traversal adds nothing
  there; the open case is unpacking an untrusted tarball with `--ignore-scripts` or `npm pack`, which Dark Factory
  tasks do not do; registry entries carry integrity hashes; the fix needs an npm major; rechecked on each node base
  bump)

#### Scenario: Report-only run

- **WHEN** the report-only run scans the whole image
- **THEN** it lists every fixable `HIGH` or `CRITICAL` finding of the skipped paths in the log, ends in one warning with
  their count, and neither fails the step nor prevents the gate run (a docker or trivy error only becomes a warning)

#### Scenario: Split scan gate

- **WHEN** `grep -cE -- '--skip-files /usr/local/bin/gitleaks,/usr/local/bin/golangci-lint,/usr/local/bin/swag|--skip-dirs /usr/local/lib/node_modules/npm' .github/workflows/df-sandbox.yml`
  and `grep -c -- '--exit-code 0' .github/workflows/df-sandbox.yml` run
- **THEN** they print `4` (two in each of the PR and the publish job) and `2`

#### Scenario: Path-filtered triggers

- **WHEN** `grep -cE "^\s+- ['\"]?(df/sandbox/\*\*|\.github/workflows/df-sandbox\.yml)" .github/workflows/df-sandbox.yml`
  runs
- **THEN** it prints `4` (`df/sandbox/**` and the workflow file itself, in the pull request and the push filters, so a
  change of the workflow is tested on its pull request and republishes on `main`), and the workflow has no
  `workflow_dispatch` or `schedule` trigger

### Requirement: Hardened publication from main

On a push to `main` the workflow SHALL fail unless the ref is `refs/heads/main`, build, smoke and scan the image, push
that build untagged by digest to `ghcr.io/<owner>/pipimink-df-sandbox`, check it against the scan, sign it keyless with
cosign and only then tag it. Only this job SHALL get `packages: write` and `id-token: write`; the workflow SHALL use no
Actions cache, upload no build record and cancel in-progress runs only for pull requests.

#### Scenario: Write permissions only on main

- **WHEN** `grep -cE 'packages: write|id-token: write' .github/workflows/df-sandbox.yml` runs
- **THEN** it prints `2`, both inside the job whose condition is `github.event_name == 'push'`, whose first step checks
  `refs/heads/main`

#### Scenario: No cache, no build record, no cancelled publish

- **WHEN** `grep -cE 'cache-(from|to)' .github/workflows/df-sandbox.yml` and
  `grep -cE 'DOCKER_BUILD_(RECORD_UPLOAD|SUMMARY): "false"' .github/workflows/df-sandbox.yml` run
- **THEN** they print `0` and `2`, and `cancel-in-progress` is `${{ github.event_name == 'pull_request' }}`

#### Scenario: Tags only after verification and signature

- **WHEN** the steps of the publishing job are read in order
- **THEN** the push (with an SBOM and provenance) has no `tags` and uses `push-by-digest=true`; the check that the
  config digest of the pushed `linux/amd64` manifest equals the one of the scanned archive and the signature come
  before the tags `main` and `sha-<short>` are added to the signed digest; the steps "Check that the pushed image is
  the scanned one" and "Sign image index" come before "Tag the signed digest"; the step after it fails unless each tag
  resolves to the signed digest; and the digest is written to the job summary

#### Scenario: Scanned config digest from the scanned archive

- **WHEN** the `Scan image` step of the pull request job or the publishing job runs
- **THEN** it reads `manifest.json` of the `docker save` archive that trivy scans, derives `sha256:<64 hex>` from
  `blobs/sha256/<hex>` or `<hex>.json`, prints it, and fails when it is missing or malformed

#### Scenario: Digest reported and verifiable

- **WHEN** the publishing job finishes on `main`
- **THEN** its job summary holds one line `ghcr.io/<owner>/pipimink-df-sandbox@sha256:<64 hex>`, and `cosign verify`
  with the identity regexp of `docs/df/project.md` (workflow `df-sandbox.yml` at `refs/heads/main`) and the issuer
  `https://token.actions.githubusercontent.com` succeeds for that digest (owner check)

### Requirement: Release image untouched

The sandbox image SHALL be separate from the PiPiMink image: this change SHALL NOT modify `Dockerfile` or
`.github/workflows/release.yml`, and the sandbox workflow SHALL follow the `ci-pipeline` rules for every workflow.

#### Scenario: No change to the release path

- **WHEN** `git diff <base>...HEAD --name-only -- Dockerfile .github/workflows/release.yml` runs on this change's PRs
- **THEN** it prints nothing
