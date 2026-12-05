# Spec Delta: release-artifacts

## Purpose

Defines what a PiPiMink release publishes with its multi-platform image, so that operators can check where an image came
from and what it contains before they run it.

## ADDED Requirements

### Requirement: Signed release image

Each release image index SHALL carry a keyless Sigstore signature issued to the repository's `release.yml` workflow for a
`v*.*.*` tag.

#### Scenario: Verify a release

- **WHEN** an operator runs `cosign verify ghcr.io/izzetee/pipimink:v<version>
  --certificate-identity-regexp '(?i)^https://github\.com/izzetee/pipimink/\.github/workflows/release\.yml@refs/tags/v[0-9]+\.[0-9]+\.[0-9]+$'
  --certificate-oidc-issuer https://token.actions.githubusercontent.com`
- **THEN** cosign reports the signature as verified and exits `0`

### Requirement: SBOM and provenance attestations

Each platform image of a release SHALL carry an SBOM attestation and a build provenance attestation.

#### Scenario: Attestations present

- **WHEN** `docker buildx imagetools inspect ghcr.io/izzetee/pipimink:v<version> --format '{{ json .SBOM }}'` and the same
  command with `.Provenance` run
- **THEN** both print a non-empty JSON document for `linux/amd64` and `linux/arm64`

### Requirement: Release only from a version tag

The release workflow SHALL build, push and sign only when it runs on a tag ref that matches
`^v[0-9]+\.[0-9]+\.[0-9]+$`, also when dispatched manually, and SHALL fail before any build step otherwise; it SHALL
take no tag input.

#### Scenario: Dispatched on a branch

- **WHEN** the check script of the first release step is extracted
  (`yq '.jobs.image.steps[0].run' .github/workflows/release.yml > "$tmp"`) and run with `GITHUB_REF_TYPE=branch` and
  `GITHUB_REF_NAME=main`
- **THEN** it exits non-zero, so the run would stop before any build or push step (the team never dispatches the
  release workflow; this is a local check)

#### Scenario: Malformed tag

- **WHEN** the same extracted script runs with `GITHUB_REF_TYPE=tag` and `GITHUB_REF_NAME='v1.0.0;echo'`
- **THEN** it exits non-zero

#### Scenario: Valid tag

- **WHEN** the same extracted script runs with `GITHUB_REF_TYPE=tag` and `GITHUB_REF_NAME=v1.2.3`
- **THEN** it exits `0`

#### Scenario: No tag input

- **WHEN** `yq '.on.workflow_dispatch.inputs // {} | length' .github/workflows/release.yml` runs
- **THEN** it prints `0`

### Requirement: Release builds without a shared cache

The release build SHALL NOT read from or write to the GitHub Actions build cache.

#### Scenario: No build cache in the release

- **WHEN** `grep -cE 'cache-(from|to)|type=gha' .github/workflows/release.yml` runs
- **THEN** it prints `0`
