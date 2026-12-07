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
2. **Create or edit a task**: "New Task" opens an inline form above the list (an edit opens it inside the task's card): task name, category (existing or new), scoring method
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
- **Signed-in non-admin** (OAuth session, role `user`, no admin API key): the navigation still lists this page, but the page itself is replaced by the admin access state of the shell ("Admin access required", see `shell/spec.md` States); it makes no admin request. The state offers the admin key field when the instance reports an admin key. A stored key that the server rejects is removed and the state appears without a reload.

## API

Console types: `web/console/src/types/config-and-benchmarks.ts`. Client: `web/console/src/api/config.ts`.

- `GET/POST /admin/benchmark-tasks`, `DELETE /admin/benchmark-tasks/{id}`.
- `GET /admin/system-prompts`, `PUT /admin/system-prompts/{key}` for the three tagging prompts.
- `GET /benchmarks/leaderboard`, `GET /models/{name}/benchmark-results`.
- `POST /models/benchmark`, `POST /models/tag` (the test preview tags one model, then reads its tags with `GET /models`).

## Accessibility

The tabs are a tab list named "Config sections" (`role="tablist"`, `aria-selected`, only the selected tab in the Tab
order, ArrowLeft and ArrowRight wrapping, Home and End, a `tabpanel` named by its tab). Visible labels are tied to their
fields (task form: Task Name, Category, Prompt, Scoring Method, Judge Strictness, Expected Answer; tagging prompts:
Model); the prompt text areas are named by their heading and described by the text below it; the scoring method
description and the strictness hint are the descriptions of their fields. The judge criteria rows are a group named
"Judge Criteria" with fields named "Criterion {n} name" and "Criterion {n} description". The task form's "Status" is a
switch (`role="switch"`, `aria-checked`) named "Status"; its visible text "Enabled" or "Disabled" shows the state. The
thumbs icons convey meaning with text next to them. Cards expand with a chevron button. The task enable toggle is a
named switch (`role="switch"`, `aria-checked`, label "Enable {task name}"). Below 640 px the task result name column and
the criterion name field narrow. Text, field borders and switch tracks use the roles checked in
`design-system/contrast.md`. The inline task form takes focus on its first field (task name) when it opens and returns
it to the button that opened it ("New Task" or the card's edit button) when it closes. The delete confirmation of a
task card is a group named "Delete {task}?" with focus on "Cancel"; "Cancel" returns focus to the delete button and a
confirmed deletion moves it to the page content (`main`). Dialogs: the run dialog ("Run Benchmarks", focus on "Select
All") carry `role="dialog"` (`alertdialog` for a confirmation without fields, described by its message) with
`aria-modal="true"`, named by their visible title; opening moves focus to the first control (`data-autofocus`), Tab and
Shift+Tab wrap inside, Escape cancels as the cancel button does, and closing returns focus to the opener, or to `main`
when the opener is gone (`hooks/useDialog.ts`); their close buttons are named "Close". The admin key prompt's field is
named "Admin API key" and its row wraps. The error banner is an alert and the loading spinner a status message with
text. Current facts, not a promise.
