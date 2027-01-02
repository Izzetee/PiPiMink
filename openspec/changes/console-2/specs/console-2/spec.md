# Spec Delta: console-2

## Purpose

Defines the behaviour of console 2.0 for the gateway setup: the Gateway and Routing sections, the gateway-backed Models
and Routing decisions views, the setup wizard with gateway mode, the backend endpoints these screens read, and the
design gate of the UI build. Look and layout follow the approved Penpot frames named in this change's design.

## ADDED Requirements

### Requirement: Approved frames before the UI build

The UI milestones SHALL start only when this change's `design.md` holds a line `design: approved <frame ids>` given by
the owner after a `design-iteration` run with `a11y-reviewer` in every round and the approval update has set the counts
of the `design-os` delta, and SHALL build the screens of those frames. The backend milestone M0 SHALL not wait for the
design.

#### Scenario: Gate check

- **WHEN** a UI milestone starts
- **THEN** after `git fetch origin main`, `git show origin/main:openspec/changes/console-2/design.md | grep -c '^design:
  approved '` prints `1` and `git show origin/main:openspec/changes/console-2/specs/design-os/spec.md | grep -cE
  '<(components|frames|reuse)>'` prints `0`, and `git log origin/main --format='%ae%n%B' -G'^design: approved ' --
  openspec/changes/console-2/design.md` lists at least one commit while `grep -c '@dark-factory\.localhost'` on that
  output prints `0` (a line that came in through a DF pull request carries persona trailers and fails the gate); the
  gate reads `origin/main`, not the working tree; otherwise it stops with `BLOCKED`

### Requirement: Gateway health endpoint

`GET /admin/gateway/health?window=15m|1h|24h` (admin, default `1h`) SHALL answer, for callout decisions in the window,
their count, defaults by cause and default rate, p50 and p95 decision time, the last decision time, from the routers'
heartbeats the connected instances, decisions served, rejections by reason and not-allowed profile requests since start,
and `noDecisionsInWindow` (router configured, no decision). Any other window SHALL answer `400`.

#### Scenario: Health from rows

- **WHEN** the window holds 4 callout rows (one with fallback reason `budget`, decision times 2, 4, 6, 100 ms) and 3
  proxy rows
- **THEN** the answer has `decisions` 4, `defaults.budget` 1, `defaultRate` 0.25, `decisionTimeMs.p50` 5 and
  `decisionTimeMs.p95` 85.9 (continuous percentiles, one decimal) (`internal/database/gateway_health_live_test.go`)

#### Scenario: Silent gateway

- **WHEN** `ROUTER_SYNC_TOKEN` is set and no callout row lies in the window
- **THEN** `noDecisionsInWindow` is true, the counts are 0 and the times are 0 (`cmd/server/gateway_health_test.go`)

#### Scenario: Router connection

- **WHEN** two router instances have sent heartbeats with 5 and 7 served decisions, and later both are silent for more
  than 10 minutes
- **THEN** the first answer has `router.instances` 2 and `servedSinceStart` 12, the second 0 and 0
  (`cmd/server/gateway_health_test.go`, test clock)

#### Scenario: Bad window

- **WHEN** the window is `2h`
- **THEN** the answer is `400 {"error":"invalid_parameter","parameter":"window"}`

### Requirement: Routing decisions filter

`GET /admin/analytics/routing-decisions` SHALL accept `source` `gateway-callout` or `proxy` and then list and count only
those rows; without it the list SHALL be unchanged; another value SHALL answer `400`.

#### Scenario: Filter by source

- **WHEN** an admin lists with `source=gateway-callout` over 2 callout and 3 proxy rows
- **THEN** the answer lists 2 rows and a total of 2 (`internal/database/analytics_live_test.go`,
  `cmd/server/gateway_health_test.go`)

### Requirement: Navigation

The shell SHALL offer the items Gateway (`/console/gateway`) and Routing (`/console/routing`) in addition to the
existing six, each with an icon and a visible or tooltip label. The root and unknown paths SHALL lead to Gateway when
`GET /admin/status` reports `routingMode` `gateway`, and to Models otherwise (also while the field is absent).

#### Scenario: New items

- **WHEN** the shell renders for a signed-in admin
- **THEN** the navigation landmark holds links named Gateway and Routing that open their pages
  (`web/console/src/components/shell/AppShell.test.tsx`)

#### Scenario: Landing page by mode

- **WHEN** `/console/` opens with a status of `routingMode` `gateway`, then `proxy`, then without the field
- **THEN** the Gateway page, then the Models page, then the Models page is shown (`web/console/src/App.test.tsx`)

