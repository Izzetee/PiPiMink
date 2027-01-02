# Design: console-2 (plan only, design first)

## Context

See proposal.md for the why. This change is **plan only** and **design first**:

1. **Design step (owner-attended, not part of the autonomous build)**: `/skill:design-iteration console-2` with the brief
   of D2, on top of the approved `brand-2` design; `ux-designer` on page `wip/console-2`; `reviewer` and
   `a11y-reviewer` after each run; owner `design: approved <frame ids>`. Several designer runs are expected (D2).
2. **Update of this change** (`openspec-update-change`, planner): the library line (D2) before the first designer run,
   then the approval line under "Approval" and, per screen, the approved frame ids in D2's frame table; any token change
   the design introduces (new roles in `colors.json`) as an explicit task. Committed as
   `docs(openspec): approved design for console-2`.
3. **Build (autonomous, later)**: M0 (backend) any time after its dependencies; M1 to M5 only after step 2.

**Dependencies:** P1 `router-decision-api`, P2 `gateway-catalog`, P3 `routing-profiles` merged (their APIs are the
data of these screens) and P4a `brand-2` merged (logo, tokens). Milestone M4 (setup wizard) additionally needs P5
`release-2-0` milestone M1 (the `ROUTING_MODE` setting and the status fields); P5's documentation milestone waits for
this change.

State the build starts from: the console of v0.8.x (React 19, React Router, Tailwind 4, Vitest with Testing Library and
jsdom), six routes (`App.tsx`), the shell (`components/shell/`), the Design OS files and tests (`design-os.test.ts`
scans every console source file for contrast pairs, `outline-none`, faint text, click handlers without a button,
opacity, fixed widths over 320 px and small icon buttons), the accessibility requirements of `console-accessibility`,
`brand-2` assets, and the APIs of P1 to P3.

## Goals / Non-Goals

**Goals:** an operator sets up and runs the gateway path from the console alone (except setting environment values and
applying the gateway configuration); every screen meets WCAG 2.2 AA, proven per design round and in the build; existing
behaviour of the other sections stays; each milestone fits one review.

**Non-Goals:** new routing behaviour, telemetry ingestion, an end-to-end browser framework beyond the Playwright UI acceptance checks of the DF build (see
proposal).

## Decisions

### D1 Milestones (decided)

| Milestone | Content | Needs |
| --- | --- | --- |
| M0 | backend: health endpoint (D3) with the router's heartbeat, `source` filter (D4) | P1 M3 |
| M1 | shell with the new navigation and logo slots, Gateway page (catalog, health, snippet), Design OS `gateway` | M0, approval |
| M2 | Routing page (profiles, defaults, subjects, costs, preview, import, export), Design OS `routing-profiles` | M1 |
| M3 | Models and Routing decisions views, Analytics adaptation | M1 |
| M4 | setup wizard with the mode step and the gateway path | M2, P5 M1 |
| M5 | restyle of Providers, Config, Settings, Users, Login | M1 |

Each milestone is one PR. M2, M3 and M5 can run in any order after M1.

### D2 Design step (input of `design-iteration`)

**Brief**: users are operators (admins) setting up and watching the gateway path, and admins of proxy installs.
Affected areas: `components/shell`, new `components/gateway` and `components/routing-profiles`,
`components/model-dashboard`, `components/analytics`, `pages/SetupPage.tsx`, the other pages. Breakpoints: desktop
(1280 px), mobile (320 px). Themes: light and dark. Constraints: Design OS tokens and the library first; existing
components reused; WCAG 2.2 AA, each criterion named in the a11y verdict: 1.1.1 text alternatives, 1.3.1 headings
(one `h1` per page, ordered levels) and landmarks, 1.4.1 no colour-only state, 1.4.3 and 1.4.11 contrast (text 4.5:1,
non-text and focus indicator 3:1, also on muted and inverse surfaces), 1.4.10 reflow at 320 px, 1.4.12 text spacing,
1.4.13 tooltip labels dismissable with Escape, hoverable and persistent, 2.1.1 and 2.1.2 keyboard without traps, 2.3.3
no motion that `prefers-reduced-motion` does not stop, 2.4.3 focus order and return, 2.4.7 visible focus, 2.4.11 focus
not hidden by sticky bars, 2.5.7 no dragging-only control (weights are number inputs, the import drop zone has a file
button), 2.5.8 target size 24 × 24, 3.3.1 and 3.3.2 labels and errors, 3.3.7 no redundant entry in the wizard (values
entered once are carried to later steps), 4.1.2 names and roles, 4.1.3 status messages; content of D5 to D7.

