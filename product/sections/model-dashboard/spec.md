# Section: model-dashboard

Route `/console/models`. Code: `web/console/src/pages/ModelsPage.tsx`, `web/console/src/components/model-dashboard/`.

## Purpose

Show every model the instance knows, let the operator discover, tag, benchmark, enable and clean up models, and show
the progress of those operations.

## User flows

1. **Discover**: "Discover" asks every provider for its models; new ones appear with status `discovered`.
2. **Tag**: select models (checkboxes, shift-click selects a range, header checkbox selects all filtered rows), then
   "Tag" in the floating bar. Each model assesses itself; progress shows at the top. A model without valid tags is
   disabled.
3. **Benchmark**: select models, then "Benchmark". Scores per category and latency are stored.
4. **Enable or disable**: the toggle in a row; "Enabled" and "Disabled" filters narrow the list.
5. **Inspect**: click a row to expand the detail panel (tabs "Overview" and "Benchmarks"): provider, status,
   reasoning flag, average latency, tags, and per-task benchmark results with the model response and the judge model.
6. **Maintain a model**: "Re-tag", "Re-benchmark", "Mark reasoning" or "Remove reasoning", "Reset Model" (asks "Reset all
   data?"; clears tags, benchmarks and routing decisions, disables the model) and "Delete permanently?" (removes it
   entirely; a rediscovered model starts fresh).
7. **Admin key**: if a protected call is refused, the page shows "Admin API key required" with a password field and
   "Save" or "Skip".

## UI elements

- Stat cards (clickable filters): Total, Tagged & Enabled, Disabled, Discovered, Benchmarked.
- Toolbar: search ("Search models or providers..."), filter buttons All, Enabled, Disabled, "Discover", "Refresh".
- Sortable table with a checkbox column, status badge, tags, benchmark pills (one per category: coding, creative,
  factual, instruction, reasoning, summarization), average response time and the enable toggle.
- Floating action bar with the selection count, "Tag", "Benchmark" and a deselect button.
- Operation progress panel ("Tagging models", "Running benchmarks", "Discovering models") with counts, current model
  and task, and a live benchmark log.
- Detail panel with the actions above and inline confirmations for reset and delete.
- Dismissible red error banner.

## States

- **Loading**: centred indigo spinner until the first load finishes.
- **Empty**: "No models found", with "Run Discover to scan your providers", or "Try a different search term" while a
  search is active.
- **Error**: red banner with the message and "Dismiss" (for example "Failed to load models", "Discovery failed").
- **Operation running**: progress panel shown; the page polls the status endpoints about every 1.5 seconds and resumes
  polling when the user returns to the page during a run. The rows being processed are marked.
- **Missing admin key**: amber prompt described above.
- **Signed-in non-admin** (OAuth session, role `user`, no admin API key): the navigation still lists this page, but the page itself is replaced by the admin access state of the shell ("Admin access required", see `shell/spec.md` States); it makes no admin request. The state offers the admin key field when the instance reports an admin key. A stored key that the server rejects is removed and the state appears without a reload.

## API

Console types: `web/console/src/types/model-dashboard.ts`. Client: `web/console/src/api/models.ts`.

- `GET /models`: list with tags, scores, latency and stats.
- `POST /models/discover`, `POST /models/tag`, `GET /models/tag/status`, `POST /models/benchmark`,
  `GET /models/benchmark/status`.
- `PATCH /models/{name}/enable`, `POST /models/reasoning/update`.
- `POST /models/{name}/reset`, `DELETE /models/{name}`.
- `GET /models/{name}/benchmark-results`.

## Accessibility

Rows, toggles and filters are native buttons, inputs and a table. Fields without a visible label are named: the search
field "Search models or providers", the checkboxes "Select all models" and "Select {model name}". The sortable column
headers hold a button named by the column label; the header of the sorted column carries `aria-sort` ("ascending" or
"descending") and the sort chevron is hidden from assistive technology. Each row holds a button named by the model name
with `aria-expanded` and, while expanded, `aria-controls` pointing to the detail row; Enter or Space on it expands and
collapses the row as a click on the row does. The "Reasoning" column header carries the text "Reasoning" and a model
with reasoning reads "Yes" in its cell (the brain icon is hidden). The status filter ("All", "Enabled", "Disabled") is a
group named "Status filter" whose buttons carry `aria-pressed`, and the pressed one shows a check icon; the stat cards
carry `aria-pressed` and the active card shows a dot, so the state is not shown by colour alone. The enable toggle of
each row is a named switch (`role="switch"`, `aria-checked`, label "Enable {model name}"). Text, field borders and switch
tracks use the roles checked in `design-system/contrast.md`. The floating bar's deselect button is named "Deselect all",
the detail panel's collapse button "Close details". The detail panel's tabs are a tab list named "Model details" with
arrow keys, Home and End (`hooks/useTabs.ts`). A status element that stays mounted announces when a model operation
starts, finishes or fails; the progress bars are `role="progressbar"` with their value, but the polled numbers are not
read out. The inline confirmations of the detail panel (reset and delete) are groups named by their question ("Reset
all data?", "Delete permanently?") with focus on "Cancel"; "Cancel" and a confirmed reset return focus to the trigger
button and a confirmed deletion moves it to the page content (`main`). The error banner is an alert and the page loading
spinner a status message with text. The selection bar and the benchmark log are fixed bars that the main area makes room
for (see `shell`); the log's minimise button is named "Minimize benchmark log" and the open log is at most the viewport
width less 2 rem. The model table scrolls sideways inside its own container. Whole-page reflow at 320 px and 200 % text
are not checked in a browser (see `shell`). These are current facts, not a promise.
