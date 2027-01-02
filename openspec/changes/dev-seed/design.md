# Design: dev-seed (plan only)

## Context

Read in the code on `65dab1b`, 2027-01-02:

| Finding | Where | Consequence |
| --- | --- | --- |
| `ENVIRONMENT` is `development` when unset | `internal/config/config.go` | it cannot be the switch: most production instances would count as development (D1) |
| Built-in tasks are written only into an empty table | `SeedBenchmarkTasksIfEmpty` | defaults first, examples second (D3) |
| Settings live in `.env` and the process environment, not in the database; a write fails with `CONFIG_READONLY` | `dotenv.go`, `readonly.go` | own rule for "missing" (D5) |
| `PATCH /admin/settings` checks keys but hardly any value, writes `.env`, then memory and the process environment | `settings_handlers.go`, `SetSettingValue` | documents get their own check of values before any write (D5) |
| `.env` never replaces a variable the environment already has | `config.Load` (`godotenv.Load`) | a change of such a variable would be lost at the next start (D5) |
| The client copies the cache settings when it is built, before `Run` | `server.Start`, `decision_cache.go` | example settings are applied before that (D3) |
| Refresh, tagging and discovery end in `loadModelsFromDatabase`; switching a model on does not | `cmd/server/models.go`, `handleSetModelEnabled` | two hooks (D3) |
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
- `internal/entries` has types of its own with every field listed. A database or handler type is never written into a
  document, so a later field gets out only when somebody adds it here. A test compares the field names with a fixed list.
- Keys: category name, task id, setting key. The judge panel is one entry with the key `panel`.
- **One check for both directions**: `entries.Parse` checks a document with the rules of a new save in the admin
  handlers, and setting values by D5. Unknown fields or sections, a duplicate key, another format or version, more than
  1000 tasks or more than 8 MiB are problems too. It collects at most 20 problems (`field`, `name`, `message`). Import
  refuses a document with a problem; export runs the same function on its own result (D6). So an older instance refuses
  a newer file instead of dropping parts of it.
- **Placeholder**: in place of `provider` and `model` a judge may have `"any_of": ["claude", "gpt"]`, 1 to 10 patterns of
  3 to 64 characters. Matching is a case-insensitive substring of the name of an enabled model. The first pattern with a
  match wins, then the smallest pair (name, provider). A judge skips models of a family that an earlier judge of the
  panel has. An entry counts as a whole: one placeholder without a match skips all of it (`no_model`). Export never
  writes a placeholder.
- **Profiles, clients and cost tiers** join with `routing-profiles` M1 as the sections `routing` and `routing_models`.
  That change owns their rules, build and tests (its D13). Until then both are unknown sections.

`internal/entries` holds types, parsing and the embedded file. It imports nothing from `cmd/server` or
`internal/database`.

### D3 When examples are applied (decided)

The start of the service is the one complete way:

1. `PrepareSchema`.
2. On a development instance: read both files and apply their settings (D5). This is in `server.Start`, before
   `llm.NewClient`, so the cache of this process already uses them.
3. In `Run`: the present start-up defaults, moved unchanged into `prepareDefaults`. They come before the examples, so the
   built-in tasks always arrive. `benchmark-v2` M4 changes its insert inside this function.
4. Load the models from the database.
5. On a development instance: apply the other entries of `SEED_FILE`, then of the public file. The private file wins a
   shared key because it comes first; the same order holds in step 2.

On the first start the catalog is empty, so entries with a placeholder are skipped. Step 5 runs again as a background job
(`goJob`) after each later successful `loadModelsFromDatabase` and after `PATCH /models/{name}/enable` switched a model
on. The job reads the enabled models from the database, not from memory. Only one job runs at a time; a request during a
job leads to one more job after it. Reset and delete only take models away, so they need no hook.

`pipimink seed` adds everything except settings: it runs steps 1, 3, 4 and 5 once in its own process and ends. Two
processes writing `.env` could lose a person's change, so settings wait for the service. The command says so in its last
line: `Settings are not part of this command; the service adds them at its next start`. Its help and `SETUP.md` say the
same. It exits with `1` when the switch is off, before it opens the database, and when a file is invalid or the database
fails; skipped entries are no error; an unknown argument exits with `2`.

