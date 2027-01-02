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
SQL migrations 2 to 6; `CHANGELOG.md` with `[Unreleased]` entries of P1 to P4; console `package.json` version `0.8.1`,
Swagger `@version 1.0` in `main.go`; the release workflow builds `linux/amd64` and `linux/arm64`, signs with cosign and
takes the notes from the `## [<version>]` section.

## Goals / Non-Goals

**Goals:** no existing installation changes behaviour on upgrade; a new installation starts in the recommended shape;
both modes keep every PiPiMink endpoint, so PiPiMink's own routing stays available everywhere (owner decision Q1 B); the
mode is visible and switchable and sets the recommended path, the console's emphasis and the start-up checks; upgrade
and gateway documentation is complete and checked; one version number; the owner has a checklist for the tag.

**Non-Goals:** performing the release, CI end-to-end with a gateway, deployment files (see proposal, Out of scope).

## Decisions

### D1 Milestones (decided)

**M1** routing mode: configuration, setting, resolution, notice, status (sections 2 to 4 of tasks). **M2**
release: docs, compatibility constant and test, forward-only guard, version numbers, changelog (sections 5 to 7). One PR
each.

### D2 Mode resolution (normative)

- `Config.RoutingMode string` from `ROUTING_MODE` (`""`, `gateway`, `proxy`; other → load error).
- Settings registry entry: key `ROUTING_MODE`, category `routing`, type `text`, label "Routing mode", description
  "gateway (recommended): clients send chat requests to an AI gateway and PiPiMink decides the model for it. proxy:
  clients send chat requests to PiPiMink, which forwards them itself. Both modes keep every endpoint.", validation
  pattern `^(gateway|proxy)$`; `SetSettingValue` sets `cfg.RoutingMode` and rejects other
  values. Being in the registry makes the name reserved for the vault (existing `ValidateKeyName` rule).
- The server holds the effective mode and source in an `atomic.Pointer[routingModeState]`
  (`{Mode, Source string}`); `NewServer` initialises it from `cfg.RoutingMode` with source `env`, or `proxy` with
  source `default-existing` when empty (so test servers built without `Run` are proxy servers); `Run` resolves it after
  migrations and the initial `loadModelsFromDatabase` with `resolveRoutingMode(cfg, directModels,
  providersFileExists, providers)`:

  1. `cfg.RoutingMode != ""` → that mode, `env`.
  2. `directModels`: the model collection holds a model whose `Source` is not the name of an `agentgateway` provider
     of the providers file → `proxy`, `default-existing`. Models of the gateway catalog (P2) do not count, so a
     gateway-only instance stays in gateway mode after its first catalog refresh and restart.
  3. providers file exists and lists a provider with `type` other than `agentgateway` (enabled or not) → `proxy`,
     `default-existing`.
  4. no providers file and `OPENAI_API_KEY` non-empty → `proxy`, `default-existing`.
  5. otherwise → `gateway`, `default-new`.

- The settings PATCH handler stores the new state (source `env`) after a successful write.
- Table test (`cmd/server/routing_mode_test.go`):

| `ROUTING_MODE` | models in DB | providers file | `OPENAI_API_KEY` | Mode, source |
| --- | --- | --- | --- | --- |
| `gateway` | direct-source | direct provider | set | `gateway`, `env` |
| `proxy` | none | none | unset | `proxy`, `env` |
| unset | direct-source | none | unset | `proxy`, `default-existing` |
| unset | none | `openai-compatible` provider | unset | `proxy`, `default-existing` |
| unset | none | none | set | `proxy`, `default-existing` |
| unset | none | only an `agentgateway` provider | set | `gateway`, `default-new` |
| unset | gateway-source only | only an `agentgateway` provider | unset | `gateway`, `default-new` |
| unset | none | none | unset | `gateway`, `default-new` |

### D3 Start-up lines (normative)

One line, by source:

- `env`: `Routing mode: <mode> (ROUTING_MODE)`
- `default-existing`: `Routing mode: proxy (ROUTING_MODE not set; existing installation detected). Set ROUTING_MODE=proxy to keep this mode or ROUTING_MODE=gateway to switch.`
- `default-new`: `Routing mode: gateway (ROUTING_MODE not set; new installation).`

