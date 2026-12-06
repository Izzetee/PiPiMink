# Section: provider-management

Route `/console/providers`. Code: `web/console/src/pages/ProvidersPage.tsx`,
`web/console/src/components/provider-management/`.

## Purpose

Add and maintain the LLM providers PiPiMink talks to, test their connectivity and configure per-model endpoint
overrides for providers whose models live at different endpoints (for example one deployment per model).

## User flows

1. **Add**: "Add" (above the list) opens a modal with name, type, base URL, API key environment variable name, timeout and rate
   limit; "Save".
2. **Select**: a list on the left; selecting a provider shows its detail on the right.
3. **Edit, duplicate, delete**: from the detail header. Delete asks for confirmation in a dialog.
4. **Enable or disable** a provider with its toggle.
5. **Test**: "Test Connection" runs a check and shows success or error with the latency and the time of the last test;
   before any test it says "No tests run yet" or "Not tested".
6. **Model configurations**: a switch enables the mode ("Enable for providers where each model has its own endpoint,
   API key, or type override"). Then add, edit, enable and delete model configs in a table: name, chat path, API key
   variable, type override, base URL; empty fields mean "Inherit from provider".
7. **Pinned models**: a provider with a fixed model list shows it as "Pinned Models".

## UI elements

- Provider list rows: name, type badge, model count, enabled state.
- Detail: configuration facts (base URL, API key env, timeout, rate limit), the test panel, the model list or the
  "Model Configurations" table.
- Add and edit modal; confirm dialog for deletes.
- Dismissible error banner and the admin key prompt (shown when the browser holds no stored key) as on the models page.

## States

- **Loading**: centred indigo spinner.
- **Empty**: "No providers configured" and "Add a provider to get started"; with nothing selected the detail pane
  says "Select a provider to view details"; a provider without model configs shows "No configs yet".
- **Error**: banner ("Failed to add provider", "Failed to update provider", "Failed to delete provider", "Failed to
  duplicate provider").
- **Testing**: the test control shows a spinner while the request runs.
- **Disabled provider**: shown with a "Disabled" state; its models take no part in routing.
- **Signed-in non-admin** (OAuth session, no admin API key): the navigation still lists this page. Its admin API calls are answered with 401, and the console then leaves for `/auth/login` (`api/client.ts`); there is no permission or read-only state. The admin key prompt appears when the browser holds no stored key, whatever the role. Known gap: design a permission state.

## API

Console types: `web/console/src/types/provider-management.ts`. Client: `web/console/src/api/providers.ts`.

- `GET /providers`, `POST /providers`, `PUT /providers/{name}`, `DELETE /providers/{name}`.
- `PATCH /providers/{name}/enable`, `POST /providers/{name}/test`.
- Model configs are read with the provider in `GET /providers` (`model_configs`) and changed only by replacing the whole
  array: `PUT /providers/{name}/model-configs` with `{"model_configs": [...]}`. Add, edit, enable and delete in the table
  all send the complete list.

The API key value never appears here; only the environment variable name does (values live in the API key vault of the
settings section).

## Accessibility

The add and edit modal and the confirm dialog are full-screen overlays; the code sets no `role="dialog"`, focus trap or Escape
handling that this file can promise. Form fields have visible labels; the icon buttons (edit, duplicate,
delete) rely on icons and `title` text. The enable toggles (provider, model configurations, modal, each model config)
are named switches (`role="switch"`, `aria-checked`; names "Enable provider", "Model Configurations", "Enabled" and
"Enable {config name}"). Text, field borders and switch tracks use the roles checked in `design-system/contrast.md`. The error banner is an alert and the loading spinner a status message with text. Test results use colour and an icon plus text. Current facts, not a promise.