An error at start is logged and the service starts anyway. An invalid `SEED_FILE` is skipped as a whole and the public
file still applies. No step calls a model or starts a benchmark.

**Reading `SEED_FILE`**: a regular file only, at most 8 MiB plus one byte are read.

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

- **Positive list**: `SettingDef` gets `Portable bool`, default `false`. Only portable settings are exported or accepted
  in a document: `MODEL_SELECTION_PROVIDER`, `MODEL_SELECTION_MODEL`, `DEFAULT_CHAT_MODEL`, `BENCHMARK_JUDGE_PROVIDER`,
  `BENCHMARK_JUDGE_MODEL`, the four `SELECTION_CACHE_*` keys and `BENCHMARK_CONCURRENCY`.
- Never portable: addresses, keys, names of services, sign-in and token rules, sizes of the database pool, and the
  switches that start benchmark runs (they cost money on the target). A new setting stays out until somebody marks it.
- **Values are checked before any write**, in the new `config.CheckSettingValue`, used for documents only: the JSON type
  that fits the setting, a whole number for a number, `SettingDef.Validation` with minimum, maximum and pattern, and a
  duration that Go can parse. A bad value is a problem of the document (D2). `PATCH /admin/settings` keeps its behaviour.
- **Groups**: the first three keys form one group, the two judge keys another. A document has all keys of a group, each
  with a value, or none; else it is invalid. A group is written or skipped as a whole.
- **References** are checked before any write too: the provider is configured here (`unknown_provider`), the model of the
  provider is in the stored catalog, and `DEFAULT_CHAT_MODEL` is in it under any provider (`unknown_model`). They depend
  on the target, so the group is skipped and listed; the rest of the document applies.
- **Environment first**: `config.Load` notes which setting keys the process environment has before it reads `.env`. Such
  a key is never written, also not with `overwrite`, because the next start would undo it. It is skipped with
  `set_in_environment`, its whole group with it.
- **Missing** means: no non-empty value in the environment or in `.env`. The seed and `mode=add` write a setting only then, a
  group only when none of its keys is set; else `exists`. Settings are not remembered in D4: they cannot be deleted in
  the console, and a container without a volume loses `.env`.
- **Writing**: one call of the function that `PATCH` uses for its write (`.env` once for all keys, then memory), taken out
  of the handler, under `settingsMutex`. With `CONFIG_READONLY` all are skipped with `read_only`. When `.env` cannot be
  written, memory stays as it was and all are skipped with `write_failed`.
- **Effect**: at start at once (D3, step 2). After an import the cache settings act from the next start, as after `PATCH`;
  the answer names them in `restart_required`. The other portable settings are read at each use.

### D6 Export and import (owner decision 2)

Both are admin paths by the existing `/admin/` rule and need no development instance, because a move may target
production. They never read or write `seeded_entries`.

| Method and path | Result |
| --- | --- |
| `GET /admin/entries/export` | `200` document of D2 with `Content-Disposition: attachment` and `Cache-Control: no-store`; `409 {"error":"not_portable","problems":[...]}` |
| `POST /admin/entries/import?mode=add` (default) or `overwrite` | `200 {"mode","added":[{kind,name}],"overwritten":[...],"skipped":[{kind,name,reason}],"restart_required":[...]}` |

Errors of import, before any write: `400 invalid_mode`, `400 {"error":"invalid_document","problems":[...]}`, `413
too_large`, `415 unsupported_media_type` (only `application/json`, so a form of another site cannot reach it).

- **Export** holds own tasks, built-in tasks that differ from their default, all stored categories, the stored judge
  panel, `benchmark_settings` and portable settings that are set; a group with one set key is written completely, with the
  values in effect. Durations are written in whole seconds (`120s`). It holds no result, user, group, token, key,
  address setting, provider configuration or audit entry. Provider and model names of judges and settings are included.
- **What cannot be imported is not exported.** An entry from before `benchmark-v2` can break a limit that holds for a new
  save (`benchmark-v2` D3): a longer prompt, no yardstick, an old category name. Then, and above 1000 tasks or 8 MiB,
  the export answers `409 not_portable` and names each entry and its problem, so the admin can shorten or delete it.
  Accepting old values instead would need a second set of limits on every target.
