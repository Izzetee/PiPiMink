# Tasks: df-readiness

Three PRs in the order of design D1, each cut from `main`: section 1 is PR (a) (guardrail, owner merge only), section 2
PR (b), section 3 PR (c). Before each commit: `git diff --cached` passes the secret grep with `0`; stage explicit paths
only. Test data that looks like a secret or an address is assembled at run time (design D9).

## 1. PR (a): agent rules and workflow (guardrail)

- [ ] 1.1 Add the section `## Dark Factory runs` before `## Agent team and workflow` with the content of design D2, the
  pointer sentence in the introduction and the `scripts/df-check.sh` line in "Checks before reporting"; check: the
  `agent-rules` scenarios "One section", "No Pi dependency", "Pi team stays valid", "Flow terms present", "Merge rule
  present", "Secret and guardrail rules named" and "Sandbox rules named" hold, and `npx markdownlint-cli2 AGENTS.md`
  passes
- [ ] 1.2 Extend the guardrail paths (design D3) in the three places of `AGENTS.md`, the count line of
  `.pi/skills/run-iteration/SKILL.md` and the rules block of all nine `.pi/agents/*.md`; check: the scenario "Same
  paths, identical blocks" holds, and piping the seven new sample paths of scenario "New paths counted" through the new
  count command prints `7` and the four ordinary paths of "Ordinary paths not counted" print `0`
- [ ] 1.3 Accept persona commit addresses in the public text check (design D4, the scheme of owner decision Q5); check:
  `printf '%s@%s\n' coordinator dark-factory.localhost 1+a users.noreply.github.com a b.example.dev` piped into the new
  commit author command prints `1` (shell only; the format keeps whole addresses out of every committed file)
- [ ] 1.4 Add `CLAUDE.md` with the single line `@AGENTS.md`; check: scenario "Import line" prints `1`
- [ ] 1.5 Add `.github/workflows/df-sandbox.yml` (design D8) with the action SHAs, the BuildKit digest and the trivy
  digest already pinned in `ci.yml` and `release.yml`; check: scenarios "Path-filtered triggers" and "Write
  permissions only on main" of `df-sandbox-image`, and the `ci-pipeline` scenarios "All actions pinned", "No dangerous
  trigger" and "Only GITHUB_TOKEN" print their expected values; the `Workflow Lint` job of the PR is green
- [ ] 1.6 PR (a) checks: `npx markdownlint-cli2 "**/*.md" "#node_modules"`, `openspec validate --all --strict`, the
  secret grep and the public text check of `AGENTS.md` on the branch diff and commit messages print `0`; the guardrail
  count prints a number above `0`, so the PR text says "owner merge only"; check: each reports as stated

## 2. PR (b): sandbox image, check commands, DF docs

- [ ] 2.1 Write `df/sandbox/Dockerfile` and `df/sandbox/.trivyignore` (design D7, owner decision Q4); check: scenarios
  "All bases pinned", "Nothing copied from the context" and "Go matches go.mod" print their expected values, and the
  `DF Sandbox Image` workflow of the PR builds, passes the smoke steps ("Default user", "Arbitrary UID") and the scan
- [ ] 2.2 Write `scripts/safety-check.sh` (design D9) with the patterns of `AGENTS.md` copied byte for byte; check: in a
  scratch clone, a commit that adds a secret-shaped line built with `printf` makes it print `fail secret-diff 1` without
  the line and exit `1`, `--text` on a file with an RFC 1918 address built with `printf` counts it, a missing base
  names `--base`, and on this branch it prints only `ok` lines
- [ ] 2.3 Write `scripts/df-check.sh` without `--db` (design D9); check: `local-checks` scenarios "Clean tree", "A failing
  check" (with a temporarily unformatted file, reverted), "No tracked change" and "No forbidden reference" in the sandbox
  image (`docker run --rm --user 1000:1000 -e HOME=/tmp -v "$PWD":/w -w /w <image> scripts/df-check.sh`), and the
  script also runs on macOS with `/bin/bash`
- [ ] 2.4 Add `--db` (design D9); check: scenarios "Live tests run" and "Root refused" in the sandbox image
- [ ] 2.5 Write `tests/df_rules_test.go` (design D9 points 1 to 6, `runScript` pattern of `tests/scripts_test.go`);
  check: `go test -short ./tests/...` passes, and changing one character of a pattern in `scripts/safety-check.sh` makes
  it fail (checked by hand, reverted)
- [ ] 2.6 Write `docs/df/personas.md` (design D5, models of owner decision Q3, addresses of Q5): per persona the handle,
  display name, description of at most 500 characters, harness, provider and model, delegation, and a system prompt
  outline that points to the DF section of `AGENTS.md`; the protocol of D5; what stays with the Pi team or the owner;
  check: each persona has one heading of the form ``### `<handle>` `` (`grep -c '^### `' docs/df/personas.md` prints
  `6`), every description passes an `awk` length check of 500 characters, markdownlint passes
- [ ] 2.7 Write `docs/df/project.md` (design D6, key of owner decision Q2): project fields, push checks, hidden paths,
  branch settings, egress table with Go, Node and (later) Rust hosts, the open forge credential as owner addendum,
  first steps (pilot `user-token-expiry`); check: markdownlint passes and the public text check on the file prints `0`
  (no instance address, secret reference or other private detail)
