# Proposal: console-2 (plan only, design first)

## Why

Issue #152 makes the AI gateway the default data plane and PiPiMink the decision service behind it (P1 to P3). The
console still describes PiPiMink as a proxy: it has no place for the gateway connection, the gateway catalog, the
health of the decision endpoint, routing profiles, per-client defaults or the gateway configuration snippet; the Models
page cannot show models removed upstream; the routing log cannot tell callout decisions from proxy decisions; and the
setup wizard only knows direct providers. Console 2.0 redesigns the console on top of the new brand (P4a `brand-2`)
and the P1 to P3 APIs, with WCAG 2.2 AA as acceptance criterion.

**The design step is not part of the autonomous build.** The screens are designed in Penpot first through the
repository's `design-iteration` skill (owner-attended, library grant, `reviewer` and `a11y-reviewer` per round, owner
`design: approved <frame ids>`), and this change is updated with the approved frame ids. Only then does the later,
separately run autonomous build project implement the console from this change; its backend milestone M0 has no UI and
may be built before the design is approved.

## What Changes

- **New section Gateway** (`/console/gateway`): connection and catalog status (provider, last refresh, error code in
  words, counts, not-discoverable entries with a hint, excluded names, catalog issues, refresh); decision endpoint
  health (decisions, default rate by cause, router connection, p50 and p95 decision time, decisions served since start,
  rejections, a warning with a comparison hint when no decision arrived in the window); a setup checklist that finishes
  an interrupted gateway setup; the gateway snippet generator. In gateway mode the console opens on this page.
- **New section Routing** (`/console/routing`): profiles (list, create, edit, delete with references), default profile,
  client and user defaults, model cost tiers, decision preview, import and export.
- **Models**: gateway-backed catalog with source, status in words (active, removed upstream with date, disabled,
  untagged), benchmark coverage and cost tier.
- **Routing decisions** (Analytics): source (`gateway-callout` or `proxy`) with a filter, profile, client and default
  cause.
- **Setup wizard**: a mode step (gateway recommended and preselected unless the status reports proxy mode, proxy
  optional), the gateway path (connect the gateway, PiPiMink's gateway key, discovery and catalog result, two router
  tokens shown once, tagging, first profile `auto`, snippet, then the restart and the start of the router), the existing
  proxy path.
- **Existing sections** (Providers, Config, Settings, Users, Login, shell) adapted to the new design without behaviour
  changes.
- **Backend for the screens (M0)**: `GET /admin/gateway/health?window=` and an optional `source` filter on
  `GET /admin/analytics/routing-decisions`.
- **Design OS**: new section files `gateway` and `routing-profiles`, updated shell, models, analytics and setup files.
- **Accessibility**: WCAG 2.2 AA for every new and changed screen: checked per design round by `a11y-reviewer`, in the
  build by the existing Design OS scan (contrast, focus outline, target size, fixed widths), Vitest tests (names,
  labels, keyboard, live regions, no colour-only state) and an automated rule check (owner question Q1), plus manual
  checks before the release.

## Capabilities

### New Capabilities

- `console-2`: the Gateway and Routing sections, the gateway-backed Models and Routing decisions views, the 2.0 setup
  wizard, the two backend endpoints they need, and the design gate of the UI milestones.

### Modified Capabilities

- `design-os`: the console routes and sections gain `gateway` and `routing` / `routing-profiles`; the component and
  frame counts follow the approved design.
- `console-accessibility`: requirements for the new screens (automated rule check, status messages of gateway and
  routing actions, keyboard-reachable snippet, state in words, field errors from API paths, preview result); the
  navigation names, page roles, dialogs, tab bars and setup steps of existing requirements gain the new screens.

## Impact

- This change: planning artifacts only (an update after the design adds the approved frame ids and the library line).
- Later build: `cmd/server/gateway_health_handlers.go` (new), `cmd/server/analytics_handlers.go`,
  `internal/database/database.go` (health aggregates, source filter), `cmd/server/router_sync_handlers.go` (reads
  the kept router heartbeats), `web/console/src/App.tsx`, `components/shell/*`, new
  `components/gateway/`, `components/routing-profiles/`, `pages/GatewayPage.tsx`, `pages/RoutingPage.tsx`, changes in
  `components/model-dashboard/`, `components/analytics/`, `pages/SetupPage.tsx` and the other pages per the frames, new
  `api/gateway.ts`, `api/routing.ts`, `types/gateway.ts`, `types/routing-profiles.ts`, `design-os.test.ts` (route map),
  `product/sections/gateway/spec.md`, `product/sections/routing-profiles/spec.md` (new), `product/shell/spec.md`,
  `product/sections/model-dashboard/spec.md`, `analytics/spec.md`, `setup/spec.md`, `product/design-system/*` when
  tokens change, `docs/` (Swagger), `SETUP.md` (console sections), `CHANGELOG.md`, tests next to each.
- Database schema: none (reads existing columns; no migration).
- HTTP API: new `GET /admin/gateway/health`; `GET /admin/analytics/routing-decisions` accepts `source` (additive).
- Environment variable names: none. `providers.json` fields: none. Docker image: none beyond the embedded console.
- Console: new look and two new sections (the point of this change), designed in Penpot first.
- Dependencies: `axe-core` as a console dev dependency (owner question Q1); `@playwright/test` as a console dev
  dependency for the UI acceptance checks (plan gate of `df-readiness`), with Playwright and Chromium in the Dark
  Factory sandbox image (first task of M1).

## Out of scope

- The design step itself in the build; Penpot work by any agent other than `ux-designer`.
- Gateway telemetry ingestion (the console only explains how to compare decisions with gateway traffic), writing
  gateway configuration, changing `ROUTING_MODE` semantics (P5 `release-2-0` defines them; the wizard only sets the
  value), new routing behaviour, a browser end-to-end test framework beyond the Playwright UI acceptance checks of the DF build,
  translations.
