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
- **Signed-in non-admin** (OAuth session, role `user`, no admin API key): the navigation still lists this page, but the page itself is replaced by the admin access state of the shell ("Admin access required", see `shell/spec.md` States); it makes no admin request. The state offers the admin key field when the instance reports an admin key. A stored key that the server rejects is removed and the state appears without a reload.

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

Dialogs: the add and edit modal ("Add Provider" / "Edit Provider") and the delete confirmation carry `role="dialog"`
(`alertdialog` for a confirmation without fields, described by its message) with `aria-modal="true"`, named by their
visible title; opening moves focus to the first control (`data-autofocus`), Tab and Shift+Tab wrap inside, Escape
cancels as the cancel button does, and closing returns focus to the opener, or to `main` when the opener is gone
(`hooks/useDialog.ts`); their close buttons are named "Close". Visible labels are tied to their fields (provider modal:
Name, Type, Base URL, API Key Environment Variable, Timeout, Rate Limit; model configuration form: Model Name, Type
Override, Base URL, Chat Path, API Key Env); the API key hint and the chat path hint are the descriptions of their
fields; the fields marked with an asterisk (Name, Base URL, Model Name) carry `aria-required` and the asterisk is hidden
from assistive technology. The icon buttons (edit, duplicate, delete) are named "Edit provider", "Duplicate provider"
and "Delete provider". The enable toggles (provider, model configurations, modal, each model config) are named
switches (`role="switch"`, `aria-checked`; names "Enable provider", "Model Configurations", "Enabled" and "Enable
{config name}"). Below 640 px the model configuration list stacks above its form. The admin key prompt's field is named
"Admin API key" and its row wraps. Text, field borders and switch tracks use the roles checked in
`design-system/contrast.md`. The error banner is an alert and the loading spinner a status message with text. Test
results use colour and an icon plus text. Current facts, not a promise.
