# Design: dev-seed (plan only)

## Context

Read in the code on `65dab1b`, 2027-01-02:

| Finding | Where | Consequence |
| --- | --- | --- |
| `ENVIRONMENT` is `development` when unset | `internal/config/config.go` | it cannot be the switch: most production instances would count as development (D1) |
| Built-in tasks are written only into an empty table | `SeedBenchmarkTasksIfEmpty` | defaults first, examples second (D3) |
| Settings live in `.env` and the process environment, not in the database; a write fails with `CONFIG_READONLY` | `dotenv.go`, `readonly.go` | own rule for "missing" (D5) |
| `PATCH /admin/settings` changes `.env` and memory, not the process environment | `settings_handlers.go` | "set" means set in either place (D5) |
| Every change of the model list ends in `loadModelsFromDatabase` | `cmd/server/models.go`, `handlers.go` | one hook is enough (D3) |
| `GET /admin/status` is public | `status_handler.go` | production must reveal nothing new (D8) |
| The image is built with `-buildvcs=false` and without `.git` | `Dockerfile`, `.dockerignore` | commit and time come as build arguments (D8) |
| CI has no PostgreSQL | `openspec/project.md`, backlog | the rule's test must work without a database (D9) |

State the build starts from: `benchmark-v2` M1 is merged. It brings categories, judges, `benchmark_settings` and the
expectation of a task, with their validation.

## Goals / Non-Goals

Goal: an empty or half-filled development instance shows every feature with sensible entries, and nothing a person did is
undone. Non-goals: see the proposal, "Out of scope".

## Decisions

### D1 Development switch (decided)

`DEVELOPMENT_INSTANCE` is a boolean, default `false`. A value that is no boolean is a load error. It is read from the
environment, is no setting of the console and joins `reservedNames`, as does `SEED_FILE`. `ENVIRONMENT` keeps its
meaning. At start a development instance logs `Development instance: example entries are on`.

`SEED_FILE` without the switch is ignored with one warning that does not name the path.

### D2 One format (normative)

One JSON document for the public file, the private file, export and import:

```json
{ "format": "pipimink-entries", "version": 1,
  "categories": [], "tasks": [], "judges": [], "benchmark_settings": {}, "settings": {} }
```

- Every section is optional. Field names are those of the admin API of the same kind (`benchmark-v2` D3, D16), without
  `updated_at`, `is_builtin`, `family` and `severity`.
- `routing-profiles` adds the section `routing`. It holds that change's version 2 document unchanged, so there is no
  second format for profiles. Its own export and import stay for profiles alone.
- Keys: category name, task id, setting key. The judge panel is one entry with the key `panel`.
- Validation uses the functions of the admin handlers. An unknown field or section, a duplicate key, another format or
  version, more than 1000 tasks or more than 8 MiB makes the whole document invalid. So an older instance refuses a newer
  file instead of dropping parts of it.
- **Placeholder**: in place of `provider` and `model` a judge may have `"any_of": ["claude", "gpt"]`. Matching is a
  case-insensitive substring of the name of an enabled model. The first pattern with a match wins, then the smallest pair
  (name, provider). A judge skips models of a family that an earlier judge of the panel has. An entry counts as a whole:
  one placeholder without a match skips all of it (`no_model`).

`internal/entries` holds types, parsing and the embedded file. It imports nothing from `cmd/server` or
`internal/database`.

### D3 When examples are applied (decided)

1. `PrepareSchema`.
2. The present start-up defaults, moved unchanged from `Run` into `prepareDefaults`. They come first, so the built-in
   tasks always arrive. `benchmark-v2` M4 changes its insert inside this function.
3. Load the models from the database.
4. On a development instance: apply `SEED_FILE`, then the public file. The private file wins a shared key because it
   comes first.

On the first start the catalog is empty, so entries with a placeholder are skipped. After every later successful
`loadModelsFromDatabase` the same step runs again as a background job (`goJob`), one at a time. No person has to do
anything.

`pipimink seed` runs the steps 1 to 4 once in its own process and ends. It exits with `1` when the switch is off, before
it opens the database, and when a file is invalid or the database fails; skipped entries are no error; an unknown
argument exits with `2`. It leaves settings out (reason `at_next_start`), because two processes writing `.env` could lose
a person's change.

An error at start is logged and the service starts anyway. An invalid `SEED_FILE` is skipped as a whole and the public
file still applies. No step calls a model or starts a benchmark.

### D4 Remembering what was placed (owner decision 1)

Migration 3, `internal/database/migrations/sql/00003_seeded_entries.sql`:

```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS seeded_entries (
    kind       TEXT NOT NULL,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (kind, name));
```

