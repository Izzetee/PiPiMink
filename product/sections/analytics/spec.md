# Section: analytics

Route `/console/analytics`. Code: `web/console/src/pages/AnalyticsPage.tsx`, `web/console/src/components/analytics/`.

## Purpose

Show how routing behaves over a chosen time range: volume, speed, which models are chosen and the individual routing
decisions with their reasons.

## User flows

1. **Pick a range**: presets 1h, 24h, 7d, 30d, or "Custom" with a start and end date and "Apply". All parts of the page
   reload for the range.
2. **Read the KPIs**: Total Requests, Avg Latency, Most Used Model, Error Rate.
3. **Read model usage**: "Model Usage" (request distribution across models) with a total.
4. **Read latency**: "Latency" (response time across all users) in three views: "Per Model", "Percentiles" (P50
   median, P95, P99 tail) and "Over Time" (average and P95).
5. **Browse routing decisions**: a paged list; each entry shows status, model, provider, latency and a prompt snippet.
   Opening one shows "Decision Detail": the prompt, "Matching Tags" with relevance, "Routing Reason", evaluator model,
   "Eval Time", "Response" time and whether the cache was hit. Previous and next page buttons move through the log.

The list is titled "Your Routing Decisions" with the note "Only your prompts and decisions are shown" for every
user, although the server returns all callers' decisions to an admin (see `## API`). The wording does not follow the
role today.

## UI elements

Time range selector; four KPI cards; usage bars or rings with a colour per model; latency tabs with charts and a
table; decision list with success and error badges; detail view; pagination.

## States

- **Loading**: spinner with "Loading analytics...".
- **Error**: the error message in place of the page.
- **Empty**: no requests in the range give zero-valued KPIs and empty lists.
- **Custom range**: the dates take effect when "Apply" is chosen.
- **Signed-in non-admin** (OAuth session, role `user`, no admin API key): the `/admin/analytics/*` routes require
  admin, so the page is replaced by the admin access state of the shell ("Admin access required", see
  `shell/spec.md` States) and makes no admin request; a stored key that the server rejects is removed and the state
  appears without a reload.

## API

Console types: `web/console/src/types/analytics.ts`. Client: `web/console/src/api/analytics.ts`.

- `GET /admin/analytics/summary` (range parameters): KPIs, model usage and the three latency data sets.
- `GET /admin/analytics/routing-decisions` (range, page, page size): decision log.

Both routes are admin-only (`401` otherwise). The handlers also scope data by user (admins see all decisions,
other users only their own), but non-admins cannot reach them today.

## Accessibility

Charts are drawn with styled elements and carry their values as visible text next to them; success and error are shown
by an icon and a word as well as by colour; model colours are not the only identifier because names are printed. The
time range presets and "Custom" are a group named "Time range" whose buttons carry `aria-pressed`; the pressed "Custom"
shows a check icon in place of its calendar icon, and the custom date fields are named "Start date" and "End date"; the
custom date row wraps. The latency views are a tab list named "Latency views" (arrow keys, Home and End, a `tabpanel`
named by its tab that takes a Tab stop of its own because it holds no control); below 640 px the latency name column
narrows. The routing decision rows carry `aria-pressed` for the chosen decision; below 640 px, where the detail replaces
the list, choosing a decision moves focus to the "Decision Detail" heading, and "Close detail" returns focus to the row
of that decision at every width. Text, field borders and switch tracks use the roles checked in
`design-system/contrast.md`. The error message is an alert and the "Loading analytics..." line a status message. Current
facts, not a promise.