### Requirement: Gateway connection and catalog view

The Gateway page SHALL show whether a gateway provider is configured, its name, last refresh and success times, the
last error as text for each error code, the catalog counts, the not-discoverable entries with a hint to list concrete
models, the excluded names and the catalog issues, and SHALL refresh through `POST /models/discover` with an announced
result.

#### Scenario: Not configured

- **WHEN** the catalog status has `configured` false
- **THEN** the page says no gateway is configured and links to the setup wizard's gateway path or the docs
  (`web/console/src/pages/GatewayPage.test.tsx`)

#### Scenario: Error and hints

- **WHEN** the status has `lastError` `http_status` with 401, one not-discoverable entry and one
  `default_model_not_in_catalog` issue
- **THEN** the page shows a text naming the HTTP status 401, the entry with the hint, and the issue naming profile and
  model

#### Scenario: Refresh

- **WHEN** the admin activates the refresh button and discovery succeeds
- **THEN** a status message announces the result and the status is reloaded

### Requirement: Gateway setup checklist

While a part of the gateway path is missing, the Gateway page SHALL show a checklist with each part's state in words and
its action: gateway provider, catalog models, router tokens (action: the wizard's token generator), router connection,
tagged gateway models, default profile and snippet, so a setup interrupted by a restart can be finished without the
first-run wizard.

#### Scenario: After a restart

- **WHEN** the catalog status is configured with active models, the health answer has `routerConfigured` false, and no
  default profile exists
- **THEN** the checklist shows "Router tokens: not set" with a button "Generate router tokens", "Default profile: not
  set" with a link to the Routing page, and the done parts say "done" (`web/console/src/pages/GatewayPage.test.tsx`)

### Requirement: Decision health view

The Gateway page SHALL show the health endpoint's values for a selectable window as text or in a table with headers (a
chart MAY add to them, with series told apart by more than colour and graphic parts at 3:1) and, when
`noDecisionsInWindow` is true, a warning that explains how to compare `pipimink_router_decisions_total` with the
gateway's traffic for the virtual model (`agw.ai.original_model`), as the gateway logs callout failures only at debug
level.

#### Scenario: Warning

- **WHEN** the health answer has `noDecisionsInWindow` true
- **THEN** the warning names both signals and is a status message, not only a colour (`GatewayPage.test.tsx`)

#### Scenario: Values in a table

- **WHEN** the health answer of design D3 is shown
- **THEN** decisions, each default cause, router connection, default rate, p50, p95, served and each rejection count are
  cells of a table whose cells have row or column headers

### Requirement: Snippet generator view

The Gateway page SHALL offer the snippet generator's parameters as labelled fields, show the returned YAML in a named,
keyboard-scrollable region with a copy button whose result is announced, list the warnings in words, and show a `400`
`parameter` error at the matching field.

#### Scenario: Generate and copy

- **WHEN** the admin selects profiles `auto` and `auto-coding` and generates
- **THEN** the request carries `profile=auto&profile=auto-coding`, the YAML is shown, and after copy a status message
  says it was copied (`web/console/src/components/gateway/SnippetGenerator.test.tsx`)

#### Scenario: Parameter error

- **WHEN** the API answers `400 {"error":"invalid_parameter","parameter":"timeout"}`
- **THEN** the timeout field is marked invalid and its error text is linked to it

### Requirement: Routing profiles view

The Routing page SHALL list profiles with the default marked in text, and SHALL create, edit and delete them with every
profile field, showing an `invalid_profile` error at the field its `field` path names and, for a `409 in_use` answer,
the referencing subjects or the default.

#### Scenario: Edit and save

- **WHEN** the admin edits profile `auto`'s weights and saves
- **THEN** `PUT /admin/routing/profiles/auto` carries the new weights and a status message announces the save
  (`web/console/src/components/routing-profiles/ProfileEditor.test.tsx`)

#### Scenario: Field error

- **WHEN** the API answers `{"error":"invalid_profile","field":"profiles.auto.default_model","message":"must be one of models"}`
- **THEN** the default model field is marked invalid with that message

#### Scenario: Delete in use

- **WHEN** the admin confirms deleting a profile in the "Delete profile" alert dialog and the API answers `409` with a
  client reference
- **THEN** the dialog closes, an element with the alert role names the client, the profile stays in the list, and
  focus is on the profile's delete button (`web/console/src/components/routing-profiles/ProfileList.test.tsx`)

### Requirement: Subjects, costs, preview, import and export views

