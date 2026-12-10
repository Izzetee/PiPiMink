# Design: release-2-0 (plan only)

## Context

See proposal.md for the why. This change is **plan only**: the implementation is a later, separately run autonomous
build project that works from this change alone; the release itself is the owner's. Decisions below are normative where
marked.

**Dependencies:** milestone M1 (routing mode) needs P1 `router-decision-api`, P2 `gateway-catalog` and P3
`routing-profiles` merged; `console-2` M4 (setup wizard) builds on M1. Milestone M2 (documentation and version) needs
everything else merged: P1 to P3, `brand-2` and `console-2`. The earlier changes are archived before this one.

State the build starts from (after P1 to P4): the proxy chat endpoints (`/chat`, `/v1/chat/completions`, Ollama
`/api/*`) route with profiles or the legacy selector (P3); `POST /v1/route` with router token, profiles in the database,
gateway catalog with provider type `agentgateway`; console 2.0 with a setup wizard that patches `ROUTING_MODE`;
`GET /admin/status` (public: admin key, providers, counts, OAuth); the settings registry with `SetSettingValue`; goose
SQL migrations 2 to 4; `CHANGELOG.md` with `[Unreleased]` entries of P1 to P4; console `package.json` version `0.8.1`,
Swagger `@version 1.0` in `main.go`; the release workflow builds `linux/amd64` and `linux/arm64`, signs with cosign and
takes the notes from the `## [<version>]` section.

## Goals / Non-Goals

**Goals:** no existing installation changes behaviour on upgrade; a new installation starts in the recommended shape;
gateway mode keeps PiPiMink out of the token path visibly; the mode is visible and switchable; upgrade and gateway
documentation is complete and checked; one version number; the owner has a checklist for the tag.

**Non-Goals:** performing the release, CI end-to-end with a gateway, deployment files (see proposal, Out of scope).

## Decisions

### D1 Milestones (decided)

**M1** routing mode: configuration, setting, resolution, notice, gate, status (sections 2 to 4 of tasks). **M2**
release: docs, compatibility constant and test, forward-only guard, version numbers, changelog (sections 5 to 7). One PR
each.

### D2 Mode resolution (normative)

- `Config.RoutingMode string` from `ROUTING_MODE` (`""`, `gateway`, `proxy`; other → load error).
- Settings registry entry: key `ROUTING_MODE`, category `routing`, type `text`, label "Routing mode", description
  "gateway: PiPiMink decides for an AI gateway and the proxy chat endpoints are closed. proxy: PiPiMink forwards chat
  requests itself.", validation pattern `^(gateway|proxy)$`; `SetSettingValue` sets `cfg.RoutingMode` and rejects other
  values. Being in the registry makes the name reserved for the vault (existing `ValidateKeyName` rule).
- The server holds the effective mode and source in an `atomic.Pointer[routingModeState]`
  (`{Mode, Source string}`); `NewServer` initialises it from `cfg.RoutingMode` with source `env`, or `proxy` with
  source `default-existing` when empty (so test servers built without `Run` are proxy servers); `Run` resolves it after
  migrations with `resolveRoutingMode(cfg, dbHasModels, providersFileExists, providers)`:

  1. `cfg.RoutingMode != ""` → that mode, `env`.
  2. `dbHasModels` (`HasModels()`) → `proxy`, `default-existing`.
  3. providers file exists and lists a provider with `type` other than `agentgateway` (enabled or not) → `proxy`,
     `default-existing`.
  4. no providers file and `OPENAI_API_KEY` non-empty → `proxy`, `default-existing`.
  5. otherwise → `gateway`, `default-new`.

- The settings PATCH handler stores the new state (source `env`) after a successful write.
- Table test (`cmd/server/routing_mode_test.go`):

| `ROUTING_MODE` | models in DB | providers file | `OPENAI_API_KEY` | Mode, source |
| --- | --- | --- | --- | --- |
| `gateway` | yes | direct provider | set | `gateway`, `env` |
| `proxy` | no | none | unset | `proxy`, `env` |
| unset | yes | none | unset | `proxy`, `default-existing` |
| unset | no | `openai-compatible` provider | unset | `proxy`, `default-existing` |
| unset | no | none | set | `proxy`, `default-existing` |
| unset | no | only an `agentgateway` provider | set | `gateway`, `default-new` |
| unset | no | none | unset | `gateway`, `default-new` |

### D3 Start-up lines (normative)

One line, by source:

- `env`: `Routing mode: <mode> (ROUTING_MODE)`
- `default-existing`: `Routing mode: proxy (ROUTING_MODE not set; existing installation detected). Set ROUTING_MODE=proxy to keep this mode or ROUTING_MODE=gateway to switch.`
- `default-new`: `Routing mode: gateway (ROUTING_MODE not set; new installation).`

In gateway mode, additionally: `Routing mode gateway: ROUTER_TOKEN is not set; POST /v1/route answers 401.` and
`Routing mode gateway: no agentgateway provider is enabled; the model catalog comes from other providers.` when they
apply. None of the lines names a value.