- **The file is private**: it holds the operator's real prompts and expectations and the names of his providers. `SETUP.md`
  and the Swagger text say so, that it does not belong in a public repository, and, as `benchmark-v2` D10 does, that
  every task prompt goes to the benchmarked models and the judges, so no task may hold confidential text.
- **Import** checks the whole document and the references, then writes all database entries in one transaction, then the
  settings. When the settings fail after the commit, the database entries stay, the answer is `200` and lists the
  settings with `write_failed`; the same import can be repeated. Reasons for a skip: `exists`, `no_model`,
  `unknown_provider`, `unknown_model`, `unknown_category`, `limit`, `set_in_environment`, `read_only`, `write_failed`.
- `mode=overwrite` replaces an entry of the same key. Entries that the document does not name stay. Whether a task is
  built in is decided by the target. `benchmark_settings` always exists, so only `overwrite` changes it.
- Import and export each write one audit entry, `entries.import` with mode and counts, `entries.export` with counts, both
  with the actor. No name, prompt or expectation is logged.

### D7 Report (decided)

Seed and import share the function that applies a document and its result. The seed logs one line per entry that was added
or skipped and one line with the counts; when nothing was added or skipped it logs only the counts. Entries of the public
file appear by kind and name. Entries of `SEED_FILE` appear by kind and position (`tasks[3]`), because their names can be
private and logs travel; setting keys are public names and appear as they are. An entry with a placeholder also shows the
model and provider it got.

**Errors about `SEED_FILE`** are a fixed code and, where known, section and position, in the service and in the command:
`missing`, `unreadable`, `not_a_file`, `too_large`, `invalid_json`, `unsupported_version`, `unknown_field`,
`invalid_entry`, `database_error`. Example: `Private entries not applied: invalid_entry tasks[3]`. The path, a field
value, an entry name, the unknown field's name and the text of the wrapped error never appear: Go's file errors contain
the path, JSON errors a field, and PostgreSQL errors a value.

### D8 Marker (owner decision 3)

- `internal/buildinfo` has `Commit` and `Time`, set with `-ldflags -X` from the build arguments `COMMIT` and
  `BUILD_TIME`. A commit that is not 7 to 40 hex digits or a time that is not RFC 3339 counts as unknown, so a build
  argument cannot publish other text.
- The `RUN` line of the `Dockerfile` first refuses a `COMMIT` with a character outside `0-9a-f` and a `BUILD_TIME` with
  one outside `0-9TZ:.+-`, then uses both in quotes. So no value can add a linker flag or a command. Empty is allowed.
- `GET /admin/status` gets `development`, `commit` and `buildTime`, each left out when empty. They are filled only on a
  development instance; on any other the answer is byte for byte as before. The commit belongs to a public repository,
  and the operator chose to run a development instance, so no sign-in is needed.
- **Tab title**, on a development instance: `DEV 65dab1b 2027-01-02 09:37 UTC · PiPiMink Console`; unknown parts are left
  out. Otherwise it stays `PiPiMink Console`. The owner allowed exactly this text change without a design
  ("Owner decisions" below; his merge of this plan is the record on `main`). Any visible marker waits for the approved
  frames of `console-2`.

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

Ids start with `example-`; no built-in task has such an id. The file holds:

- the own category `example-recipes` with description, example prompts and terms, and two tasks in it, one of them
  German, so the category is active and routable (`benchmark-v2` D10 needs two scored tasks);
- one task in a built-in category with a check by code;
- a panel of two judges with placeholders over all families of `benchmark-v2` D5;
- the settings `SELECTION_CACHE_TTL` and `BENCHMARK_CONCURRENCY`.

Each task has an expectation and is switched on, so a run includes it. The seed starts no run. A run starts by a person, or
by the schedule when `BENCHMARK_ENABLED` and `BENCHMARK_SCHEDULE_ENABLED` are both on; a configured schedule includes the
examples. The judges of the placeholder panel then receive their prompts, expectations and answers. A test refuses an
address, an email address, a provider name or a key-like text in the file.

### D11 Order and other plans

