# Tasks: gateway-auto-routing (milestones)

M1 and M2 are built from this change (no separate milestone changes); a checkbox closes when its PR is merged and its
check holds. Only work inside this repository is a checkbox. The export complements the router callout of
`router-decision-api` (P1) for gateways without callout support and is not part of the 2.0 release. It depends on P1 M2,
because both edit `auth_middleware.go`.

## Dark Factory execution

The build tasks run in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: milestone M1 (section 1) and milestone M2 (section 2) are each one coordinator task and one pull request into
  `main`; the owner merges each. A numbered build task (a split task such as `2.1a` counts as its own task) is one
  `implementer` iteration (`base_task` = the coordinator task, `depends_on` the previous iteration with kind `done`),
  followed by a `reviewer` task; `security` runs once per milestone and for every iteration that touches authentication,
  tokens, logging of request data, configuration write-back, scripts or Dockerfiles; `a11y-reviewer` for every iteration
  that changes `web/console/src`.
- Preconditions: `benchmark-v2` M3 merged (kind `done`; the export reads its evidence) and `router-decision-api` M2 merged (kind `done`; both changes edit
  `auth_middleware.go`); M2 `depends_on` M1 of this change (kind `done`).
- Final checks (section 3): `scripts/df-check.sh` (`scripts/df-check.sh --db` where a task names live database tests)
  and `scripts/safety-check.sh --only text --text <PR text file>` replace the by-hand list; each must report `0 fail` or
  only `ok` lines. Completion per role as in the `AGENTS.md` section: a PR owner reports `0 fail`, sets and checks the
  PR text and sees `ci-ok` green on the pushed head with `read_ci_status`; a review task names the reviewed head SHA.
- Diff checks that compare with `origin/main` start with `git fetch origin main` (through the Git proxy); the
  coordinator repeats them on its own branch before it completes.
- Owner items: edits of guardrail paths cannot be pushed by DF. The `/benchmarks/export` row of the API table in
  `AGENTS.md` goes to the consolidated update of `release-2-0`; see the Handoff.

## 0. Plan (this change)

- [x] 0.1 Proposal, design, specs and tasks written; check: `openspec validate gateway-auto-routing --strict` passes
- [x] 0.2 Plan hygiene; check: `openspec validate --all --strict` passes, markdownlint passes on the change files, the
  secret grep and the public text check on the branch diff print `0`

## 1. M1 Benchmark correctness

- [ ] 1.1 The runner and scorer are rewritten and tested by `benchmark-v2` M2 and M3; only what is still missing here:
  tests for `internal/benchmark` runner and scorer (deterministic scoring, judge parsing for the three provider
  formats, normalisation to [0, 1]); check: `go test -short ./internal/benchmark/...` passes with the new tests

## 2. M2 Export endpoint

- [ ] 2.1 Export rows from `EvidenceForRouter()` with judges (design D6) and tests; check: the scenarios "Scores
  match stored results" and "Mixed judges" pass
- [ ] 2.2a `docs/schemas/benchmark-export.v1.json` with the constraints of D7, the synthetic fixture
  `docs/schemas/testdata/benchmark-export.v1.example.json` and the schema test that validates the fixture; check: the
  schema test passes and the fixture has `schema_version` `"1"` (spec "Schema validation", fixture part)
- [ ] 2.2b Handler with entry filtering, `BENCHMARK_EXPORT_MAX_AGE`, the exact-path auth rule
  `path == "/benchmarks/export"` before the `/benchmarks/` prefix rule in `requiredLevel` (D2) and Swagger; check: the
  scenarios "Schema validation", "No results yet", "Old result", "Non-conforming model name", "Anonymous caller",
  "Service token" and "Content check" pass as Go tests, and `./scripts/generate-swagger.sh` output is committed
- [ ] 2.3 Docs: `SETUP.md` section on the export and the consumer pattern of design D8 (generic, no gateway
  configuration), `.env.example` name, `CHANGELOG.md`; check: markdownlint passes and the public text check prints `0`

## 3. Final checks (each PR)

- [ ] 3.1 `scripts/df-check.sh` covers the `AGENTS.md` check list (gofmt, vet, `go test -short ./...`, `go mod tidy`,
  lint, markdownlint, `openspec validate --all --strict`, secret scan); `./scripts/generate-swagger.sh` leaves `docs/`
  unchanged; check: `scripts/df-check.sh` reports `0 fail`
- [ ] 3.2 `git fetch origin main`, then `scripts/safety-check.sh --base origin/main` on the branch and
  `scripts/safety-check.sh --only text --text <PR text file>` (PR text and commit messages); check: each prints only
  `ok` lines
- [ ] 3.3 Adds its example entries (`dev-seed` D9): none expected (the export only reads); check: "Every stored kind"
  (`internal/entries/kinds_test.go`) passes

## Handoff

- Owner: the `/benchmarks/export` row of the API table in `AGENTS.md` is a guardrail edit DF cannot push; it joins the
  consolidated update listed in the `release-2-0` Handoff.
- An operator who wants gateway routing creates a service user and its `ppm_` token in their own instance and keeps
  the token in their own secret store; the token never enters this repository.
- The sync job and the gateway-side configuration (milestone M3, the reference consumer) are built against schema v1 in
  the operator's own deployment, outside this repository; the team does not build or run them.
