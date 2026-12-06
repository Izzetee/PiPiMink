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

Category tabs with icons; setting rows; searchable provider and model selects (search "Search...", "No results");
secret inputs with a show or hide button; save bar; vault cards (variable name, provider, masked value, last update);
add, update and delete modals; error banner.

## States

- **Loading**: centred indigo spinner.
- **Empty vault**: "No keys"; with no providers "No providers configured" and "Add providers first, then store their API
  keys here".
- **Error**: banner ("Failed to load settings" or the save error).
- **Unsaved changes**: the save bar; nothing else on the page is blocked.
- **Secrets**: a secret setting never shows its stored value.
- **Signed-in non-admin** (OAuth session, no admin API key): the navigation still lists this page. Its admin API calls are answered with 401, and the console then leaves for `/auth/login` (`api/client.ts`); there is no permission or read-only state. The admin key prompt appears when the browser holds no stored key, whatever the role (on this page only while the instance reports an admin key). Known gap: design a permission state.

## API

Console types: `web/console/src/types/settings.ts`. Client: `web/console/src/api/settings.ts`.

- `GET /admin/settings`, `PATCH /admin/settings` (a list of changes).
- `GET /admin/api-keys`, `PUT /admin/api-keys/{envVarName}`, `DELETE /admin/api-keys/{envVarName}`.
- The provider and model options of the selects come with the `GET /admin/settings` response.

## Accessibility

Fields have visible labels and descriptions; toggles are named switches (`role="switch"`, `aria-checked`, named by the
setting label) and selects are custom controls built from buttons and inputs; Text, field borders and switch tracks use the roles checked in `design-system/contrast.md`.

the show or hide secret button is an icon without a text label. The save bar is fixed to the bottom edge; a status element that stays mounted announces the
number of unsaved changes (also "No unsaved changes" after a save or discard) and the main area makes room for the bar. The error banner is an alert and the loading spinner a status message. Modals are full-screen overlays. Current facts, not a promise.
