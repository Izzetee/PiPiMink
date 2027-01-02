# Tasks: dev-seed (plan only)

Section 1 is this planning change. Sections 2 to 6 are the build tasks, one pull request; they stay unticked here. "Test
first" means the named test is written and seen failing before the code.

## Dark Factory execution

The build runs in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of the
`AGENTS.md` section "Dark Factory runs".

- Units: one coordinator task and one pull request into `main`; the owner merges it. A numbered task is one `implementer`
  iteration (`base_task` = the coordinator task, `depends_on` the previous iteration with kind `done`), followed by a
  `reviewer` task. `security` runs for 2.1, 3.2, 4.1, 4.2 and 5.1 and once for the whole pull request. `a11y-reviewer` runs
  for 5.2.
- Order: `depends_on` `benchmark-v2` M1 (kind `done`). `router-decision-api` M0 may run beside it. `router-decision-api` M1
  and `benchmark-v2` M2 `depends_on` this change.
- Migration: first command `git ls-tree --name-only origin/main internal/database/migrations/sql/`; when number 3 is
  taken, use the next free one and tell the coordinator to have the open plans corrected.
- No real model and no provider key is used in a test. No test file holds an address or a key-like text.
- Completion per role as in the `AGENTS.md` section.

## 1. Plan (this change)

- [x] 1.1 Proposal, design, spec and tasks with the owner's three answers; check: `openspec validate dev-seed --strict`
- [x] 1.2 Order, migration numbers and one line in each later 2.0 change; check: `openspec validate --all --strict` and
  markdownlint pass

## 2. Format, file and rule

- [ ] 2.1 Test first: `internal/config/development_test.go`, then `DEVELOPMENT_INSTANCE`, `SEED_FILE`, the reserved names
  and `Portable` (D1, D5); check: "Invalid switch" and "Portable settings" pass
- [ ] 2.2 Test first: `internal/entries/document_test.go`, then types, parsing, limits and placeholders (D2); check:
  "Placeholder table" and a table of invalid documents pass
- [ ] 2.3 Test first: `internal/entries/examples_test.go` and `kinds_test.go` with its fixtures, then `examples.json` (D9,
  D10); check: "File check", "Every stored kind" and "Forgotten kind" pass

## 3. Seed

- [ ] 3.1 Test first: `internal/database/entries_live_test.go` and the latest version in `migrate_sqlmock_test.go`, then
  migration 3, its exception in `kinds_test.go` and the insert functions, which take a transaction (D4); check: "Edited entry", "Deleted entry", "Entry with
  the same key", "Two processes" and "Source equals database" pass under `scripts/df-check.sh --db`
- [ ] 3.2 Test first: settings cases in `cmd/server/entries_test.go`, then the shared function taken out of
  `handlePatchSettings` and the settings rule (D5); check: "Set and unset settings", "Read-only configuration" and "Model
  and provider stay together" pass, and no existing settings test is changed
- [ ] 3.3 Test first: start and reload cases in `cmd/server/entries_test.go`, then `prepareDefaults`, the seed at start,
  the hook, `SEED_FILE` and the report (D3, D7); check: "Off by default", "Catalog arrives later", "No model call",
  "Report of both files", "Shared key" and "Broken private file" (service part) pass
- [ ] 3.4 Test first: command cases, then `pipimink seed [--again]` in `main.go` (D3); check: "Command refused", "Broken
  private file" (command part) and, under `scripts/df-check.sh --db`, "Built-in tasks arrive" pass

## 4. Export and import

- [ ] 4.1 Test first: export cases in `cmd/server/entries_handlers_test.go`, then the export with Swagger text (D6); check:
  "Content of the export" and "Access to both paths" (export part) pass
- [ ] 4.2 Test first: import cases there and in `cmd/server/entries_live_test.go`, then the import with audit and Swagger
  (D6); check: every scenario of the requirement "Import" and "Access to both paths" pass under `scripts/df-check.sh --db`

## 5. Marker

- [ ] 5.1 Test first: `internal/buildinfo/buildinfo_test.go` and `cmd/server/status_handler_test.go`, then the package, the
  status fields with Swagger and the two build arguments in `Dockerfile` (D8); check: "Invalid build values", "Status of a
  development instance" and "Status of any other instance" pass; a `go build` with the two `-X` flags of the `Dockerfile`
  succeeds; the CI job `Image Build And Scan` builds without the arguments
- [ ] 5.2 Test first: `web/console/src/App.test.tsx`, then the tab title and nothing else in the console (D8); check: "Tab
  title" passes and `git diff --name-only origin/main -- web/console` lists only `App.tsx`, `App.test.tsx` and
  `api/status.ts`

## 6. Docs and final checks

- [ ] 6.1 `SETUP.md` section "Development instance and moving entries" (switch, command, private file, deleted examples,
  export is private, overwrite, build arguments), both names in `.env.example`, `CHANGELOG.md`; check: markdownlint passes
  and `grep -c 'DEVELOPMENT_INSTANCE' .env.example SETUP.md` prints at least `1` per file
- [ ] 6.2 `./scripts/generate-swagger.sh` leaves `docs/` unchanged and `scripts/df-check.sh --db` passes; check: `0 fail`
- [ ] 6.3 `scripts/safety-check.sh --base origin/main` and `--only text --text <PR text file>`; check: only `ok` lines

## Handoff

- **S-H1 `AGENTS.md`** (guardrail path, owner). Add under "Conventions" together with the merge of this change:

  > - A change that adds something a person can create also adds an example entry to `internal/entries/examples.json`, or an
  >   exception with a reason in `internal/entries/kinds_test.go`. A new field of an existing kind is shown in an example.
  >   Examples are invented and hold no address, name or key.

  The two API rows `GET /admin/entries/export` and `POST /admin/entries/import`, the two variable names and the key file
  `internal/entries/` join the consolidated update of `release-2-0`.
- **S-H2 Development instance** (owner, outside this repository): set `DEVELOPMENT_INSTANCE=true`, build the image from
  `main` with the build arguments `COMMIT` and `BUILD_TIME`, and mount a private file for `SEED_FILE` if wanted. No
  workflow here publishes an image from `main`.
- **S-H3 Visible marker**: one frame in the `console-2` design session.
