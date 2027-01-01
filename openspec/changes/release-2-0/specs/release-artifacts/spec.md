# Spec Delta: release-artifacts

## ADDED Requirements

### Requirement: Consistent version numbers

The console package version (`web/console/package.json` and its lockfile), the Swagger `@version` annotation in
`main.go` with the generated `docs/swagger.json`, the workspace version in `router/Cargo.toml`, and the newest release
heading `## [<version>]` of `CHANGELOG.md` SHALL name the same version, and that heading SHALL have content.

#### Scenario: Version 2.0.0

- **WHEN** `cmd/server/version_consistency_test.go` reads the five files after the release build
- **THEN** each names `2.0.0` and the `## [2.0.0]` section of `CHANGELOG.md` is not empty

#### Scenario: Drift

- **WHEN** the test runs on a fixture where `package.json` says `2.0.0` and `CHANGELOG.md`'s newest heading says
  `1.9.0`
- **THEN** it fails and names both values
