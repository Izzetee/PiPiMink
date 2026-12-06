# Section: config-and-benchmarks

Route `/console/config`. Code: `web/console/src/pages/ConfigPage.tsx`,
`web/console/src/components/config-and-benchmarks/`.

## Purpose

Define how models are judged (benchmark tasks) and how they describe themselves (tagging prompts), and show the
resulting scores.

## User flows

Two tabs: "Benchmarks" and "Tagging Prompts".

1. **Browse tasks**: filter by Builtin or Custom; expand a task card to see its prompt, judge criteria or expected
   answer and the model responses and scores recorded for it ("No results yet. Run benchmarks to see model scores.").
2. **Create or edit a task**: "New Task" opens a form: task name, category (existing or new), scoring method
   (Deterministic: exact match; Format: built-in validator, built-in tasks only; LLM Judge: structured criteria),
   judge criteria with "Add Criterion", judge strictness from Lenient (1) to Strict (5), expected answer, prompt,
   enabled status. Built-in tasks are marked "Builtin" and cannot be deleted.
3. **Enable, disable, delete** a task (delete asks "Confirm").
4. **Run benchmarks**: "Run Benchmarks" opens a dialog "Select models to evaluate against enabled tasks", then runs
   them in the background.
5. **Read the score matrix**: models by category.
6. **Edit tagging prompts**: three templates (System Prompt, User Prompt with system role, User Prompt without system
   role); "Save Prompts".
7. **Preview tagging**: "Test Preview" runs the prompt against one model and shows its strengths and weaknesses
   ("Results for …").
8. **Tagged Models**: expandable list of the current tags of each model.

## UI elements

Tab bar; task cards with category, scoring badge and enabled toggle; filter control; task form; run dialog with model
checkboxes; score matrix table; three text areas; preview result with strengths (thumbs up) and weaknesses (thumbs down)
lists; admin key prompt and error banner as elsewhere.

## States

- **Loading**: centred indigo spinner.
- **Empty**: "No benchmark tasks match the current filters."; no scores: "No results yet. Run benchmarks to see model
  scores."
- **Error**: dismissible banner.
- **Saving or previewing**: spinner on the button while the request runs.
- **Judge**: `Benchmark Judge: {model name}` is shown above the score matrix when the instance has a judge model and scores exist.
- **Signed-in non-admin** (OAuth session, no admin API key): the navigation still lists this page. Its admin API calls are answered with 401, and the console then leaves for `/auth/login` (`api/client.ts`); there is no permission or read-only state. The admin key prompt appears when the browser holds no stored key, whatever the role. Known gap: design a permission state.

## API

Console types: `web/console/src/types/config-and-benchmarks.ts`. Client: `web/console/src/api/config.ts`.

- `GET/POST /admin/benchmark-tasks`, `DELETE /admin/benchmark-tasks/{id}`.
- `GET /admin/system-prompts`, `PUT /admin/system-prompts/{key}` for the three tagging prompts.
- `GET /benchmarks/leaderboard`, `GET /models/{name}/benchmark-results`.
- `POST /models/benchmark`, `POST /models/tag` (the test preview tags one model, then reads its tags with `GET /models`).

## Accessibility

The tabs are plain buttons (no tablist roles). Form controls carry visible labels; the strictness control and the
thumbs icons convey meaning with text next to them. Cards expand with a chevron button. The task enable toggle is a named switch (`role="switch"`, `aria-checked`,
label "Enable {task name}"). Text, field borders and switch tracks use the roles checked in `design-system/contrast.md`. The task form and run dialog
are full-screen overlays without a promised focus trap. The error banner is an alert and the loading spinner a status message with text. Current facts, not a promise.
