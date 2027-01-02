# Spec Delta: dev-seed

## Purpose

Fills a development instance with invented example entries, moves entries between instances, and shows that an instance is
a development instance.

## ADDED Requirements

### Requirement: Development switch

Example entries SHALL be applied only when `DEVELOPMENT_INSTANCE` is true. It SHALL be off by default and independent of
`ENVIRONMENT`.

#### Scenario: Off by default

- **WHEN** the service starts with `DEVELOPMENT_INSTANCE` unset, once with `ENVIRONMENT` unset and once with
  `ENVIRONMENT=development`
- **THEN** no example entry is read or written (`cmd/server/entries_test.go`)

#### Scenario: Invalid switch

- **WHEN** `DEVELOPMENT_INSTANCE` is `maybe`
- **THEN** loading the configuration fails and names the variable (`internal/config/development_test.go`)

#### Scenario: Command refused

- **WHEN** `pipimink seed` runs without the switch
- **THEN** it exits with `1`, says that this is no development instance, and never opens the database
  (`cmd/server/entries_test.go`)

### Requirement: Only missing entries are added

The seed SHALL add missing entries and SHALL never change or delete an existing one. An entry it handled once SHALL not be
added again unless a person asks for it.

#### Scenario: Edited entry

- **WHEN** an example task and the judge panel were edited and the seed runs again, also with `--again`
- **THEN** every stored field of both is unchanged (`internal/database/entries_live_test.go`)

#### Scenario: Deleted entry

- **WHEN** an example task was deleted and the seed runs, then runs with `--again`
- **THEN** it is absent after the first run and present after the second (`internal/database/entries_live_test.go`)

#### Scenario: Entry with the same key

- **WHEN** a person has a task with the id of an example before the first seed, and deletes it afterwards
- **THEN** the seed neither changes it nor adds the example later (`internal/database/entries_live_test.go`)

#### Scenario: Two processes

- **WHEN** two seeds run at the same time on an empty database
- **THEN** both succeed and every entry exists once (`internal/database/entries_live_test.go`)

#### Scenario: Built-in tasks arrive

- **WHEN** `pipimink seed` runs on an empty database before the first start of the service
- **THEN** all built-in tasks and the example tasks are stored (`cmd/server/entries_live_test.go`)

### Requirement: Entries that need a model

A placeholder SHALL be resolved only to an enabled model of the catalog. Without a match the entry SHALL be skipped with a
note and tried again after the next reload of the models and after a model was switched on.

#### Scenario: Placeholder table

- **WHEN** placeholders are resolved against catalogs with no match, one match, several matches, a match only among
  disabled models, and two judges whose first match has the same family; and when `any_of` is empty, has 11 patterns, or
  a pattern of 2 or 65 characters
- **THEN** the results follow design D2, and the same catalog in another order gives the same result;
  the four bad lists make the document invalid (`internal/entries/document_test.go`)

#### Scenario: Catalog arrives later

- **WHEN** a development instance starts with no model and the models are loaded later
- **THEN** the judge panel is skipped with `no_model` at start and added after the reload without a restart
  (`cmd/server/entries_test.go`)

#### Scenario: Model switched on later

- **WHEN** the only match is a disabled model and an admin switches it on with `PATCH /models/{name}/enable`, also while
  another seed job runs
- **THEN** the judge panel is added without a restart and exists once (`cmd/server/entries_test.go`)

#### Scenario: No model call

- **WHEN** the seed runs at start, after a reload and by command
- **THEN** no request reaches a provider and no benchmark run starts (`cmd/server/entries_test.go`)

### Requirement: Example settings

A setting SHALL count as missing only when neither the process environment nor `.env` has a value for it. Settings SHALL be
applied at the start of the service, before they are first used.

#### Scenario: Set and unset settings

- **WHEN** one example setting is set in the environment, one in `.env` and one nowhere, and the service starts
- **THEN** only the last is written and used (`cmd/server/entries_test.go`)

#### Scenario: Cache uses the example

- **WHEN** a development instance starts with no value for `SELECTION_CACHE_TTL`
- **THEN** the decision cache of this same process uses the value of the example file (`cmd/server/entries_test.go`)

#### Scenario: Command leaves settings out

- **WHEN** `pipimink seed` runs with no example setting set
- **THEN** `.env` is unchanged, the output says that the service adds settings at its next start, and the exit code is
  `0` (`cmd/server/entries_test.go`)

#### Scenario: Read-only configuration

- **WHEN** the same start has `CONFIG_READONLY=true`
- **THEN** no file is written, the setting is skipped with `read_only`, and all other entries are added
  (`cmd/server/entries_test.go`)

#### Scenario: Model and provider stay together

- **WHEN** a document has the three model selection settings and the instance has only `MODEL_SELECTION_PROVIDER`
- **THEN** none of the three is written (`cmd/server/entries_test.go`)

### Requirement: Report

The seed SHALL report what it added and what it skipped with the reason. It SHALL not log names or texts of a private
file.

#### Scenario: Report of both files