- [ ] 2.8 PR (b) checks: `scripts/df-check.sh` in the sandbox image built from this branch reports `0 fail`;
  `scripts/df-check.sh --db` reports `0 fail`; the guardrail count prints `0`; check: each reports as stated

## 3. PR (c): OpenSpec revisions and new changes

- [ ] 3.1 Apply the common revisions C1 to C6 of design D10 to the eight open changes (a "Dark Factory execution"
  section in each `tasks.md`, final checks through the check commands, `--db` for live database checks,
  `git fetch origin main` before diff checks, guardrail edits as Handoff items, design gates as dependencies); check:
  `grep -c '^## Dark Factory execution' openspec/changes/<change>/tasks.md` prints `1` and
  `grep -c 'scripts/df-check.sh' openspec/changes/<change>/tasks.md` at least `1` for each of the eight changes, and
  `grep -c 'with PostgreSQL' openspec/changes/*/tasks.md` lines all name `--db`
- [ ] 3.2 Apply the per-change findings and splits of design D10 for `router-decision-api`, `gateway-catalog` and
  `routing-profiles`; check: `grep -cE '^- \[ \] 5\.2[ab] ' openspec/changes/router-decision-api/tasks.md`,
  `grep -cE '^- \[ \] 2\.1[ab] ' openspec/changes/gateway-catalog/tasks.md` print `2`,
  `grep -cE '^- \[ \] 4\.1[abc] ' openspec/changes/routing-profiles/tasks.md` prints `3`, and each split task names its
  scenarios
- [ ] 3.3 Apply the per-change findings of design D10 for `brand-2`, `console-2` and `release-2-0` (reference platform,
  M0 dependency, splits of console-2 4.1 and 7.1 and release-2-0 6.1, consolidated `AGENTS.md` owner item); check: the
  split tasks exist with their scenarios, `grep -c 'linux/amd64' openspec/changes/brand-2/tasks.md` prints at least `1`,
  and `grep -c 'AGENTS.md' openspec/changes/release-2-0/tasks.md` at least `1` in the Handoff
- [ ] 3.4 Apply the findings of design D10 for `gateway-auto-routing` and `router-core-rust` (relation to P1, plan
  section, split 2.2, dependency order, one home for the benchmark tests, Rust in the image at M1, M2 guardrail part);
  check: `grep -cE '^- \[ \] 2\.2[ab] ' openspec/changes/gateway-auto-routing/tasks.md` prints `2` and
  `grep -c 'gateway-auto-routing' openspec/changes/router-core-rust/tasks.md` at least `1`
- [ ] 3.5 Update `openspec/project.md`: the DF roadmap table of design D11, the finished phase-2 table reduced to a
  "Done" line, the token expiry item removed from the backlog; check: for each directory under `openspec/changes/`
  except `archive`, `grep -c` of its name in `openspec/project.md` prints at least `1`, and markdownlint passes
- [ ] 3.6 Write the change `openspec/changes/user-token-expiry/` from design D12 (proposal with impact and out of scope,
  design with decisions and PR text, `user-api-tokens` delta with scenarios, tasks with checks and Handoff); check:
  `openspec validate user-token-expiry --strict` passes
- [ ] 3.7 Write the change `openspec/changes/console-api-tokens/` from design D13 (design states that the look needs an
  owner-attended `design-iteration` first and has no approval line yet; build tasks start with the gate check);
  check: `openspec validate console-api-tokens --strict` passes and
  `grep -c '^design: approved ' openspec/changes/console-api-tokens/design.md` prints `0`
- [ ] 3.8 PR (c) checks: `openspec validate --all --strict`, markdownlint, the secret grep and the public text check
  through `scripts/safety-check.sh` (and `--text` on the PR text) print `0`; the guardrail count prints `0`; check:
  each reports as stated

## Handoff

- Owner merges PR (a) himself (guardrail paths); PRs (b) and (c) by the owner or on his GO line.
- Owner, after PR (b) is merged: the `DF Sandbox Image` run on `main` publishes the image; set the GHCR package
  `pipimink-df-sandbox` to public (or give the DF instance a pull secret), verify it with `cosign verify` (identity of
  `df-sandbox.yml`) and `docker buildx imagetools inspect`, and copy the digest from the job summary.
- Owner, DF plan addendum: the forge credential (a GitHub App installed on this repository only, or a fine-grained bot
  token for this repository with Contents, Pull requests and Issues read/write and Metadata read) as a DF credential
  reference; confirm that branch protection keeps the bot from merging into `main`.
- Owner, in the DF instance: model providers per Q3; the six personas of `docs/df/personas.md` with commit addresses per
  Q5 (and, only for Q5 B or C, the signing keys registered on the bot account); the project of `docs/df/project.md` (key
  per Q2, image digest, Security tab, subtask merges, agent branches); the project egress rules; instance deny rules for
  harness telemetry hosts; optional forge webhooks.
- Owner starts the DF pilot: a `coordinator` task for `user-token-expiry`.
- Owner runs the Penpot design sessions with the Pi team (`brand-2`, then `console-2` together with
  `console-api-tokens`) before their UI milestones.
- Owner, before the 2.0 tag: the consolidated `AGENTS.md` update listed in the `release-2-0` Handoff.

## Workflow follow-up

- Archive the change (`openspec archive df-readiness --yes`) after PR (c) is merged, in the next change's first commit or
  a small PR of its own.