`benchmark-v2` M1, then `dev-seed`, then `router-decision-api` M1 (the router's service) and `benchmark-v2` M2. Categories,
judges and expectations exist only after the first; `benchmark-v2` M2 edits the start of the service too.
`router-decision-api` M0 may run beside all of them.

| Plan | Overlap | Solution |
| --- | --- | --- |
| `benchmark-v2` D14, task 5.3 | new built-in tasks at start; 61 enabled tasks in a new database | its insert stays in `prepareDefaults`, before the examples. It owns the built-in ids and brings missing ones back; `dev-seed` owns the `example-` ids and leaves deleted ones away. The count is for an instance without the switch. Its D14 and spec say so, with a restart test |
| `router-decision-api`, `gateway-catalog`, `routing-profiles` | migration numbers 3, 4, 5 | now 4, 5, 6; `release-2-0` checks 2 to 6 |
| `routing-profiles` D4, D5 | own document, import and a file that fills an empty store | its D13 defines both routing sections; its own export and import stay as they are |
| `console-2` | visible marker | one task there, frames in its design session |
| `brand-2` | may be built before this change | its check applies only when the test exists on `main` |
| `release-2-0` D5 | more fields in the public status | independent; both only add fields |

## Test plan

| File | Covers |
| --- | --- |
| `internal/entries/document_test.go` | format, field list, limits, placeholders |
| `internal/entries/examples_test.go` | public file valid, nothing private |
| `internal/entries/kinds_test.go` | the rule (D9) |
| `internal/config/development_test.go` | switch, portable list, values of settings, keys of the environment |
| `internal/database/entries_live_test.go` | memory, edits, two processes, tables (PostgreSQL) |
| `cmd/server/entries_test.go` | start order, hooks, settings, report, private file errors, command |
| `cmd/server/entries_handlers_test.go` | export, import, access, limits |
| `cmd/server/entries_live_test.go` | one transaction, move between two databases (PostgreSQL) |
| `internal/buildinfo/buildinfo_test.go`, `cmd/server/status_handler_test.go` | marker |
| `web/console/src/App.test.tsx` | tab title |

## Owner decisions (2027-01-02)

1. **Deleted examples** stay deleted; the service remembers what it placed (D4).
2. **Import** only adds by default and overwrites on explicit request (D6).
3. **Marker** first in the browser tab title only; visible on the page with the new console (D8).

## Review round 1

| Ids | Answer |
| --- | --- |
| R1 | D2; `routing-profiles` D13, tasks 4.4a and 4.4b |
| R2 | D3: the start is complete, settings come before the client; the command says what it leaves out |
| R3 | D2, D6: one check for both directions, `409 not_portable` |
| R4, S1 | D5, D6 |
| R5 | D3, second hook |
| R6 | D10 |
| R7 | D11; `openspec/project.md`, `benchmark-v2`, `router-decision-api`, `release-2-0`, `brand-2` |
| R8 | D11; `benchmark-v2` D14, spec, task 5.3 |
| R9 | D8, tasks 4.1, 4.2, 5.1, 5.2, S-H1; `console-2` spec |
| S2 | D7 |
| S3 | D2 limits, D7 report, D10 |
| S4 | D3 reading, task 6.1 |
| S5, S6, S8 | D6 |
| S7 | D2 field list |
| S9 | Risks, task 6.1 |
| S10 | D8 |
| S11 | Context |

## Risks / Trade-offs

- [The switch is set on a real instance by mistake] → it only adds entries named `example-…`, a judge panel where none is
  stored, and unset settings; the start log and the tab title show it. `SETUP.md` has the way
  back: switch off, delete the `example-` entries, check the judge panel and the two settings.
- [Examples make a benchmark run more expensive] → three tasks; a configured schedule includes them (D10), `SETUP.md` says so.
- [A judge panel of placeholders picks an unsuitable model] → the log names the chosen model and
  provider; a person changes it once; it is never touched again.
- [`overwrite` changes the yardstick of a production instance] → only on explicit request, with a list of what was
  overwritten; `SETUP.md` recommends an export of the target first.
- [A table is put on the list of exceptions out of convenience] → the reason is in the diff and is reviewed.

## Migration Plan

Deploy as usual: migration 3 runs at start or with `pipimink migrate`. Going back to the previous release needs no step;
the extra table is ignored.
