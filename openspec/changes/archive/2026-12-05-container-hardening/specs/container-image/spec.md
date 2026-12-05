# Spec Delta: container-image

## Purpose

Defines the properties of the PiPiMink container image that operators rely on: no configuration or secrets inside, a
non-root user, pinned bases and both release platforms.

## ADDED Requirements

### Requirement: No configuration files in the image

The image SHALL NOT contain `.env`, any `.env*` file, `providers.json`, `providers.example.json` or any other
`providers*.json*` file (temporary or backup copies), even when those files exist in the build context.

#### Scenario: Built from a working tree with local config

- **WHEN** the image is built from a working tree that contains `.env`, `providers.json` and `providers.json.tmp`, a
  container is created (not started) and its filesystem is listed with
  `docker export <id> | tar -t | grep -cE '(^|/)(\.env[^/]*|providers[^/]*\.json[^/]*)$'`
- **THEN** the command prints `0`

### Requirement: Non-root runtime user

The image SHALL run its process as a numeric non-root user and group.

#### Scenario: Dockerfile declares the user

- **WHEN** `grep -cE '^USER [1-9][0-9]*:[1-9][0-9]*$' Dockerfile` runs
- **THEN** it prints `1`

#### Scenario: Read-only root filesystem

- **WHEN** the image runs with `docker run --read-only` against a reachable PostgreSQL and no bind mounts
- **THEN** `GET /healthz` answers `200`

### Requirement: Pinned base images

Every `FROM` line of the Dockerfile SHALL reference an image as `tag@sha256:<digest>`, and the Go builder tag SHALL use
the same Go minor version as the `go` line of `go.mod`.

#### Scenario: All bases pinned

- **WHEN** `grep -E '^FROM ' Dockerfile | grep -vcE '@sha256:[0-9a-f]{64}'` runs
- **THEN** it prints `0`

#### Scenario: Builder matches go.mod

- **WHEN** the minor version of the `go` line of `go.mod` and the version in the `golang:` builder tag are compared
- **THEN** they are equal (for `go 1.26.0`, the tag starts with `golang:1.26`)

### Requirement: Release platforms

The image SHALL build for `linux/amd64` and `linux/arm64` from the same Dockerfile.

#### Scenario: Multi-platform build

- **WHEN** `docker buildx build --platform linux/amd64,linux/arm64 .` runs without pushing
- **THEN** both platform builds succeed