The Routing page SHALL manage client and user defaults (with allowed profiles), the default profile and the model cost
tiers, run a preview for a sample prompt showing profile, resolution, category, outcome, model and every candidate's
scores, and import (replace or merge) and export the routing document.

#### Scenario: Preview

- **WHEN** the admin previews a prompt for client `chat-ui`
- **THEN** the result names profile, `resolvedBy`, category, outcome and model, lists the candidates in a table with
  headers, and is announced (`web/console/src/components/routing-profiles/Preview.test.tsx`)

#### Scenario: Import replace needs confirmation

- **WHEN** the admin imports a file with mode replace, once confirming and once pressing Escape
- **THEN** an alert dialog named "Replace routing data" names the mode; only the confirmed import sends
  `POST /admin/routing/import?mode=replace`, and after Escape focus is back on the import button

### Requirement: Gateway-backed models view

The Models page SHALL show each model's source, a status in words (active, removed upstream with its date, disabled,
untagged), benchmark coverage as categories with comparable current evidence out of all active categories, and the cost
tier, editable through `PUT /admin/routing/model-costs`.

#### Scenario: Removed model

- **WHEN** `GET /models` returns a model with `removedUpstream` true
- **THEN** its row says "Removed upstream" with the date in text
  (`web/console/src/components/model-dashboard/ModelDashboard.test.tsx`)

### Requirement: Routing decisions view

The routing decision list SHALL show each row's source, profile, client and default cause, and SHALL filter by source
through the API's `source` parameter.

#### Scenario: Callout row

- **WHEN** a row has source `gateway-callout`, profile `auto`, client `chat-ui` and fallback reason `budget`
- **THEN** the row shows these four values in text, and choosing the source filter requests `source=gateway-callout`
  (`web/console/src/components/analytics/RoutingDecisionsList.test.tsx`)

### Requirement: Setup wizard with gateway mode

The wizard SHALL ask for the mode after the admin key, preselected from `routingMode` of `GET /admin/status` (gateway
when absent); the gateway path SHALL connect the gateway (`agentgateway` provider and PiPiMink's key in the vault),
discover and show the catalog, show two generated router tokens once, tag models, create the default profile `auto`,
show its snippet and end with the restart for `ROUTER_SYNC_TOKEN` and the start of the router; the proxy path SHALL be
today's.

#### Scenario: Gateway path requests

- **WHEN** a new admin completes the gateway path with base URL `http://agentgateway:4000`
- **THEN** the wizard sends `PATCH /admin/settings` with `ROUTING_MODE` `gateway`, `PUT
  /admin/api-keys/PIPIMINK_GATEWAY_KEY`, `POST /providers` with type `agentgateway`, `POST /models/discover`, `POST
  /models/tag`, `PUT /admin/routing/profiles/auto`, `PUT /admin/routing/default-profile` and `GET
  /admin/routing/gateway-snippet?profile=auto`, in this order (`web/console/src/pages/SetupPage.test.tsx`)

#### Scenario: Router tokens shown once

- **WHEN** the router token step renders
- **THEN** it shows two different 64-character hex tokens from `crypto.getRandomValues`, names `ROUTER_TOKEN` (router),
  `PIPIMINK_ROUTER_TOKEN` (gateway) and `ROUTER_SYNC_TOKEN` (PiPiMink and router), says to restart PiPiMink and start
  the router after the wizard (not now), announces "Router token copied" or "Sync token copied" after copy, sends
  neither token in a request, and leaving the step removes both from the page; the Done step repeats the instruction

#### Scenario: Read-only configuration

- **WHEN** `PATCH /admin/settings` answers `409` (read-only configuration)
- **THEN** the wizard shows how to set `ROUTING_MODE=gateway` in the environment and continues

### Requirement: Existing sections keep their behaviour

Providers, Config, Settings, Users, Login and the shell SHALL take the approved look without behaviour changes; their
tests SHALL pass, adapted only where markup changed and never with a removed assertion of a `console-accessibility`
scenario.

#### Scenario: Existing tests

- **WHEN** the UI milestones are complete
- **THEN** `cd web/console && npm test` passes and the review finds no deleted accessibility assertion

### Requirement: Development instance is visible

On a development instance the shell SHALL show that it is one, with commit and build time where
they are known (`dev-seed` D8).

#### Scenario: Development marker

- **WHEN** the shell renders with a status that has `development`, `commit` and `buildTime`, with one that has
  only `development`, and with one that has none
- **THEN** the first shows all three as text that a screen reader reads, the second only that this is a development
  instance, without an empty place for the rest, and the third shows no marker
  (`AppShell.test.tsx`)
