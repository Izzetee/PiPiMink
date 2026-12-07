# Section: setup

Shown instead of the console shell, not at a route. Code: `web/console/src/pages/SetupPage.tsx` (first-run wizard),
`web/console/src/pages/LoginPage.tsx` (sign-in), chosen in `web/console/src/App.tsx`. This section has no console type
file; its few types stay inline in the pages.

## Purpose

Take a fresh instance to a first working state, and let a returning visitor sign in when the instance requires it.

## User flows

**Setup wizard** (shown while the instance has no admin API key and no models):

1. "Welcome to PiPiMink" with three step indicators: Secure, Connect, Discover.
2. **Secure**, "Set an admin API key": enter a key or generate a random one; "Continue" saves it and signs the browser
   in. The note says the key protects the console and the admin APIs and should be stored safely. A skip button moves
   on without saving.
3. **Connect**, "Add a provider": pick a template (OpenAI, Anthropic, Google Gemini, OpenRouter, Local (Ollama)); a
   template that needs a key shows an input for its environment variable. "Continue" saves the key and creates the
   provider; "Skip for now" moves on.
4. **Discover**, "Discover models": "Discover Models" queries the providers ("Querying providers...") and shows the
   result; "Go to Console" finishes the wizard.

Closing note: "You can change all of these settings later in the Console."

**Login** (shown when OAuth is enabled and there is no session):

1. Heading "PiPiMink Console", "Sign in to continue".
2. The OAuth button starts the redirect login at `/auth/login`.
3. Or enter the "Admin API Key" and choose "Sign in with API Key"; the key is kept in the browser and the console
   opens at Models.

## UI elements

Centred card on the slate page background; step indicators as an ordered list with icons; template choices; a visible text input for the admin API key (setup step 1, shown in the clear), password inputs for
provider keys and for the login key; a generate-key button; primary indigo action buttons; inline red error text.

## States

- **Loading**: while the status loads, the shell's full-screen spinner is shown.
- **Saving**: the action button shows a spinner and is disabled.
- **Error**: inline red text under the step ("Failed to save admin key", "Failed to add provider", "Failed to discover
  models").
- **Disabled**: "Sign in with API Key" stays disabled while the key field is empty.
- **Done**: after "Go to Console" the status reloads and the console appears.

## API

No console type file (none: types stay inline in the pages). Client: `web/console/src/api/status.ts` and the settings,
API key, provider and model clients.

- `GET /admin/status` (public): admin key configured, providers configured, provider and model count, OAuth enabled.
- `PATCH /admin/settings` (`ADMIN_API_KEY`), `PUT /admin/api-keys/{envVarName}`, `POST /providers`,
  `POST /models/discover`.
- `GET /auth/login`, `GET /auth/callback` (OAuth), `GET /auth/me`.

## Accessibility

The wizard and the login form are single-column forms; Text, field borders and switch tracks use the roles checked in
`design-system/contrast.md`. The step indicators are an ordered list named "Setup progress"; the current step carries
`aria-current="step"` and a completed step reads "(done)" next to its hidden check icon. The admin API key field is
named by the step heading "Set an admin API key"; while its save error shows, the error text is its description and the
field is `aria-invalid`. The provider key field is labelled by its variable name and described by the provider error
while it shows; the login key field is labelled "Admin API Key". The provider templates are a group named "Provider
template" whose buttons carry `aria-pressed`. The generate-key button is named "Generate random key". The three errors
(admin key, provider, discovery) are alerts. The provider key and the login key fields are password inputs; the admin
API key field of setup step 1 is a plain text input, so the key is visible while typed or generated. Current facts,
not a promise.
