# Proposal: dev-seed

## Why

The owner gets a development instance that follows `main` and wants to try every new feature at once, without typing in
the same entries again. Today a new instance has only the built-in benchmark tasks and prompts. Every later 2.0 change
adds more kinds of entries that somebody would have to create by hand.

The same file format also solves a second need: moving tasks, categories, judges and settings between two instances.

## What Changes

- **Example file**: `internal/entries/examples.json`, embedded in the binary: invented benchmark tasks with expectations,
  one own category with terms, a judge panel and settings. Profiles, clients and cost tiers join with
  `routing-profiles` M1.
- **Development instance**: new variable `DEVELOPMENT_INSTANCE`, default off. Only then does the service add missing
  examples at start, after each reload of the models and after a model was switched on, and only then does `pipimink seed`
  work. The start is the complete way; the command adds everything except settings and says so. Anywhere else the
  command refuses before it opens the database.
- **Adds only**: an entry that exists is never changed. An example that a person deleted stays deleted; PiPiMink
  remembers what it placed. `pipimink seed --again` brings deleted examples back.
- **Models by placeholder**: an example names model families in order of preference; without a match in the catalog it is
  skipped with a note and tried again after the next reload of the models.
- **Private file**: `SEED_FILE` names a second file of the same format, applied before the public one.
- **Export and import**: `GET /admin/entries/export` and `POST /admin/entries/import` (admin), independent of the
  development switch. Import adds what is missing; `mode=overwrite` also replaces entries of the same key. It never
  deletes. Setting values are checked before any write, and an export that could not be imported is refused with reasons.
- **Marker**: on a development instance `GET /admin/status` also gives `development`, `commit` and `buildTime`, and the
  browser tab title shows them. The marker on the page comes with `console-2`.
- **Rule with a test**: every table of the schema is either a kind with an example or an exception with a reason.

## Capabilities

### New Capabilities

- `dev-seed`: example entries, development switch, export and import of entries, development marker.

### Modified Capabilities

None.

## Impact

- Code: `main.go` (subcommand), new `internal/entries/` (format, validation, example file) and `internal/buildinfo/`, new
  `cmd/server/entries.go` and `entries_handlers.go`, `cmd/server/server.go` (start order), `models.go` and `handlers.go` (hooks),
  `settings_handlers.go` (shared function), `status_handler.go`, `internal/config/`, `internal/database/` (one migration,
  insert functions), `web/console/src/App.tsx` and `api/status.ts` (tab title), `Dockerfile`, `docs/`, `SETUP.md`,
  `.env.example`, `CHANGELOG.md`.
- Database schema: additive migration 3, one new table `seeded_entries`. The previous release ignores it.
- HTTP API: two new admin paths; three optional fields in `GET /admin/status`, absent unless the instance is a
  development instance.
- Environment variable names: `DEVELOPMENT_INSTANCE`, `SEED_FILE` (both optional).
- `providers.json` fields: none.
- Docker image: two optional build arguments `COMMIT` and `BUILD_TIME`; an image built without them is as before.
- An existing instance in proxy mode changes nothing: without the switch no example is read or written.
- Other plans: migration numbers of `router-decision-api`, `gateway-catalog` and `routing-profiles` move up by one; each
  later 2.0 change gets one task line for its examples.

## Out of scope

- Building or publishing an image from `main`, and running the development instance.
- A console page for export and import (backlog); the visible marker (`console-2`).
- Example providers, keys, users, groups, sign-in, tokens or results.
- Moving users, tokens, keys, providers, results, system prompts or model facts between instances.
- Synchronising two instances or deleting entries by import.
