# Spec Delta: df-sandbox-image

## Purpose

Defines the development image a Dark Factory run of this repository works in: what it contains, how it is pinned, and
how the workflow builds, scans, publishes and signs it without touching the PiPiMink release image.

## ADDED Requirements

### Requirement: Pinned sandbox image definition

`df/sandbox/Dockerfile` SHALL reference every base and tool image as `tag@sha256:<digest>`, SHALL target `linux/amd64`
only, SHALL copy files only from its own build stages and images (no file of the repository or the build context), and
SHALL hold no secret, `.env` or `providers.json`.

#### Scenario: All bases pinned

- **WHEN** `grep -E '^FROM ' df/sandbox/Dockerfile | grep -vcE '@sha256:[0-9a-f]{64}'` runs
- **THEN** it prints `0`

#### Scenario: Nothing copied from the context

- **WHEN** `grep -E '^(COPY|ADD) ' df/sandbox/Dockerfile | grep -vc -- '--from='` runs
- **THEN** it prints `0`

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

The image SHALL provide git 2.27 or newer, bash, Node 26 with npm, PostgreSQL server binaries (`initdb`, `pg_ctl`),
`golangci-lint` and `gitleaks` in the versions CI uses, `swag` in the version of `go.mod`, `markdownlint-cli2`, the
OpenSpec CLI, `python3` with YAML support and `jq`. It SHALL contain no Rust toolchain and no browser in stage 1.

#### Scenario: Versions checked at build time

- **WHEN** a tool version pin in `df/sandbox/Dockerfile` is changed without changing the installed tool
- **THEN** `docker buildx build --platform linux/amd64 df/sandbox` fails in the version check step

#### Scenario: No Rust, no browser

- **WHEN** `sh -c 'command -v cargo rustc chromium firefox; true' | wc -l` runs in the image
- **THEN** it prints `0`

### Requirement: Any non-root user

The image SHALL run as a non-root user by default, and every tool SHALL work for an arbitrary non-root UID with `HOME`
on a writable directory, because Dark Factory mounts the task volume as the home directory.

#### Scenario: Default user

- **WHEN** `docker run --rm <image> id -u` runs in the workflow
- **THEN** it prints a number other than `0`

#### Scenario: Arbitrary UID

- **WHEN** `docker run --rm --user 4242:4242 -e HOME=/tmp <image> sh -c 'go version && node --version && openspec --version && initdb --version'`
  runs in the workflow
- **THEN** it exits `0`

### Requirement: Sandbox image build on pull requests

`.github/workflows/df-sandbox.yml` SHALL run only for changes below `df/sandbox/`. On a pull request it SHALL build the
image without pushing, with read-only contents permission, run the smoke checks and fail on fixable `HIGH` or `CRITICAL`
findings that `df/sandbox/.trivyignore` does not list with a reason and an expiry.

#### Scenario: Path-filtered triggers

- **WHEN** `grep -cE "^\s+- ['\"]?df/sandbox/\*\*" .github/workflows/df-sandbox.yml` runs
- **THEN** it prints `2` (pull request and push filters), and the workflow has no `workflow_dispatch` or `schedule`
  trigger

### Requirement: Sandbox image publication from main

On a push to `main` the workflow SHALL build the image, push it to `ghcr.io/<owner>/pipimink-df-sandbox` with an SBOM
and provenance, sign it keyless with cosign and write the pushed digest to the job summary. Only this job SHALL get
`packages: write` and `id-token: write`.

#### Scenario: Write permissions only on main

- **WHEN** `grep -cE 'packages: write|id-token: write' .github/workflows/df-sandbox.yml` runs
- **THEN** it prints `2`, both inside the job that runs only on `push`

#### Scenario: Digest reported

- **WHEN** the publishing job finishes on `main`
- **THEN** its job summary holds one line `ghcr.io/<owner>/pipimink-df-sandbox@sha256:<64 hex>` and `cosign verify`
  with the identity of `df-sandbox.yml` succeeds for that digest (owner check)

### Requirement: Release image untouched

The sandbox image SHALL be separate from the PiPiMink image: this change SHALL NOT modify `Dockerfile` or
`.github/workflows/release.yml`, and the sandbox workflow SHALL follow the `ci-pipeline` rules for every workflow.

#### Scenario: No change to the release path

- **WHEN** `git diff <base>...HEAD --name-only -- Dockerfile .github/workflows/release.yml` runs on this change's PRs
- **THEN** it prints nothing
