# Spec Delta: release-artifacts

## Purpose

Defines what a PiPiMink release publishes with its multi-platform image, so that operators can check where an image came
from and what it contains before they run it.

## ADDED Requirements

### Requirement: Signed release image

Each release image index SHALL carry a keyless Sigstore signature issued to the repository's `release.yml` workflow for a
`v*.*.*` tag.

#### Scenario: Verify a release

- **WHEN** an operator runs `cosign verify ghcr.io/izzetee/pipimink:<version>
  --certificate-identity-regexp '(?i)^https://github\.com/izzetee/pipimink/\.github/workflows/release\.yml@refs/tags/v'
  --certificate-oidc-issuer https://token.actions.githubusercontent.com`
- **THEN** cosign reports the signature as verified and exits `0`

### Requirement: SBOM and provenance attestations

Each platform image of a release SHALL carry an SBOM attestation and a build provenance attestation.

#### Scenario: Attestations present

- **WHEN** `docker buildx imagetools inspect ghcr.io/izzetee/pipimink:<version> --format '{{ json .SBOM }}'` and the same
  command with `.Provenance` run
- **THEN** both print a non-empty JSON document for `linux/amd64` and `linux/arm64`

### Requirement: Validated manual release input

A manually dispatched release SHALL accept only a tag that matches `^v[0-9]+\.[0-9]+\.[0-9]+$` and SHALL fail before any
build step otherwise.

#### Scenario: Malformed tag input

- **WHEN** the validation script of the first release step is extracted
  (`yq '.jobs.image.steps[0].run' .github/workflows/release.yml > "$tmp"`) and run with the tag input `v1.0.0;echo`
- **THEN** it exits non-zero, so the run would stop before any build or push step (the team never dispatches the
  release workflow; this is a local check)

#### Scenario: Valid tag input

- **WHEN** the same extracted script runs with the tag input `v1.2.3`
- **THEN** it exits `0`
