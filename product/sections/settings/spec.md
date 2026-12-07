# Section: settings

Route `/console/settings`. Code: `web/console/src/pages/SettingsPage.tsx`, `web/console/src/components/settings/`.

## Purpose

Change the instance's runtime configuration and store the API keys the providers refer to, without editing files by
hand.

## User flows

1. **Pick a category tab**: Routing, Cache, Database, Server, Benchmarking, Observability, API Keys.
2. **Edit a setting**: each field shows label, description and a control by type (text, number, toggle, duration, URL,
   secret, provider select, model select). A model select depends on a provider select and lists that provider's models.
   A changed field is marked "Modified".
3. **Save or discard**: a bar at the bottom appears with "N unsaved changes", the changed keys, "Discard" and "Save
   Changes". Saving writes all pending changes at once.
4. **API key vault**: "Add API Key" (environment variable name and value, "Store Key"), "Update Key" (new value),
   "Delete" with a "This cannot be undone" confirmation. Stored values show masked; they cannot be read back.
5. **Admin key**: when a protected call is refused, an "Admin API key required" prompt appears.

## UI elements

Category tabs with icons; setting rows; native provider and model selects (no search field);
secret inputs with a show or hide button; save bar; vault cards (variable name, provider, masked value, last update);
add, update and delete modals; error banner.

## States

- **Loading**: centred indigo spinner.
- **Empty vault**: "No keys"; with no providers "No providers configured" and "Add providers first, then store their API
  keys here".
- **Error**: banner ("Failed to load settings" or the save error).
- **Unsaved changes**: the save bar; nothing else on the page is blocked.
- **Secrets**: a secret setting never shows its stored value.
- **Signed-in non-admin** (OAuth session, role `user`, no admin API key): the navigation still lists this page, but the page itself is replaced by the admin access state of the shell ("Admin access required", see `shell/spec.md` States); it makes no admin request. The state offers the admin key field when the instance reports an admin key. A stored key that the server rejects is removed and the state appears without a reload.

## API

Console types: `web/console/src/types/settings.ts`. Client: `web/console/src/api/settings.ts`.

- `GET /admin/settings`, `PATCH /admin/settings` (a list of changes).
- `GET /admin/api-keys`, `PUT /admin/api-keys/{envVarName}`, `DELETE /admin/api-keys/{envVarName}`.
- The provider and model options of the selects come with the `GET /admin/settings` response.

## Accessibility

The category tabs are a tab list named "Settings categories" (`role="tablist"`, `aria-selected`, only the selected tab
in the Tab order, ArrowLeft and ArrowRight wrapping, Home and End, a `tabpanel` named by its tab); a tab with unsaved
changes reads its count as text ("Routing (2 unsaved changes)"), the visible count badge is hidden from assistive
technology. Field labels are tied to their fields and each setting's description is the field's description; required
settings carry `aria-required` and their asterisk is hidden from assistive technology. Toggles are named switches
(`role="switch"`, `aria-checked`, named by the setting label). The provider and model selects and the environment
variable select of "Add API Key" are native selects without a search field (the browser's type-ahead works); a value
that is not among the options shows the placeholder option, and a model select is disabled until its provider select
has a value. The environment variable options name their provider ("OPENAI_API_KEY (openai)"). Text, field borders and
switch tracks use the roles checked in `design-system/contrast.md`. The show or hide secret buttons are named ("Show
{setting label}", "Show value") with `aria-pressed`; the key update and delete buttons are named "Update {variable}" and
"Delete {variable}" and appear while keyboard focus is inside their card as well as on hover. The save bar is fixed to
the bottom edge; a status element that stays mounted announces the number of unsaved changes (also "No unsaved changes"
after a save or discard) and the main area makes room for the bar. The admin key prompt's field is named "Admin API
key" and its row wraps. The error banner is an alert and the loading spinner a status message. Dialogs: the add ("Add
API Key"), update ("Update API Key") and delete ("Delete API Key") modals carry `role="dialog"` (`alertdialog` for a
confirmation without fields, described by its message) with `aria-modal="true"`, named by their visible title; opening
moves focus to the first control (`data-autofocus`), Tab and Shift+Tab wrap inside, Escape cancels as the cancel button
does, and closing returns focus to the opener, or to `main` when the opener is gone (`hooks/useDialog.ts`); their close
buttons are named "Close". Current facts, not a promise.
