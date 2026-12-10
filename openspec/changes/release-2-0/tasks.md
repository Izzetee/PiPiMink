# Tasks: release-2-0 (plan only)

Section 1 is this planning change. Sections 2 to 8 are the build tasks for the later autonomous build project; they stay
unticked here and are ticked by the build. Milestone M1 (sections 2 to 4) needs P1 to P3 merged and is built before
`console-2` M4; milestone M2 (sections 5 to 7) needs every other 2.0 change merged. One PR each; section 8 runs for
each. "Test first" means the named test is written and seen failing first. The release itself is in the Handoff.

## 1. Plan (this change)

- [x] 1.1 Proposal, design (D1 to D9, release checklist, acceptance matrix, test plan, owner decisions Q1 to Q3, PR
  text), specs (`routing-mode`, deltas for `database-migrations` and `release-artifacts`) and tasks written; check:
  `openspec validate release-2-0 --strict` passes
- [x] 1.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`
- [x] 1.3 Plan review round 1 and the owner's plan-gate answers folded in (design "Approval"); check:
  `openspec validate --all --strict` passes

## 2. M1 Configuration and setting

- [ ] 2.1 Test first: `internal/config/routing_mode_test.go` (spec "Invalid value" of "Routing mode values", "Reserved
  name"), then `Config.RoutingMode`, the registry entry and the setter (D2); check: `go test -short ./internal/config/...`
  passes

## 3. M1 Resolution, notice, endpoints

- [ ] 3.1 Test first: `cmd/server/routing_mode_test.go` (spec "Default table", "Gateway instance stays in gateway
  mode", "Existing installation notice", "Gateway warnings"), then `resolveRoutingMode`, the atomic state and the start-up lines (D2, D3) in `Run`; check: the
  named tests pass
- [ ] 3.2 Test first: spec "Chat in gateway mode", "Other endpoints" (D4: no route reads the mode); check: the named
  tests pass and spec "Proxy mode unchanged" holds
- [ ] 3.3 Test first: spec "Switch to proxy" and the invalid patch, then the settings hook; check: `go test -race
  -run RoutingMode ./cmd/server/` passes

## 4. M1 Status

- [ ] 4.1 Test first: `cmd/server/status_handler_routing_test.go` (spec "Status fields"), then D5, Swagger annotations
  and `./scripts/generate-swagger.sh`; check: the named test passes and `docs/` is committed; `.env.example` lists
  `ROUTING_MODE`; `CHANGELOG.md` entry under `[Unreleased]`

## 5. M2 Guards

- [ ] 5.1 Test first with fixtures: `internal/database/migrations/forward_only_test.go` (spec "Destructive fixture
  fails"), then run it on the real migrations; check: spec "Current migrations pass"
- [ ] 5.2 `internal/routing/version.go` constant used by the snippet generator (D6); check: `go test ./internal/routing/...`
  passes with the P3 snippet tests unmodified

## 6. M2 Documentation

- [ ] 6.1 Test first: `cmd/server/docs_consistency_test.go` (spec "Sections and version"), then the `SETUP.md`
  restructuring and new sections and the `README.md` changes (D6, D7); check: the named test passes and
  `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes

## 7. M2 Version and changelog

- [ ] 7.1 Test first: `cmd/server/version_consistency_test.go` with the drift fixture (spec "Drift"), then the version
  2.0.0 in `package.json`, lockfile and `main.go`, `./scripts/generate-swagger.sh`, and the `CHANGELOG.md` section of D7;
  check: spec "Version 2.0.0" passes; `cd web/console && npm ci && npm run build` passes

## 8. Final checks (each PR)

- [ ] 8.1 The AGENTS.md check list: console build first, `gofmt -l .` empty, `go vet ./...`, `go test -short ./...`,
  `go mod tidy` leaves `go.mod` and `go.sum` unchanged, `golangci-lint run`, console lint, types and tests, markdownlint,
  Swagger committed, `openspec validate --all --strict`; check: each reports ok
- [ ] 8.2 Secret grep on the branch diff and the staged diff, public text check on diff, commit messages and PR text;
  check: each prints `0`

## Handoff

- Owner: the release checklist of design D8 (upgrade check on a copy of a 0.8.x database, gateway end-to-end check
  with agentgateway v1.8.1, manual accessibility checks of `console-2`), then the tag `v2.0.0` on the merge commit of M2.
- Owner, after the tag: verify the release image with `cosign verify` (identity of `release.yml`) and
  `docker buildx imagetools inspect` (SBOM and provenance for `linux/amd64` and `linux/arm64`), and that the GitHub
  release notes equal the `## [2.0.0]` section.
- Operators upgrading from 0.8.x set `ROUTING_MODE` explicitly; values for `ROUTER_TOKEN` and the gateway keys come from
  their own secret stores and never enter this repository.