- **WHEN** the public file and a private file each have one entry that is added and one that is skipped
- **THEN** the log has the public ones by kind and name, the private ones by kind and position, and the counts; it holds
  no name, prompt or expectation of the private file and not its path (`cmd/server/entries_test.go`)

#### Scenario: Chosen model is shown

- **WHEN** a judge panel with placeholders is added
- **THEN** the report names the chosen model and provider of each judge (`cmd/server/entries_test.go`)

### Requirement: Private file

`SEED_FILE` SHALL name a second document of the same format that is applied before the public one.

#### Scenario: Shared key

- **WHEN** both files have a task with the same id
- **THEN** the task of the private file is stored (`cmd/server/entries_test.go`)

#### Scenario: Broken private file

- **WHEN** `SEED_FILE` names a missing file, a directory, an unreadable file, a file of 8 MiB plus one byte, broken JSON, a
  document of version 99, one with an unknown field and one with an invalid task, and each path, field and value has a
  marker text
- **THEN** each time the service starts, adds the public examples and logs the cause code of design D7; `pipimink seed`
  exits with `1` and prints the same code; neither output has the marker or the path (`cmd/server/entries_test.go`)

#### Scenario: Database error with a private entry

- **WHEN** the database refuses an entry of the private file with an error text that holds its id
- **THEN** service and command report `database_error` with section and position and without the id
  (`cmd/server/entries_test.go`)

### Requirement: Public example file

The public file SHALL be valid and hold no secret, address, email address or provider name.

#### Scenario: File check

- **WHEN** the embedded file is checked
- **THEN** it passes the validation, every id starts with `example-`, and no value matches the patterns for an address, an
  email address, a key or a `provider` field (`internal/entries/examples_test.go`)

#### Scenario: Example category works

- **WHEN** the embedded file is checked with the rules of `benchmark-v2` for tasks and categories
- **THEN** every task has an expectation, and `example-recipes` has two enabled, scored tasks, is active and is routable
  (`internal/entries/examples_test.go`)

### Requirement: Every stored kind has an example

Every table SHALL have an example entry or an exception with a reason, found by a test that needs no list of tables.

#### Scenario: Every stored kind

- **WHEN** the tables named by the source of the schema are compared with the kinds and the exceptions
- **THEN** each is in exactly one of them, each kind has an entry in the public file and each exception has a reason
  (`internal/entries/kinds_test.go`)

#### Scenario: Forgotten kind

- **WHEN** the same check gets a fixture with one more table, and one with an exception for a table that does not exist
- **THEN** it fails both times and names the table (`internal/entries/kinds_test.go`)

#### Scenario: Source equals database

- **WHEN** all migrations ran on an empty database
- **THEN** its tables, without the version table, equal those found in the source
  (`internal/database/entries_live_test.go`)

### Requirement: Export

An admin SHALL be able to export tasks, categories, judges and portable settings as one document. It SHALL hold no result,
user, group, token, key, provider configuration or address. An export that this version could not import SHALL be refused
with the reasons.

#### Scenario: Content of the export

- **WHEN** an instance has an edited and an unedited built-in task, an own task, a category, judges, results, a user, a
  token, and a value in every setting
- **THEN** the export has the edited and the own task, the category, the judges and the settings of design D5 and nothing
  else (`cmd/server/entries_handlers_test.go`)

#### Scenario: Fixed list of fields

- **WHEN** the field names of every type of the document are listed
- **THEN** they equal the fixed list of the test (`internal/entries/document_test.go`)

#### Scenario: Limits of the export

- **WHEN** an instance has 1000 tasks and a document of at most 8 MiB, then 1001 tasks, then fewer tasks with more than
  8 MiB
- **THEN** the first export is `200` and its import is accepted, the other two are `409 not_portable` with the limit as
  reason (`cmd/server/entries_handlers_test.go`)

#### Scenario: Old task

- **WHEN** a stored task has a prompt of 32000 characters, then one of 32001, then no yardstick, then an old category
  name that a new save refuses
- **THEN** the first export is accepted by the import of an empty instance, each of the others is `409 not_portable` and
  names the task and the problem (`cmd/server/entries_handlers_test.go`)

#### Scenario: Setting outside the range

- **WHEN** the environment sets `BENCHMARK_CONCURRENCY=50`, then only `SELECTION_CACHE_TTL` to `1500ms`, `500ms` and
  `1m30s`
- **THEN** the first three exports are `409 not_portable` and name the key, the last has `90s`
  (`cmd/server/entries_handlers_test.go`)

#### Scenario: Portable settings

- **WHEN** the registry is checked
- **THEN** the portable keys are exactly those of design D5, and none has the type `url`, `secret` or `text`
  (`internal/config/development_test.go`)

#### Scenario: Access to both paths

- **WHEN** export and import are called without credentials, with a user token and with the admin key
- **THEN** only the admin key is accepted (`cmd/server/entries_handlers_test.go`)

### Requirement: Import

An admin SHALL be able to import such a document on any instance. By default it SHALL only add; with `mode=overwrite` it
SHALL also replace entries of the same key. It SHALL never delete.