For each entry, in one transaction: insert the key into `seeded_entries` with `ON CONFLICT DO NOTHING`. No new row means
it was handled before, so nothing happens. Otherwise insert the entry with `ON CONFLICT DO NOTHING`. An entry a person
had made under that key is kept and remembered too. An entry skipped for a reason is not remembered, so it is tried again.

Two processes that start together wait for each other at the key, so each entry is placed once. The judge panel is
inserted only into an empty table, under `LOCK TABLE benchmark_judges IN SHARE ROW EXCLUSIVE MODE`.

`--again` skips the check of the memory, not the check of the entry: deleted examples return, edited ones stay.

### D5 Settings (decided)

- A setting is missing when it is neither in the process environment nor in `.env` with a non-empty value. Settings are
  not remembered in D4: they cannot be deleted in the console, and a container without a volume loses `.env`.
- They are applied only at start, before the listener opens, through the function that `PATCH /admin/settings` uses
  (taken out of the handler, same checks). With `CONFIG_READONLY` they are skipped with `read_only`.
- Models depend on their provider, so two groups are added only when no key of the group is set:
  `MODEL_SELECTION_PROVIDER`, `MODEL_SELECTION_MODEL`, `DEFAULT_CHAT_MODEL`; and `BENCHMARK_JUDGE_PROVIDER`,
  `BENCHMARK_JUDGE_MODEL`.
- **Positive list**: `SettingDef` gets `Portable bool`, default `false`. Only portable settings are exported or accepted
  in a document. They are the five keys above, the four `SELECTION_CACHE_*` keys and `BENCHMARK_CONCURRENCY`.
- Never portable: addresses, keys, names of services, sign-in and token rules, sizes of the database pool, and the
  switches that start benchmark runs (they cost money on the target). A new setting stays out until somebody marks it.

### D6 Export and import (owner decision 2)

Both are admin paths by the existing `/admin/` rule and need no development instance, because a move may target
production. They never read or write `seeded_entries`.

| Method and path | Result |
| --- | --- |
| `GET /admin/entries/export` | `200` document of D2 with `Content-Disposition: attachment` and `Cache-Control: no-store`; `409 {"error":"too_large"}` above 8 MiB |
| `POST /admin/entries/import?mode=add` (default) or `overwrite` | `200 {"mode","added":[{kind,name}],"overwritten":[...],"skipped":[{kind,name,reason}]}` |

Errors of import, before any write: `400 invalid_mode`, `400 invalid_document` with `field` and `message`, `413
too_large`, `415 unsupported_media_type` (only `application/json`, so a form of another site cannot reach it).

- **Export** holds own tasks, built-in tasks that differ from their default, all stored categories, the stored judge
  panel, `benchmark_settings` and portable settings that are set. It holds no result, user, group, token, key, provider,
  address or audit entry. User subjects of `routing-profiles` stay out as well, because their names are often email
  addresses; clients are included.
- **The file is private**: it holds the operator's real prompts and expectations. `SETUP.md` and the Swagger text say so,
  and that it does not belong in a public repository.
- **Import** checks the whole document, then writes all database entries in one transaction, then the settings. Reasons
  for a skip: `exists`, `no_model`, `unknown_provider`, `unknown_category`, `limit`, `read_only`, `write_failed`.
- `mode=overwrite` replaces an entry of the same key. Entries that the document does not name stay. Whether a task is
  built in is decided by the target. `benchmark_settings` always exists, so only `overwrite` changes it.
- One audit entry `entries.import` with mode and counts. No name, prompt or expectation is logged.

### D7 Report (decided)

Seed and import share the function that applies a document and its result. The seed logs one line per entry that was added
or skipped and one line with the counts; when nothing was added or skipped it logs only the counts. Entries of the public
file appear by kind and name. Entries of `SEED_FILE` appear by kind and position (`tasks[3]`), because their names can be
private and logs travel.

### D8 Marker (owner decision 3)

- `internal/buildinfo` has `Commit` and `Time`, set with `-ldflags -X` from the build arguments `COMMIT` and
  `BUILD_TIME`. A commit that is not 7 to 40 hex digits or a time that is not RFC 3339 counts as unknown, so a build
  argument cannot publish other text.
- `GET /admin/status` gets `development`, `commit` and `buildTime`, each left out when empty. They are filled only on a
  development instance; on any other the answer is byte for byte as before. The commit belongs to a public repository,
  and the operator chose to run a development instance, so no sign-in is needed.
- **Tab title**, on a development instance: `DEV 65dab1b 2027-01-02 09:37 UTC · PiPiMink Console`; unknown parts are left
  out. Otherwise it stays `PiPiMink Console`. The owner allowed exactly this text change without a design. Any visible
  marker waits for the approved frames of `console-2`.