In gateway mode, additionally: `Routing mode gateway: ROUTER_SYNC_TOKEN is not set; no router can connect.` and
`Routing mode gateway: no agentgateway provider is enabled; the model catalog comes from other providers.` when they
apply. None of the lines names a value.

### D4 Both modes keep every endpoint (normative; owner decision Q1 B)

The mode changes no route and no handler: `/chat`, `/v1/chat/completions`, `/v1/models`, the Ollama API, `GET
/router/snapshot` and every admin endpoint behave the same in both modes, so PiPiMink's own routing (proxy chat with the
legacy selector or profiles, P3) stays available next to the gateway path. The effective mode is read only by the
start-up lines (D3), `GET /admin/status` (D5) and the console: its landing page and the wizard's preselected path
(`console-2`). New `cmd/server/routing_mode.go` holds `resolveRoutingMode`, the state and the start-up lines; no request
path reads the state. A test (`cmd/server/routing_mode_test.go`) posts the same chat request to the five chat
endpoints (`/chat`, `/v1/chat/completions`, `/api/chat`, `/api/generate`, `/api/embeddings`) with a mocked selector and
provider in both modes and compares status, body and selector calls.

### D5 Status (decided)

`adminStatusResponse` gains `RoutingMode string` (`routingMode`), `RoutingModeSource string` (`routingModeSource`),
`RouterConfigured bool` (`routerConfigured` = `ROUTER_SYNC_TOKEN` non-empty) and `GatewayConfigured bool`
(`gatewayConfigured` = an enabled `agentgateway` provider). The endpoint stays public; these are an enum and booleans.

### D6 Compatibility statement (decided; owner question Q3)

`internal/routingdoc/version.go`: `const AgentgatewayReferenceVersion = "v1.8.1"`; the P3 snippet generator's
`agentgateway` field and header comment use it (a refactor of the literal, no output change). `SETUP.md` "Supported
agentgateway versions": "PiPiMink 2.0 is tested with agentgateway v1.8.1. Other v1.8.x releases are expected to work.
Earlier versions are not supported (the virtual-model callout with `failureMode`, `backendAuth` and `cache` is
required). Before upgrading the gateway to a later minor version, check its release notes for changes to
`llm.virtualModels[].routing.callout`, `/v1/models` and API key metadata, and run the verification of the gateway
quick start." `cmd/server/docs_consistency_test.go` checks the section and the version.

### D7 Documentation (decided)

- `SETUP.md`: new top section "Choose a mode" (one table: gateway vs proxy, what runs where, when to choose which,
  `ROUTING_MODE` and the default rule of D2; both modes keep every endpoint, the mode sets the recommended path, the
  console's landing page and wizard, and the start-up checks; with a gateway provider set `REQUIRE_AUTH_FOR_CHAT=true`,
  because the proxy chat endpoints stay open); "Gateway mode (recommended)": prerequisites (agentgateway v1.8.1 with
  concrete `llm.models`), PiPiMink settings (`ROUTING_MODE=gateway`, `ROUTER_SYNC_TOKEN`, the `agentgateway` provider
  with `PIPIMINK_GATEWAY_KEY`, link to the P2 example), the router (image, `ROUTER_TOKEN`, `ROUTER_SYNC_TOKEN`,
  `ROUTER_MANAGEMENT_URL`, snapshot volume), console setup wizard or API, tagging and benchmarks through the gateway,
  profiles, generating and applying the snippet (gateway variable `PIPIMINK_ROUTER_TOKEN`), verification (a `model:
  "auto"` request through the gateway answered by the chosen model; with the router stopped the fallback model answers
  within the gateway timeout; with only PiPiMink's Go service stopped `auto` still works; the Gateway page shows
  decisions), the silent-fallback check, the measured decision latency from P1; it links the detailed P1 to P3 sections,
  which stay. "Proxy mode": the existing provider-based setup sections moved under this heading unchanged. "Upgrading to
  2.0": the mode stays `proxy` with a notice and should be set explicitly; migrations 2 to 6 are additive and run at
  start (or `pipimink migrate` with `DATABASE_MIGRATE_ON_START=false`); rollback to 0.8.x is possible (new tables and
  columns are ignored; models removed upstream count as enabled again; callout rows enter the old analytics); upgrade
  order: the router first, then PiPiMink, rollback in reverse; new variable names of PiPiMink (`ROUTER_SYNC_TOKEN`,
  `ROUTER_SYNC_TOKEN_PREVIOUS`, `ROUTER_PROFILES_FILE`, `ROUTER_DECISION_BUDGET`, `ROUTER_URL`,
  `GATEWAY_CATALOG_REFRESH_INTERVAL`, `GATEWAY_CATALOG_EXCLUDE`, `ROUTING_MODE`); the new provider type; the
  `MODEL_SELECTION_PROVIDER` default with a gateway provider; the console changes. Nothing breaks on upgrade: every
  endpoint stays in both modes.
