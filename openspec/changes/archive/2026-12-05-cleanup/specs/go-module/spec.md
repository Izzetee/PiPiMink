# Spec Delta: go-module

## Purpose

Gives PiPiMink a canonical Go module path equal to its repository location, so the module can be installed, imported
and analysed by standard Go tooling.

## ADDED Requirements

### Requirement: Canonical module path

The Go module SHALL be named `github.com/Izzetee/pipimink`, and no Go source file SHALL import a package through the
former `PiPiMink/` path.

#### Scenario: Module path reported

- **WHEN** `go list -m` runs at the repository root
- **THEN** it prints `github.com/Izzetee/pipimink`

#### Scenario: No legacy import left

- **WHEN** `grep -rc '"PiPiMink/' --include='*.go' . | awk -F: '{s+=$2} END {print s+0}'` runs at the repository root
- **THEN** it prints `0`

### Requirement: Tidy module files

`go.mod` SHALL hold exactly one `require` block for direct and one for indirect dependencies, and `go mod tidy` SHALL
leave `go.mod` and `go.sum` unchanged.

#### Scenario: Tidy is a no-op

- **WHEN** `go mod tidy && git diff --exit-code -- go.mod go.sum` runs
- **THEN** it exits `0`

#### Scenario: Two require blocks

- **WHEN** `grep -c '^require' go.mod` runs
- **THEN** it prints `2`
