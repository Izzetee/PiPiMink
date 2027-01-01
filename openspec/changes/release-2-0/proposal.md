# Proposal: release-2-0 (plan only)

## Why

Phase P5 of issue #152. After P1 to P4 PiPiMink with its router can be the decision service behind an AI gateway, but
nothing says which role an instance plays: an existing proxy installation must keep working after the upgrade, a new
installation should start in the recommended gateway shape, and PiPiMink's own routing (its proxy chat endpoints) must
stay available in every mode (owner decision). Operators also need upgrade notes, gateway-mode documentation, a clear
statement which agentgateway versions are supported, consistent version numbers and a release checklist for 2.0.0. This
change plans the `ROUTING_MODE` setting and the 2.0 release work. Implementation is a later, separately run autonomous
build project; the release itself (tag, image, GitHub release) stays with the owner.

## What Changes

- **`ROUTING_MODE`** (`gateway` | `proxy`): explicit value wins; when unset, an existing installation (models in the
  database, a direct provider in the providers file, or an environment-only OpenAI key) runs in `proxy` with a start-up
  notice, a new installation in `gateway` (models from the gateway catalog do not count as an existing installation).
  Shown in `GET /admin/status` (`routingMode`, `routingModeSource`,
  `routerConfigured`, `gatewayConfigured`); switchable at runtime through the settings API (the setup wizard of
  `console-2` sets it).
- **Both modes keep every endpoint** (owner decision Q1 B): the proxy chat endpoints (`POST /chat`, `POST
  /v1/chat/completions`, `POST /api/chat`, `POST /api/generate`, `POST /api/embeddings`) and the router's snapshot
  endpoint work in both modes. The mode sets the recommended path: the console's landing page and the setup wizard's
  preselection (`console-2`), the start-up notice, and in gateway mode warnings when the sync token or the gateway
  provider is missing.
- **Docs**: `SETUP.md` gains "Choose a mode", "Gateway mode (recommended)" (quick start, verification, silent-fallback
  check), "Supported agentgateway versions" and "Upgrading to 2.0"; the existing setup becomes "Proxy mode"; `README.md`
  describes the gateway architecture.
- **Compatibility statement**: tested with agentgateway v1.8.1 (reference); one constant names it for the snippet
  generator and the docs, and a test keeps them equal.
- **Version 2.0.0**: console `package.json` and lockfile, Swagger `@version`, `router/Cargo.toml`, `CHANGELOG.md`
  section `## [2.0.0] — Gateway Routing & Console 2.0` collecting the `[Unreleased]` entries of P1 to P4 with upgrade
  notes; a test keeps the numbers equal.
- **Forward-only migrations guard**: a test fails on any SQL migration with a Down section or a destructive statement.
- **Release checklist** for the owner (signed multi-arch image, attestations, forward-only migrations, upgrade check,
  end-to-end gateway check) in the design and the Handoff.

## Capabilities

### New Capabilities

- `routing-mode`: the instance role (`gateway` or `proxy`), its default for new and existing installations, its effect
  on the proxy endpoints, its report in the status, its runtime switch, and the gateway-mode documentation with the
  compatibility statement.

### Modified Capabilities

- `database-migrations`: adds the forward-only guard over the SQL migrations.
- `release-artifacts`: adds consistent version numbers across console package, API docs and changelog.

## Impact

- This change: planning artifacts only.
- Later build: `internal/config/config.go` (`RoutingMode`), `internal/config/settings_registry.go` (`ROUTING_MODE`
  entry, setter), new `cmd/server/routing_mode.go` (resolution, notice, gate wrapper), `cmd/server/server.go` (wrapped
  routes, start-up), `cmd/server/status_handler.go` (four fields), `internal/routingdoc/version.go` (compatibility
  constant, used by the P3 snippet), new `internal/database/migrations/forward_only_test.go`, new
  `cmd/server/version_consistency_test.go`, `main.go` (`@version 2.0.0`), `docs/` (Swagger), `web/console/package.json`
  and `package-lock.json` (version), `SETUP.md`, `README.md`, `.env.example`, `CHANGELOG.md`, tests next to each.
- Database schema: none (reads whether models exist).
- HTTP API: `GET /admin/status` gains four fields; no endpoint changes with the mode; Swagger
  version 2.0.0.
- Environment variable names: new `ROUTING_MODE` (a managed setting, therefore reserved for the vault).
- `providers.json` fields: none.
- Docker image: none here; the tag also releases the router image of `router-decision-api` (version label from the
  release tag as today).
- Breaking changes: none. Without `ROUTING_MODE` a fresh instance starts in gateway mode, which changes only the
  console's landing page, the wizard's preselection and the start-up lines.

## Out of scope

- Tagging, building, pushing or signing the release (owner), a deployment, a gateway in this repository's Compose files,
  a CI end-to-end job with agentgateway (needs `.github/`, a guardrail path), telemetry feedback, ExtProc,
  `router-core-rust`, archiving the earlier changes (follow-up commits after their merges).