- `README.md`: "The Core Idea" and "How It Works" describe the gateway path first (the issue's architecture as a Mermaid
  flowchart: clients → agentgateway → callout to PiPiMink's router → provider; the Go service
  feeds the router) and proxy mode second; "Exposed APIs" adds
  `POST /v1/route` and the admin routing and gateway endpoints; "Quick Start" points to "Choose a mode".
- `.env.example`: `ROUTING_MODE` with a comment, no value.
- `CHANGELOG.md`: the `[Unreleased]` entries of P1 to P4 move under `## [2.0.0] — Gateway Routing & Console 2.0`,
  grouped Added, Changed, Security, Upgrade notes (a new installation without `ROUTING_MODE` starts in gateway mode;
  no endpoint changes); `[Unreleased]` stays as an empty heading above it.
- Version: `web/console/package.json` `"version": "2.0.0"` (lockfile through `npm install --package-lock-only`),
  `main.go` `// @version 2.0.0`, regenerated `docs/`; `router/Cargo.toml` and `Cargo.lock` `2.0.0` (one tag, two
  images). All in one commit, so the version test never sees a half-changed state. A `package.json` at the repository
  root is a guardrail path: none exists today; if there is one by then, or the push check rejects the console manifest,
  the owner changes that manifest and its lockfile first (Handoff).

### D8 Release checklist (owner; not part of the build)

1. All 2.0 changes merged, `ci-ok` green on the merge commit of M2, `openspec validate --all --strict` passes, the
   earlier changes archived.
2. Upgrade check: start the M2 image on a copy of a 0.8.x database with models: migrations 2 to 6 apply once, the log
   shows the `default-existing` notice, proxy chat works; start 0.8.1 again on the migrated database: it serves.
3. Gateway end-to-end check with agentgateway v1.8.1 (as in the P0 spike, with the generated snippet): `auto` answered
   by the chosen model, fallback with the router stopped, `auto` still answered with only the Go service stopped, the
   Gateway page shows the decisions, no prompt text in the log. With two virtual models a cached decision of one is not
   reused for the other (mandatory, `routing-profiles` Handoff). A removed default model gives the fallback or an error.
4. Manual accessibility checks of `console-2` (its Handoff) done, findings fixed.
5. Tag `v2.0.0` on the merge commit (owner); the release workflow builds PiPiMink and the router for `linux/amd64` and
   `linux/arm64` (its router part is Handoff H3 of P1 and must be merged before).
6. Verify both images: `cosign verify` with the identity of `release.yml` and `docker buildx imagetools inspect` for
   SBOM and provenance per platform (spec `release-artifacts`); the GitHub release notes equal the `## [2.0.0]` section.
7. Upload the social preview (`brand-2` Handoff) if not done.

### D9 Acceptance matrix of issue #152 (decided)

| Criterion | Evidence |
| --- | --- |
| `auto` answered by the model PiPiMink's router chose | P1 route tests; D8 step 3 (owner) |
| Fallback within the gateway timeout when the router is down or slow | P1 budget tests; spike T7 to T10; D8 step 3 |
| Decision p95 documented and below the budget | `scripts/router-check.sh --http` (P1 D8 and task 3.6), values in `SETUP.md` |
| No prompt text in logs or database for callouts | P1 and P3 log-privacy tests |
| Model list equals the gateway's `/v1/models` plus removed status | P2 sync and status tests |
| Proxy mode passes its existing tests unchanged | P1 to P3 and this change's unchanged-test checks |
| Console 2.0 designed and passing accessibility checks | `console-2` approval line, its tests, D8 step 4 |

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `internal/config/routing_mode_test.go` (new) | values, load error, registry entry, reserved name |
| `cmd/server/routing_mode_test.go` (new) | D2 table incl. gateway-source models, D3 lines, five chat endpoints and `GET /router/snapshot` equal in both modes, runtime switch with `-race` |
| `cmd/server/status_handler_routing_test.go` (new) | four status fields |
| `cmd/server/docs_consistency_test.go` (new) | `SETUP.md` sections and version constant |
| `cmd/server/version_consistency_test.go` (new) | version numbers and drift fixture |
| `internal/database/migrations/forward_only_test.go` (new) | migrations and destructive fixtures in `internal/database/migrations/testdata/` |