**Required frames** (each light and dark at desktop and at 320 px; states as listed). Each screen also gets, light and
dark at desktop: a frame with a focused control (and one on a muted or inverse surface where the screen has one), its
controls' hover and disabled states, and, for a screen with a sticky bar, a focused control scrolled directly under
the bar:

| Screen | States |
| --- | --- |
| `shell` | expanded, collapsed, mobile drawer, development marker with commit and build time (`dev-seed` D8) |
| `gateway` | configured, not configured, setup checklist, refresh error, not-discoverable and issues, no-decisions warning, snippet with warnings, snippet field error |
| `routing/profiles` | list, empty, delete confirmation, delete in use |
| `routing/editor` | new, edit, field errors |
| `routing/subjects`, `routing/costs`, `routing/import-export` | list, empty, error; import-export also the replace confirmation |
| `routing/preview` | scored, default, rejected |
| `models` | catalog with the four statuses, detail panel with cost tier |
| `analytics/decisions` | mixed sources, filtered, empty |
| `setup` | mode, gateway connect, catalog result, router tokens, tagging progress, first profile, snippet, proxy path |
| `providers`, `config`, `settings`, `users`, `login` | current content in the new look |

**Library grant**: the design plan lists the new and changed components and any new colour role; the planner then
writes the line `library: console-2 colors=<a> typographies=<b> components=<c>` here through `openspec-update-change`
before step 2 ("Ask once"). Until that update this change grants no library write. **Library line: pending design
plan.** The approval update (step 2) also replaces `<components>`, `<frames>` and `<reuse>` in this change's
`design-os` delta with the approved counts (spec "Gate check" verifies none is left) and, when the approved frames add
a dialog component, the `aria-modal` count of the `console-accessibility` delta.

**Reviews**: `reviewer` (design) and `a11y-reviewer` after every designer run (from the exports, read-only); at most 3
fix rounds per run; the a11y verdict lists each WCAG criterion of the brief as pass, fail or needs-build-check.

### D3 Gateway health endpoint (normative)

New `cmd/server/gateway_health_handlers.go`, route `GET /admin/gateway/health` (admin through the `/admin/` rule).
`window` ∈ `15m`, `1h`, `24h` (default `1h`). One query in new `internal/database/gateway_health.go`
(`GetGatewayHealth(since time.Time) (GatewayHealthRow, error)`, reached through an optional interface as in P2 D5):

```sql
SELECT COUNT(*),
       COUNT(*) FILTER (WHERE fallback_reason = 'budget'),
       COUNT(*) FILTER (WHERE fallback_reason = 'error'),
       COUNT(*) FILTER (WHERE fallback_reason = 'no_evidence'),
       COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY evaluation_time_ms), 0),
       COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY evaluation_time_ms), 0)
FROM routing_decisions WHERE source = 'gateway-callout' AND timestamp >= $1;
SELECT MAX(timestamp) FROM routing_decisions WHERE source = 'gateway-callout';
```

Answer (rates and times rounded to 4 and 1 decimals; `lastDecisionAt` RFC 3339 or `""`):