#### Scenario: Add

- **WHEN** a document with one existing and one new task is imported on an instance without the development switch
- **THEN** the new task is added, the existing one is unchanged and listed with `exists`
  (`cmd/server/entries_handlers_test.go`)

#### Scenario: Overwrite

- **WHEN** the same document is imported with `mode=overwrite`
- **THEN** the existing task has the values of the document and is listed as overwritten, and a task that the document
  does not name is unchanged (`cmd/server/entries_handlers_test.go`)

#### Scenario: Move

- **WHEN** the export of one database is imported with `mode=overwrite` into an empty second one that started once, and
  the second starts again
- **THEN** the export of the second equals that of the first (`cmd/server/entries_live_test.go`)

#### Scenario: Invalid document

- **WHEN** a document has another version, an unknown field, a duplicate id or a setting that is not portable, or the mode is
  `replace`
- **THEN** the answer is `400` and neither the database nor `.env` is written (`cmd/server/entries_handlers_test.go`)

#### Scenario: Invalid setting values

- **WHEN** a document with one new task has a cache TTL of `abc`, `5`, `1500ms` or `99999999999999h`, a concurrency of
  `0`, `21`, `2.5` or `"3"`, a toggle `"yes"`, or only two of the three model selection keys
- **THEN** each answer is `400` with the key, and neither the database, `.env` nor the running configuration changed
  (`cmd/server/entries_handlers_test.go`, values in `internal/config/development_test.go`)

#### Scenario: Setting references

- **WHEN** a document names a selection provider that is not configured, then a configured one with a model that is not in
  the catalog
- **THEN** the group is skipped with `unknown_provider`, then `unknown_model`, no key of it is written, and the other
  entries are added (`cmd/server/entries_handlers_test.go`)

#### Scenario: Environment wins

- **WHEN** a document is imported with `mode=overwrite` while the environment has `BENCHMARK_CONCURRENCY` and
  `MODEL_SELECTION_MODEL`
- **THEN** both, and the whole model selection group, are skipped with `set_in_environment`, and `.env` and memory keep
  their values (`cmd/server/entries_handlers_test.go`)

#### Scenario: Settings cannot be saved

- **WHEN** the database entries are stored and writing `.env` then fails
- **THEN** the answer is `200`, lists the entries as added and every setting with `write_failed`, and the same import
  succeeds later (`cmd/server/entries_handlers_test.go`)

#### Scenario: Settings wait for the restart

- **WHEN** an import writes the model selection group and `BENCHMARK_CONCURRENCY`, and the configuration is loaded again
  as at a start
- **THEN** `restart_required` names all four keys, `GET /admin/settings` has the old values before the restart, and all
  four new values are active after it (`cmd/server/entries_handlers_test.go`)

#### Scenario: Settings page unchanged

- **WHEN** the existing tests of `PATCH /admin/settings` run
- **THEN** they pass without a change (`cmd/server/settings_handlers_test.go`)

#### Scenario: Size and content type

- **WHEN** a body has exactly 8 MiB, one byte more, or the content type `text/plain`
- **THEN** the answers are `200`, `413` and `415` (`cmd/server/entries_handlers_test.go`)

#### Scenario: Failure in the middle

- **WHEN** the database refuses the second of three entries
- **THEN** the answer is `500`, none of the three is stored, and neither answer nor log has the id or text of an entry
  (`cmd/server/entries_live_test.go`)

#### Scenario: Audit without content

- **WHEN** an export and an import succeed
- **THEN** each has one audit entry with the actor and counts, the import also with the mode, and neither these nor the
  log has a name, prompt or expectation (`cmd/server/entries_handlers_test.go`)

### Requirement: Development marker

A development instance SHALL show its commit and build time. Any other instance SHALL reveal neither.

#### Scenario: Status of a development instance

- **WHEN** `GET /admin/status` is called without credentials on a development instance with known commit and build time
- **THEN** the answer has `development: true`, `commit` and `buildTime` (`cmd/server/status_handler_test.go`)

#### Scenario: Status of any other instance

- **WHEN** the same binary runs without the switch
- **THEN** the answer has none of the three fields (`cmd/server/status_handler_test.go`)

#### Scenario: Invalid build values

- **WHEN** the commit is `my-host` or the time is `yesterday`
- **THEN** that value counts as unknown and is left out (`internal/buildinfo/buildinfo_test.go`)

#### Scenario: Build arguments

- **WHEN** the check of the `RUN` line gets a commit with a space, a quote or `;`, and a time with a space
- **THEN** it ends with an error before `go build`; with valid and with empty values it passes
  (`internal/buildinfo/dockerfile_test.go`, which runs the check taken from the `Dockerfile` with `sh`)

#### Scenario: Tab title

- **WHEN** the console loads with a status with all three fields, with `development` only, and with none
- **THEN** the title is `DEV 65dab1b 2027-01-02 09:37 UTC · PiPiMink Console` for those values, `DEV · PiPiMink Console`,
  and `PiPiMink Console`, and the page content is the same in all three (`web/console/src/App.test.tsx`)