## Owner decisions (plan gate)

The specs are written for the owner's answers (see "Approval"): Q1 B, Q2 A, Q3 A.

- **Q1 Proxy endpoints in gateway mode**: (A, first recommendation) answer `409 routing_mode_gateway` on the five chat
  endpoints; (B, owner's choice) keep every endpoint in both modes; the mode only selects defaults, the wizard path and
  start-up checks.
- **Q2 Unset mode**: (A, recommended) the D2 heuristic (existing installations stay proxy, new ones start in gateway);
  (B) unset always means `proxy` in 2.0; gateway mode only when set explicitly or by the wizard (no breaking default).
- **Q3 Compatibility statement**: (A, recommended) tested with v1.8.1, other v1.8.x expected to work, earlier versions
  unsupported; (B) exactly v1.8.1 supported.

## Risks / Trade-offs

- [Gateway mode does not keep PiPiMink out of the token path: clients may still call the proxy chat endpoints] →
  deliberate (owner Q1 B: PiPiMink's own routing stays); the console and SETUP point clients to the gateway; with a
  gateway provider the P2 start-up warning and SETUP recommend `REQUIRE_AUTH_FOR_CHAT=true`.
- [Heuristic misjudges an installation] → an explicit `ROUTING_MODE` always wins; the source is shown in the status and
  the log.
- [Runtime switch races with requests] → atomic state; the switch test runs with `-race`.
- [Version test couples three files] → intended; a release bump changes them together.
- [Gateway behaviour beyond the spike, newer gateway versions] → compatibility statement, owner end-to-end check.

## Approval

- Plan gate (orchestrator recommendation 2026-12-10T12:06Z, confirmed by the owner 2026-12-10T12:24Z): Q1 B: every existing PiPiMink
  endpoint, the proxy chat endpoints included, stays active in both modes; `ROUTING_MODE` only sets the default path,
  the setup wizard and the console's emphasis, because PiPiMink's own routing must remain. Q2 A: detect existing
  installations. Q3 A: agentgateway v1.8.x supported, v1.8.1 tested.
- Plan review round 1 folded in: gateway-catalog models do not make an instance "existing" (D2), the `409` gate removed
  (D4), latency evidence from the P1 latency test (D9).
- Re-plan for the Rust router (`router-decision-api`): the answers stay; changed are the variable names, the router
  image in the release, the router's version number, the upgrade order and the evidence rows of D9.
- Plan review round 2 folded in: version order and owner step (D7), the router's endpoint out of the Go mode test, the
  cache check mandatory (D8).

## Migration Plan

Upgrade: deploy the 2.0.0 router image first where one runs, then the 2.0.0 image; migrations 2 to 6 run at start
(additive); an existing installation keeps proxy mode with a notice until `ROUTING_MODE` is set. Rollback: 0.8.1 image
on the migrated database (see "Upgrading to 2.0").

## PR text

```markdown
Title: docs(openspec): plan release-2-0 (plan only)

## Description

Plan-only OpenSpec change `release-2-0`, phase P5 of #152: `ROUTING_MODE` (gateway | proxy) with a default that keeps
existing installations in proxy mode (start-up notice) and starts new ones in gateway mode, every endpoint kept in
both modes (the mode sets the recommended path, the console's landing page and wizard and the start-up checks), the
mode in the status and switchable at runtime; SETUP and README for gateway mode,
upgrade notes, a tested-version statement for agentgateway (reference v1.8.1), version 2.0.0 kept consistent by a test,
a forward-only migration guard, the CHANGELOG section and the owner's release checklist. Depends on all earlier 2.0
changes. Implementation is a later, separately run autonomous build; the release is the owner's. No code.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none in this PR (planned: status fields; Swagger 2.0.0; no endpoint changes with the mode)
- Environment variable names: none in this PR (planned: ROUTING_MODE)
- providers.json fields: none
- Docker image: none

## How Was This Tested?

openspec validate --all --strict; markdownlint; public text check and secret grep print 0.
```