### D4 Gate (normative; owner question Q1)

New `cmd/server/routing_mode.go`: `func (s *Server) requireProxyMode(h http.HandlerFunc) http.HandlerFunc` wraps the
five routes in `setupRoutes` (`/chat`, `/v1/chat/completions`, `/api/chat`, `/api/generate`, `/api/embeddings`). The
wrapper runs after the auth middleware (route-level), reads the atomic state, and in gateway mode answers `409`,
`Content-Type: application/json`, body
`{"error":"routing_mode_gateway","message":"PiPiMink runs in gateway mode: send chat requests to the AI gateway."}`
without reading the body. No log line per request (the HTTP metrics count the status).

### D5 Status (decided)

`adminStatusResponse` gains `RoutingMode string` (`routingMode`), `RoutingModeSource string` (`routingModeSource`),
`RouterConfigured bool` (`routerConfigured` = `ROUTER_TOKEN` non-empty) and `GatewayConfigured bool`
(`gatewayConfigured` = an enabled `agentgateway` provider). The endpoint stays public; these are an enum and booleans.

### D6 Compatibility statement (decided; owner question Q3)

`internal/routing/version.go`: `const AgentgatewayReferenceVersion = "v1.8.1"`; the P3 snippet generator's
`agentgateway` field and header comment use it (a refactor of the literal, no output change). `SETUP.md` "Supported
agentgateway versions": "PiPiMink 2.0 is tested with agentgateway v1.8.1. Other v1.8.x releases are expected to work.
Earlier versions are not supported (the virtual-model callout with `failureMode`, `backendAuth` and `cache` is
required). Before upgrading the gateway to a later minor version, check its release notes for changes to
`llm.virtualModels[].routing.callout`, `/v1/models` and API key metadata, and run the verification of the gateway
quick start." `cmd/server/docs_consistency_test.go` checks the section and the version.

### D7 Documentation (decided)

- `SETUP.md`: new top section "Choose a mode" (one table: gateway vs proxy, what runs where, when to choose which,
  `ROUTING_MODE` and the default rule of D2); "Gateway mode (recommended)": prerequisites (agentgateway v1.8.1 with
  concrete `llm.models`), PiPiMink settings (`ROUTING_MODE=gateway`, `ROUTER_TOKEN`, the `agentgateway` provider with
  `PIPIMINK_GATEWAY_KEY`, link to the P2 example), console setup wizard or API, tagging and benchmarks through the
  gateway, profiles, generating and applying the snippet (gateway variable `PIPIMINK_ROUTER_TOKEN`), verification (a
  `model: "auto"` request through the gateway answered by the chosen model; with PiPiMink stopped the fallback model
  answers within the gateway timeout; the Gateway page shows decisions), the silent-fallback check, the measured decision
  latency from P1; it links the detailed P1 to P3 sections, which stay. "Proxy mode": the existing provider-based setup
  sections moved under this heading unchanged. "Upgrading to 2.0": the mode stays `proxy` with a notice and should be
  set explicitly; migrations 2 to 4 are additive and run at start (or `pipimink migrate` with
  `DATABASE_MIGRATE_ON_START=false`); rollback to 0.8.x is possible (new tables and columns are ignored; models removed
  upstream count as enabled again; callout rows enter the old analytics); new variable names (`ROUTER_TOKEN`,
  `ROUTER_PROFILES_FILE`, `ROUTER_DECISION_BUDGET`, `ROUTER_LLM_TIEBREAK`, `GATEWAY_CATALOG_REFRESH_INTERVAL`,
  `GATEWAY_CATALOG_EXCLUDE`, `ROUTING_MODE`); the new provider type; the `MODEL_SELECTION_PROVIDER` default with a
  gateway provider; the gateway-mode `409`; the console changes.
- `README.md`: "The Core Idea" and "How It Works" describe the gateway path first (the issue's architecture as a Mermaid
  flowchart: clients → agentgateway → callout to PiPiMink → provider) and proxy mode second; "Exposed APIs" adds
  `POST /v1/route` and the admin routing and gateway endpoints; "Quick Start" points to "Choose a mode".
- `.env.example`: `ROUTING_MODE` with a comment, no value.
- `CHANGELOG.md`: the `[Unreleased]` entries of P1 to P4 move under `## [2.0.0] — Gateway Routing & Console 2.0`,
  grouped Added, Changed, Security, Upgrade notes (with the **BREAKING** line for new installations and the `409`);
  `[Unreleased]` stays as an empty heading above it.
- Version: `web/console/package.json` `"version": "2.0.0"` (lockfile through `npm install --package-lock-only`),
  `main.go` `// @version 2.0.0`, regenerated `docs/`.

### D8 Release checklist (owner; not part of the build)

1. All 2.0 changes merged, `ci-ok` green on the merge commit of M2, `openspec validate --all --strict` passes, the
   earlier changes archived.