```json
{
  "window": "1h",
  "routerConfigured": true,
  "router": {"instances": 1, "lastSeenAt": "2026-01-01T10:00:20Z", "snapshotCurrent": true},
  "gatewayConfigured": true,
  "decisions": 4,
  "defaults": {"budget": 1, "no_evidence": 0, "error": 0},
  "defaultRate": 0.25,
  "decisionTimeMs": {"p50": 5, "p95": 85.9},
  "lastDecisionAt": "2026-01-01T10:00:00Z",
  "servedSinceStart": 4567,
  "rejectedSinceStart": {"unauthorized": 0, "bad_request": 0, "too_large": 0, "unknown_client": 0, "busy": 0, "no_snapshot": 0, "no_safe_default": 0},
  "notAllowedSinceStart": 0,
  "noDecisionsInWindow": false
}
```

`router`, `servedSinceStart`, `rejectedSinceStart` and `notAllowedSinceStart` come from the heartbeats that the routers
send with their decision records (P1 D16, kept in memory per router instance; the values are summed over the instances,
`lastSeenAt` is the newest, `snapshotCurrent` is false when one of them uses an older snapshot than Management's own).
No router is called and no metric scraped. Without a heartbeat in the last 10 minutes `instances` is 0 and the counters
are 0: "not connected" in the UI. Known limit: with several Management replicas each shows only the heartbeats it
received itself; the row-based values are complete. `notAllowedSinceStart` counts requests answered from the subject's
default profile (P3 D6; 0 before P3). `routerConfigured` = `ROUTER_SYNC_TOKEN` set; `gatewayConfigured` = an enabled
`agentgateway` provider; `noDecisionsInWindow` = `routerConfigured && decisions == 0`.

### D4 Source filter (normative)

`GET /admin/analytics/routing-decisions?source=gateway-callout|proxy`: a new database method
`GetRoutingDecisionsBySource(start, end time.Time, limit, offset int, userID, source string)` (`userID` `""` = all
users, as `GetRoutingDecisionsFiltered` treats it) adds `AND source = $n` to the list and count queries. It is reached
through an optional interface as in P2 D5, so `DatabaseInterface`, `MockDB` and the existing functions stay unchanged;
the handler uses it only when `source` is given. Other values → `400 {"error":"invalid_parameter","parameter":"source"}`.

### D5 Routes, files and data (decided)

- `App.tsx`: routes `gateway` → `GatewayPage`, `routing` → `RoutingPage`; `MainNav` items Gateway (icon `Network`) and
  Routing (icon `Route`) (lucide; the icon list in `penpot.md` grows by the design's icons). Order per the approved
  frames. `design-os.test.ts` `ROUTE_SECTIONS` gains `gateway: 'gateway'`, `routing: 'routing-profiles'`. The index
  route and the unknown-path redirect read `routingMode` from the status the app already loads (`GET /admin/status`):
  `gateway` → `/console/gateway`, otherwise `/console/models` (the field arrives with `release-2-0` M1).
- API clients: `api/gateway.ts` (`getCatalogStatus`, `getHealth(window)`, `getSnippet(params)`), `api/routing.ts`
  (profiles, default, subjects, costs, import, export, preview); types in `types/gateway.ts` and
  `types/routing-profiles.ts` mirroring the P2, P3 and D3 JSON exactly (snake_case where the API uses it).
- Gateway page sections: Connection and catalog (P2 status; error code texts: `unreachable` "The gateway did not
  answer", `timeout` "The gateway did not answer in time", `http_status` "The gateway answered HTTP" plus the status code,
  `bad_response` "The gateway's model list was not understood", `too_large` "The gateway's model list is too large",
  `empty` "The gateway lists no concrete model", `store_unavailable` "The catalog could not be stored";
  not-discoverable hint "Wildcard entries hide their models. List the models by name in the gateway's llm.models.");
  Decision health (D3, window select, the values as a table with headers, no chart unless the approved frames add one,
  then with patterns or labels besides colour and 3:1 segments; a window change announces "Showing the last 15
  minutes", "Showing the last hour" or "Showing the last 24 hours" once loaded; warning text "No decisions in this window. If the gateway served requests for
  its virtual models, compare pipimink_router_decisions_total with the gateway's requests where
  agw.ai.original_model is the virtual model; the gateway logs callout failures only at debug level."); Setup
  checklist (shown while a part is missing; parts and sources: gateway provider `configured`, catalog models
  `counts.active > 0`, router tokens `routerConfigured` and router connection `router.instances > 0` of the health
  answer, tagged gateway models from `GET /models`,
  default profile from `GET /admin/routing/profiles`, snippet as a link to the generator; state words "done" and "not
  set"; actions: Providers page, Gateway refresh, the wizard's token generator component, Models page, Routing page);
  Snippet
  generator (P3 D9 parameters; profiles as a checkbox group; YAML region named "Gateway configuration"; copy through
  `navigator.clipboard.writeText`, failure announced as an alert with "select the text and copy it").
- Routing page tabs (tabs pattern of `console-accessibility`, tab list "Routing sections"): Profiles, Clients and users,
  Costs, Preview, Import and export. The profile editor maps every P3 field; field paths of `invalid_profile` map to
  controls by the path after `profiles.<name>.` (unknown paths show the message in the form's alert). Confirmations
  reuse `ConfirmDialog` (alert dialog, focus on Cancel, Escape cancels, focus returns to the opener): "Delete profile"
  (`This removes <name>.`) before `DELETE`; on `409 in_use` the dialog closes, the page alert names the references and
  focus returns to the delete button; "Replace routing data" ("This replaces all profiles, subjects and cost tiers.")
  before an import with mode replace. The import offers a file button; a drop zone, if the frames show one, is
  optional.
- Models page: status text from `enabled`, `tagged`, `removedUpstream`, `removedUpstreamAt` (order of precedence:
  removed upstream, disabled, untagged, active); coverage `<n>/<total>` with n = number of active categories
  with comparable evidence under the counting yardstick, as `GET /models` gives it (results of the old benchmark do not
  count), and total = number of active
  benchmark categories, own ones included (`benchmark-v2` D10);
  cost tier select 1 to 5 or "none" saving all tiers with `PUT /admin/routing/model-costs` (read first, change one,
  write all).
- Routing decisions: new columns and a source select ("All", "Gateway callout", "Proxy").

### D6 Setup wizard (normative order)

Status-driven as today (shown while there is no admin key and no model; once open it runs to its end in the same browser
session, even after discovery has created models). Steps: 1 Secure (unchanged); 2 Mode (radio group "Gateway
(recommended)" and "Proxy", preselected from `routingMode` of `GET /admin/status`, gateway when absent; `PATCH
/admin/settings` `{"changes":[{"key":"ROUTING_MODE", "value":<mode>}]}` in the settings API's existing body shape; `409`
→ instruction text and continue). Gateway path: 3 Connect gateway (base URL default `http://agentgateway:4000`, key
value; `PUT /admin/api-keys/PIPIMINK_GATEWAY_KEY`, `POST /providers`
`{"name":"gateway","type":"agentgateway","base_url":…,"api_key_env":"PIPIMINK_GATEWAY_KEY",
"timeout":"2m","enabled":true}`); 4 Catalog (`POST /models/discover`, then `GET /admin/gateway/catalog`, counts and
not-discoverable hint); 5 Router tokens (two values generated in the browser, each 32 random bytes as 64 lower-case hex
characters, each shown in a read-only labelled field with copy, announced as "Router token copied" and "Sync token
copied"; text: set the router token as `ROUTER_TOKEN` for the router and as `PIPIMINK_ROUTER_TOKEN` for the gateway, and
the sync token as `ROUTER_SYNC_TOKEN` for PiPiMink and the router in your secret store; after finishing the wizard
restart PiPiMink, then start the router (the remaining steps do not need the tokens); never sent to the server, dropped
when the step is left); 6 Tag models (checkbox group of catalog models, `POST /models/tag`, progress from `GET
/models/tag/status` as in the Models page); 7 First profile (models checkbox group of tagged models, default model
select; `PUT /admin/routing/profiles/auto`, `PUT /admin/routing/default-profile` `{"name":"auto"}`); 8 Snippet (`GET
/admin/routing/gateway-snippet?profile=auto`, YAML region and copy); Done (repeats the restart instruction and links the
Gateway page). Proxy path: today's Connect and Discover steps. Each step keeps today's skip button where today has one;
the step list is an ordered list with the current step (requirement "Setup progress is announced"). Values entered once
(base URL, gateway key name) are carried to later steps, never asked again (WCAG 3.3.7). A setup left before Done
(closed tab, restart) is finished from the Gateway page's setup checklist (D5), because the wizard no longer shows once
models exist.

### D7 Product files (decided)

New `product/sections/gateway/spec.md` and `product/sections/routing-profiles/spec.md` with the required headings
(Purpose, User flows, UI elements, States, API, Accessibility) and their type files; updated `product/shell/spec.md`
(eight items), `model-dashboard`, `analytics`, `setup` section files, `product/product-roadmap.md` (2.0 console),
`product/design-system/penpot.md` (new components and frames list), and token files plus `contrast.md` rows only if
the approved design adds colour roles.

### D8 Accessibility checks (decided; tool is owner question Q1)

- Design: `a11y-reviewer` per designer run (D2).
- Build, automated: the existing Design OS scan runs on all new files unchanged (contrast pairs of class strings, focus
  outline, target size, 320 px widths, faint text, click handlers); new `web/console/src/a11y.test.tsx` with
  `axe-core` (dev dependency, lockfile) through a helper `expectNoAxeViolations(container)` with the rule tags and the
  best-practice rules `heading-order`, `page-has-heading-one`, `landmark-one-main` and `region` of the spec, and
  `color-contrast` disabled; pages render inside `AppShell`, Setup and Login inside their own layout, which gains a
  `main` element (M4, M5). `target-size` stays inconclusive in jsdom (no layout); the Design OS scan's target-size rule
  covers it. Testing Library tests for names, roles, keyboard (tabs, dialogs with Escape and focus return, checkbox
  groups), live regions and field errors as the spec scenarios name.
- Manual before the release (Handoff, owner): screen reader pass (VoiceOver or NVDA) of the gateway setup path and the
  profile editor; reflow at 320 CSS px and 400 % zoom on every new page; keyboard-only walk of every new page with
  visible focus; target sizes on a touch device; text spacing (WCAG 1.4.12) on the Gateway and Routing pages.

## Test plan (for the builder)

| File | Covers |
| --- | --- |
| `internal/database/gateway_health_live_test.go` (new, PostgreSQL), `analytics_live_test.go` (extended) | health aggregates, source filter |
| `cmd/server/gateway_health_test.go` (new) | endpoint, window values, heartbeat values, admin only, source parameter |
| `web/console/src/pages/GatewayPage.test.tsx`, `components/gateway/SnippetGenerator.test.tsx` (new) | gateway view, setup checklist, health table and window announcement, snippet |
| `web/console/src/components/routing-profiles/*.test.tsx` (new) | editor, errors, delete confirmation and delete in use, subjects, costs, preview, import confirmation |
| `ModelDashboard.test.tsx`, `RoutingDecisionsList.test.tsx`, `SetupPage.test.tsx`, `AppShell.test.tsx`, `App.test.tsx`, `tab-bars.test.tsx` (extended) | models statuses, decisions columns and filter, wizard order, steps, errors, token and copy, navigation names, landing page by mode, Routing tab bar |
| `web/console/src/a11y.test.tsx` (new) | rule check per page and theme, fixtures |
| `web/console/src/design-os.test.ts` (extended) | route map, sections |

## Owner decisions (plan gate)

The specs are written for the recommended option of each.

- **Q1 Automated rule check**: (A, recommended) `axe-core` as a console dev dependency, run on every new page in Vitest
  (catches missing names, labels and ARIA misuse across many new screens); (B) no new dependency: the Design OS scan and
  hand-written Testing Library tests only (spec "Automated rule check" is dropped).
- **Q2 Router token in the wizard**: (A, recommended) generated in the browser and shown once; the operator sets it in
  the environments; PiPiMink stores nothing (with the separate router there are two tokens, shown the same way); (B) the
  wizard writes the token into `.env` (needs a settings entry
  and a restart; impossible with read-only configuration).
- **Q3 Navigation**: (A, recommended) two new top-level items Gateway and Routing; (B) one item Gateway with routing
  profiles as its tab (spec "Navigation" and the Design OS route list change).
- **Q4 Gateway page in proxy mode**: (A, recommended) always shown, with the "not configured" state and a path to set
  up a gateway; (B) hidden while `ROUTING_MODE` is `proxy`.

## Risks / Trade-offs

- [The design takes several owner sessions] → M0 proceeds; M2, M3 and M5 can be approved and built in any order after
  M1.
- [jsdom cannot check colour contrast, reflow or real focus] → the Design OS scan covers contrast and widths statically;
  manual checks in Handoff before the release.
- [Restyled pages break existing tests] → tests may change only where markup changed; removing an accessibility
  assertion is a review blocker.
- [Wizard order depends on P5 M1] → M4 is last; the other milestones do not depend on P5 (without `routingMode` the
  landing page is Models and the wizard preselects gateway).
- [The router token needs a restart; the wizard is first-run only] → the restart comes after the wizard; an interrupted
  setup is finished from the Gateway page's setup checklist.
- [Token changes ripple into `contrast.md`, `penpot.md` and the Penpot library] → only through the Design OS process;
  the library line names the counts.

## Migration Plan

No data migration. The console changes with the image. Rollback: previous image (the backend additions are read-only
and additive).

## Approval

Filled by the update after the design step: `design: approved <frame ids> (owner <UTC>)`.

- Re-plan for the Rust router (`router-decision-api`): health counters come from the router's heartbeats instead of Go
  counters, the cache hit rate is gone (the router has no cache), the wizard shows two tokens; the answers below stay.
- Plan gate: Q1 A (`axe-core`), Q2 A (router token generated in the browser, shown once), Q3 A (two new menu items),
  Q4 A (Gateway page always shown): orchestrator recommendation, confirmed by the owner 2026-12-10T12:24Z. `release-2-0` Q1 B (owner): every endpoint stays in both modes; the mode sets the landing page
  and the wizard's preselection (D5, D6).
- Plan review round 1 folded in: WCAG 2.2 criteria and focus, hover, disabled and 320 px dark frames in the brief (D2),
  count placeholders of the `design-os` delta (D2), not-allowed counter (D3), confirmations and health table (D5), wizard
  restart at the end and the setup checklist (D5, D6), best-practice axe rules (D8), MODIFIED `console-accessibility`
  requirements for the new navigation, pages, dialogs, tab bar and wizard steps.

## PR text

```markdown
Title: docs(openspec): plan console-2 (plan only, design first)

## Description

Plan-only OpenSpec change `console-2` for PiPiMink 2.0 (#152): console redesign on top of `brand-2` with new sections
Gateway (connection, catalog status with not-discoverable entries, decision endpoint health and the silent-fallback
hint, snippet generator) and Routing (profiles, defaults, subjects, cost tiers, preview, import and export), a
gateway-backed Models view, routing decisions by source, and a setup wizard with gateway mode as default. Acceptance:
WCAG 2.2 AA, checked per design round by a11y review and in the build by the Design OS scan, Vitest and an automated
rule check, plus manual checks before the release. Design first (owner-attended Penpot run, not part of the build).
Backend additions: GET /admin/gateway/health and a source filter on the routing decision list. No code.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none in this PR (planned: GET /admin/gateway/health; source filter on GET /admin/analytics/routing-decisions)
- Environment variable names: none
- providers.json fields: none
- Docker image: none in this PR (planned: new embedded console)

## How Was This Tested?

openspec validate --all --strict; markdownlint; public text check and secret grep print 0.
```