### D9 The rule and its test (normative)

`internal/entries/kinds_test.go` finds the tables by itself: it reads every `CREATE TABLE` in the non-test files of
`internal/database/` and in `internal/database/migrations/sql/`. So it runs in `go test -short` and in CI. Each table must
be in exactly one of two maps of the test: table to section, or table to reason. A section needs at least one entry in
the public file. An entry for a table that no longer exists fails too. A live test compares the tables found in the
source with those of a migrated database, so a table created in another way is not missed.

Exceptions at the start:

| Tables | Reason |
| --- | --- |
| `models`, `model_facts` | come from the real catalog; invented facts would be wrong |
| `benchmark_results`, `benchmark_runs`, answers, verdicts, scores and the other result tables of `benchmark-v2` | results, never invented |
| `benchmark_settings`, `system_prompts` | rows with defaults exist after every start |
| `auth_providers`, `users`, `groups`, `routing_rules`, `user_api_tokens` | sign-in and access come from the environment |
| `routing_decisions`, `audit_log`, `seeded_entries` | written by the service, not by a person |

Providers and API keys are not in the database and come from the environment; the file format has no place for them.
What the test cannot see is a new field of an existing kind. For that each later change has its own task line.

### D10 Public examples (decided)

Ids start with `example-`. The file holds three tasks (one German; each with an expectation; one in the own category), the
own category `example-recipes` with description, example prompts and terms, a panel of two judges with placeholders over
all families of `benchmark-v2` D5, and the settings `SELECTION_CACHE_TTL` and `BENCHMARK_CONCURRENCY`. Tasks are switched
on, so a run shows them; only a person starts a run. A test refuses an address, an email address, a provider name or a
key-like text in the file.

### D11 Order and other plans

After `benchmark-v2` M1, because categories, judges and expectations exist only then. Before `router-decision-api` M1 (the
router's service) and before `routing-profiles`. `router-decision-api` M0 may run beside it. `benchmark-v2` M2 starts
after it, because both edit the start of the service.

| Plan | Overlap | Solution |
| --- | --- | --- |
| `benchmark-v2` D14, task 5.3 | new built-in tasks at start; 61 enabled tasks in a new database | its insert stays in `prepareDefaults`, before the examples; the count holds because the switch is off by default |
| `router-decision-api`, `gateway-catalog`, `routing-profiles` | migration numbers 3, 4, 5 | now 4, 5, 6 |
| `routing-profiles` D4, D5 | own document, import and a file that fills an empty store | the document becomes the section `routing`; its file fills the store before the examples; the store gets a form that works inside a given transaction |
| `console-2` | visible marker | one task there, frames in its design session |
| `release-2-0` D5 | more fields in the public status | independent; both only add fields |

## Test plan

| File | Covers |
| --- | --- |
| `internal/entries/document_test.go` | format, limits, placeholders |
| `internal/entries/examples_test.go` | public file valid, nothing private |
| `internal/entries/kinds_test.go` | the rule (D9) |
| `internal/config/development_test.go` | switch, portable list |
| `internal/database/entries_live_test.go` | memory, edits, two processes, tables (PostgreSQL) |
| `cmd/server/entries_test.go` | start order, hook, settings, report, command |
| `cmd/server/entries_handlers_test.go` | export, import, access, limits |
| `cmd/server/entries_live_test.go` | one transaction, move between two databases (PostgreSQL) |
| `internal/buildinfo/buildinfo_test.go`, `cmd/server/status_handler_test.go` | marker |
| `web/console/src/App.test.tsx` | tab title |

## Owner decisions (2027-01-02)

1. **Deleted examples** stay deleted; the service remembers what it placed (D4).
2. **Import** only adds by default and overwrites on explicit request (D6).
3. **Marker** first in the browser tab title only; visible on the page with the new console (D8).

## Risks / Trade-offs

- [The switch is set on a real instance by mistake] → it only adds entries named `example-…`, a judge panel where none is
  stored, and unset settings; the start log and the tab title show it.
- [Examples make a benchmark run more expensive] → three tasks, and no run starts by itself because of them.
- [A judge panel of placeholders picks an unsuitable model] → a person changes it once; it is never touched again.
- [`overwrite` changes the yardstick of a production instance] → only on explicit request, with a list of what was
  overwritten; `SETUP.md` recommends an export of the target first.
- [A table is put on the list of exceptions out of convenience] → the reason is in the diff and is reviewed.

## Migration Plan

Deploy as usual: migration 3 runs at start or with `pipimink migrate`. Going back to the previous release needs no step;
the extra table is ignored.