2. Upgrade check: start the M2 image on a copy of a 0.8.x database with models: migrations 2 to 4 apply once, the log
   shows the `default-existing` notice, proxy chat works; start 0.8.1 again on the migrated database: it serves.
3. Gateway end-to-end check with agentgateway v1.8.1 (as in the P0 spike, with the generated snippet): `auto` answered by
   the chosen model, fallback with PiPiMink stopped, the Gateway page shows the decisions, no prompt text in the log.
4. Manual accessibility checks of `console-2` (its Handoff) done, findings fixed.
5. Tag `v2.0.0` on the merge commit (owner); the release workflow builds `linux/amd64` and `linux/arm64`.
6. Verify the image: `cosign verify` with the identity of `release.yml` and `docker buildx imagetools inspect` for SBOM
   and provenance per platform (spec `release-artifacts`); the GitHub release notes equal the `## [2.0.0]` section.
7. Upload the social preview (`brand-2` Handoff) if not done.

### D9 Acceptance matrix of issue #152 (decided)

| Criterion | Evidence |
| --- | --- |
| `auto` answered by the model PiPiMink chose | P1 contract tests; D8 step 3 (owner) |
| Fallback within the gateway timeout when PiPiMink is down or slow | P1 budget tests; spike T7 to T10; D8 step 3 |
| Decision p95 documented and below the budget | P1 task 5.6 benchmark in `SETUP.md` |
| No prompt text in logs or database for callouts | P1 and P3 log-privacy tests |
| Model list equals the gateway's `/v1/models` plus removed status | P2 sync and status tests |
| Proxy mode passes its existing tests unchanged | P1 to P3 and this change's unchanged-test checks |
| Console 2.0 designed and passing accessibility checks | `console-2` approval line, its tests, D8 step 4 |

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `internal/config/routing_mode_test.go` (new) | values, load error, registry entry, reserved name |
| `cmd/server/routing_mode_test.go` (new) | D2 table, D3 lines, gate on five endpoints, other endpoints, runtime switch with `-race` |
| `cmd/server/status_handler_routing_test.go` (new) | four status fields |
| `cmd/server/docs_consistency_test.go` (new) | `SETUP.md` sections and version constant |
| `cmd/server/version_consistency_test.go` (new) | version numbers and drift fixture |
| `internal/database/migrations/forward_only_test.go` (new) | migrations and destructive fixtures in `internal/database/migrations/testdata/` |

## Owner decisions (plan gate)

The specs are written for the recommended option of each.

- **Q1 Proxy endpoints in gateway mode**: (A, recommended) answer `409 routing_mode_gateway` on the five chat endpoints;
  (B) keep every endpoint in both modes; the mode only selects defaults, the wizard path and start-up checks.
- **Q2 Unset mode**: (A, recommended) the D2 heuristic (existing installations stay proxy, new ones start in gateway);
  (B) unset always means `proxy` in 2.0; gateway mode only when set explicitly or by the wizard (no breaking default).
- **Q3 Compatibility statement**: (A, recommended) tested with v1.8.1, other v1.8.x expected to work, earlier versions
  unsupported; (B) exactly v1.8.1 supported.

## Risks / Trade-offs

- [A new installation that follows old instructions gets `409` on chat] → the start-up line, the status, the console
  wizard and the `409` message name the fix; upgrade notes mark it **BREAKING**; Q2 B avoids it.
- [Heuristic misjudges an installation] → an explicit `ROUTING_MODE` always wins; the source is shown in the status and
  the log.
- [Runtime switch races with requests] → atomic state; the switch test runs with `-race`.
- [Version test couples three files] → intended; a release bump changes them together.
- [Gateway behaviour beyond the spike, newer gateway versions] → compatibility statement, owner end-to-end check.

## Migration Plan

Upgrade: deploy the 2.0.0 image; migrations 2 to 4 run at start (additive); an existing installation keeps proxy mode
with a notice until `ROUTING_MODE` is set. Rollback: 0.8.1 image on the migrated database (see "Upgrading to 2.0").

## PR text

```markdown
Title: docs(openspec): plan release-2-0 (plan only)

## Description

Plan-only OpenSpec change `release-2-0`, phase P5 of #152: `ROUTING_MODE` (gateway | proxy) with a default that keeps
existing installations in proxy mode (start-up notice) and starts new ones in gateway mode, gateway mode closing the
proxy chat endpoints with 409, the mode in the status and switchable at runtime; SETUP and README for gateway mode,
upgrade notes, a tested-version statement for agentgateway (reference v1.8.1), version 2.0.0 kept consistent by a test,
a forward-only migration guard, the CHANGELOG section and the owner's release checklist. Depends on all earlier 2.0
changes. Implementation is a later, separately run autonomous build; the release is the owner's. No code.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none in this PR (planned: status fields; 409 on proxy chat endpoints in gateway mode; Swagger 2.0.0)
- Environment variable names: none in this PR (planned: ROUTING_MODE)
- providers.json fields: none
- Docker image: none

## How Was This Tested?

openspec validate --all --strict; markdownlint; public text check and secret grep print 0.
```
