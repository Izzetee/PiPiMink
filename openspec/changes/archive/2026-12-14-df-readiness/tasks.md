# Tasks: df-readiness

Three PRs in the order of design D1 (plan gate Q1: C): section 1 is PR (a) on the plan branch `chore/df-readiness`
(plan artifacts, rules and enforcement; guardrail, owner merge only), section 2 PR (b) (DF-protected paths) and section
3 PR (c), both cut from `main` after (a) is merged. Before each commit: `git diff --cached` passes the
secret grep with `0`; stage explicit paths only. Test data that looks like a secret, an address or a host name is
assembled at run time (design D9); no committed file holds such a value.

## 1. PR (a): rules and enforcement (guardrail)

- [x] 1.1 Add the section `## Dark Factory runs` before `## Agent team and workflow` with the content of design D2, the
  pointer sentence in the introduction, the `scripts/df-check.sh` line in "Checks before reporting" and the sandbox
  image sentence after "A merge here never releases or deploys", without re-wrapping unrelated lines; check: the
  `agent-rules` scenarios "One section", "No Pi dependency", "Flow terms present", "Three gates named", "Commit and
  worktree rules named", "Text rules named", "Merge and approval rules present", "Secret, guardrail and Renovate rules
  named" and "Sandbox rules named" hold, and `npx markdownlint-cli2 AGENTS.md` passes
- [x] 1.2 Extend the guardrail paths (design D3): one "Guardrail paths" list in `AGENTS.md` that the workflow step 7 text
  and the hard stops bullet refer to, the new count command, the count line of `.pi/skills/run-iteration/SKILL.md` and
  the rules block of all nine `.pi/agents/*.md`; check: piping the sample paths of the scenarios "New root and nested
  paths counted", "Existing paths still counted" and "Ordinary and DF-only paths not counted" through the new command
  prints `27`, `6` and `0`, and the scenario "Same paths, identical blocks" holds
- [x] 1.3 Change the commit identity rule and the public text check (design D4, plan gate Q5: A): the identity item of
  "Public repository" says noreply-only for the Pi team and humans and names the persona scheme for DF personas
  (`<handle>@dark-factory.localhost`, a plain role name); persona addresses in the email allowlist; separate author (`%ae`) and committer (`%ce`) commands, the committer one also
  allowing exactly `^noreply@github\.com$`; a new names line for `%an`/`%cn`; check: the `agent-rules` scenario "Both
  identities in one rule" holds;
  `printf '%s@%s\n' coordinator dark-factory.localhost 1+a users.noreply.github.com a b.example.dev noreply github.com`
  piped into the new author command prints `2` and into the committer command prints `1` (shell only; the format keeps
  whole addresses out of every committed file); the scenario "Only intended lines removed" prints `0` on the branch diff
- [x] 1.4 Write `scripts/safety-check.sh` (design D9) with the patterns of `AGENTS.md` copied byte for byte; check: in a
  scratch clone with lines built by `printf`, the `local-checks` scenarios "PR text checked", "Staged diff before a
  commit", "Missing base", "Personal address of a commit author counted" and "Commit made by GitHub" hold, a secret-shaped line gives
  `fail secret-diff 1` without the line, "No forbidden
  reference" prints `0` for the file, it runs under macOS `/bin/bash`, and on this branch it prints only `ok` lines
- [x] 1.5 Write `tests/df_rules_test.go` (design D9 points 1 to 6, `runScript` pattern of `tests/scripts_test.go`),
  including the `agent-rules` scenario "GitHub-made commit accepted as committer only"; check:
  `go test -short ./tests/...` passes, and changing one character of a pattern in `scripts/safety-check.sh` or
  removing one sample path from the guardrail command makes it fail (checked by hand, reverted)
- [x] 1.6 Add the job `Public Text Check` to `.github/workflows/ci.yml` and to the `needs` of `ci-ok`, and list it in
  `.github/BRANCH_PROTECTION.md` (design D10, checkout of the PR head commit); check: the `ci-pipeline` scenarios "No
  patterns in the workflow" and "One accepted write scope in CI" hold, the job is green on a same-repository PR whose
  commits carry GitHub's committer address ("Renovate PR passes"), the job's script run locally in a scratch clone (base with a counting-nothing head
  script and a private-address line built with `printf`) fails as in "Base version judges the PR", and the job is green
  on PR (a)
- [x] 1.7 Add `.github/workflows/df-sandbox.yml` (design D8) with the action SHAs, the BuildKit digest and the trivy
  digest already pinned in `ci.yml` and `release.yml`, and `.github/df-sandbox.trivyignore` (header comment only); check:
  the `df-sandbox-image` scenarios "Path-filtered triggers", "Write permissions only on main" and "No cache, no build
  record, no cancelled publish", and the `ci-pipeline` scenarios "All actions pinned", "No dangerous trigger" and "Only
  GITHUB_TOKEN" print their expected values; the `Workflow Lint` job of the PR is green
- [x] 1.8 PR (a) checks: `npx markdownlint-cli2 "**/*.md" "#node_modules"`, `openspec validate --all --strict`,
  `scripts/safety-check.sh` and `--only text` on the PR text print only `ok` lines; `ci-ok` is green; the guardrail count
  prints a number above `0`, so the PR text says "owner merge only"; check: each reports as stated

## 2. PR (b): sandbox image, check command, DF docs

- [x] 2.1 Write `df/sandbox/Dockerfile`, `df/sandbox/package.json` and `df/sandbox/package-lock.json` (design D7, owner
  decision Q4); check: the `df-sandbox-image` scenarios "All bases pinned", "Only the npm manifests copied from the
  context", "No floating install", "Go matches go.mod" and "No Rust, no browser" hold, and the `DF Sandbox Image`
  workflow of the PR builds, passes the smoke steps ("Default user", "Database as UID 1000 and as an arbitrary UID") and
  the scan
- [ ] 2.2 Write `scripts/df-check.sh` without the database (design D9); check: the `local-checks` scenarios "Clean tree",
  "A failing check" (temporarily unformatted file, reverted), "No tracked change", "No forbidden reference" and "Offline
  after the first install" (second run with `--network none`) hold in the sandbox image
  (`docker run --rm --user 1000:1000 -e HOME=/tmp -v "$PWD":/w -w /w <image> scripts/df-check.sh`, Docker on the
  implementer's workstation), and the script also runs on macOS with `/bin/bash`
  Open: runs in the first Dark Factory pilot (Handoff)
- [x] 2.3 Add the preflight with mandatory and optional tools (design D9); check: scenarios "Missing mandatory tool" and
  "Missing optional tool" hold
- [ ] 2.4 Add `--db` and `--db-selftest` with libnss-wrapper for UIDs without a passwd entry (design D9); check:
  scenarios "Live tests run", "Setup failure never uses an inherited database" and "Root refused" hold, and the
  workflow smoke "Database as UID 1000 and as an arbitrary UID" passes
  Open: runs in the first Dark Factory pilot (Handoff)
- [x] 2.5 Write `tests/df_check_test.go` (design D9, stub tools on a minimal `PATH`, no network, no recursion); check:
  `go test -short ./tests/...` passes and covers the four cases of D9
- [x] 2.6 Write `docs/df/personas.md` (design D5, plan gate Q3 and Q5): per persona the handle, display name (role
  name), commit address scheme, description of at most 500 characters, harness `opencode`, capability tier (no model
  name), delegation, completion gate and a system prompt outline that points to the DF section of `AGENTS.md`; the
  reviewer's second model family when the instance offers one; the protocol of D5; what stays with the Pi team or the
  owner; check: each persona has one heading of the form ``### `<handle>` `` (``grep -c '^### `' docs/df/personas.md``
  prints `6`), `grep -c 'claude-code' docs/df/personas.md` prints `0`, every description passes an `awk` length check
  of 500 characters, markdownlint passes
- [x] 2.7 Write `docs/df/project.md` (design D6 and D7, plan gate Q2 and Q4): project fields; the forge credential and
  the branch-protection and tag settings as open owner decisions with their options and considerations, no
  prescription; the cosign verify command; push checks with the protected glob list; hidden paths; branch settings; the
  egress contract with the rule for any further host and the later Cargo hosts; the extension rule for Rust and
  Playwright; first steps (pilot `user-token-expiry`); check: markdownlint passes, `scripts/safety-check.sh --only text --text docs/df/project.md`
  prints only `ok` lines, and each sample path of the `agent-rules` guardrail scenarios is matched by a protected glob
  (review)
- [ ] 2.8 PR (b) checks: `scripts/df-check.sh` and `scripts/df-check.sh --db` in the sandbox image built from this
  branch report `0 fail`; `scripts/safety-check.sh` and `--only text` on the PR text print only `ok` lines; `ci-ok` is
  green; the guardrail count prints `0` and the PR text names the DF-protected paths; check: each reports as stated
  Open: runs in the first Dark Factory pilot (Handoff)

## 3. PR (c): OpenSpec revisions and new changes

- [x] 3.1 Apply the common revisions C1 to C6 of design D11 to the eight open changes (a "Dark Factory execution"
  section in each `tasks.md` with the role gates, final checks through the check commands, `--db` for live database
  checks, `git fetch origin main` before diff checks, owner items for guardrail and DF-protected edits, design gates read
  from `origin/main`); check: `grep -c '^## Dark Factory execution' openspec/changes/<change>/tasks.md` prints `1` and
  `grep -c 'scripts/df-check.sh' openspec/changes/<change>/tasks.md` at least `1` for each of the eight changes, every
  line of `grep 'with PostgreSQL' openspec/changes/*/tasks.md` names `--db`, and
  `grep -c 'git show origin/main:openspec/changes/' openspec/changes/{brand-2,console-2}/tasks.md` prints at least `1`
  for each
- [x] 3.2 Apply the per-change findings and splits of design D11 for `router-decision-api`, `gateway-catalog` and
  `routing-profiles`; check: `grep -cE '^- \[ \] 5\.2[ab] ' openspec/changes/router-decision-api/tasks.md`,
  `grep -cE '^- \[ \] 2\.1[ab] ' openspec/changes/gateway-catalog/tasks.md` print `2`,
  `grep -cE '^- \[ \] 4\.1[abc] ' openspec/changes/routing-profiles/tasks.md` prints `3`, and each split task names its
  scenarios
- [x] 3.3 Apply the per-change findings of design D11 for `brand-2`, `console-2` and `release-2-0` (reference platform,
  M0 dependency, the Playwright image extension as the first task of console-2 M1, splits of console-2 4.1 and 7.1 and
  release-2-0 6.1, consolidated `AGENTS.md` owner item); check: the split tasks exist with their scenarios,
  `grep -c 'linux/amd64' openspec/changes/brand-2/tasks.md` prints at least `1`, the first checkbox of the console-2 M1
  section names the sandbox image and Playwright, and `grep -c 'AGENTS.md' openspec/changes/release-2-0/tasks.md`
  prints at least `1` in the Handoff
- [x] 3.4 Apply the findings of design D11 for `gateway-auto-routing` and `router-core-rust` (relation to P1, plan
  section, split 2.2, dependency order, one home for the benchmark tests, the Rust image extension as the first task of
  M1, M2 guardrail part); check: `grep -cE '^- \[ \] 2\.2[ab] ' openspec/changes/gateway-auto-routing/tasks.md` prints
  `2`, `grep -c 'gateway-auto-routing' openspec/changes/router-core-rust/tasks.md` at least `1`, and the first checkbox
  of the router-core-rust M1 section names the sandbox image and Rust
- [x] 3.5 Update `openspec/project.md` (design D12): the DF roadmap table, the finished phase-2 table reduced to a "Done"
  line, the sandbox image note in "Where it runs", the token expiry item removed from the backlog; check: for each
  directory under `openspec/changes/` except `archive`, `grep -c` of its name in `openspec/project.md` prints at least
  `1`, and markdownlint passes
- [x] 3.6 Write the change `openspec/changes/user-token-expiry/` from design D13 (proposal with impact and out of scope,
  design with decisions and PR text, `user-api-tokens` delta with the scenarios named there, including "Lifetime settings
  are consistent" and "Bearer-authenticated token creation stays 403", tasks with checks and Handoff); check:
  `openspec validate user-token-expiry --strict` passes
- [x] 3.7 Write the change `openspec/changes/console-api-tokens/` from design D14 (design states that the look needs an
  owner-attended `design-iteration` first and has no approval line yet; build tasks start with the gate of D11 C6);
  check: `openspec validate console-api-tokens --strict` passes and
  `grep -c '^design: approved ' openspec/changes/console-api-tokens/design.md` prints `0`
- [x] 3.8 PR (c) checks: `openspec validate --all --strict`, markdownlint, `scripts/safety-check.sh` and `--only text` on
  the PR text print only `ok` lines; `ci-ok` is green; the guardrail count prints `0`; check: each reports as stated
  (validate, markdownlint and the text check on every changed file done; the diff groups, the guardrail count and the
  PR text check run by the orchestrator, and `ci-ok` follows on the PR)

## Handoff

- Owner merges PR (a) himself (guardrail paths); PRs (b) and (c) by the owner or on his GO line.
- Open, owner decision before the first DF task: branch protection of `main` and tags. Considerations and options are in
  design D6 and `docs/df/project.md`: "Require approvals: at least 1" with "Dismiss stale pull request approvals when new
  commits are pushed" and "Require approval of the most recent reviewable push" stops agent commits from auto-merging on
  a Renovate PR, but blocks the owner's own PRs unless he keeps an admin bypass or the approval binds only the DF app's
  pull requests; alternatives are no required approval (relying on D5 rule 7) or no auto-merge on branches agents touch;
  a tag ruleset for `v*` tags is a further option.
- Open, owner decision in the DF plan addendum: the forge credential (a GitHub App on this repository, a fine-grained
  token of a separate machine user, or the owner's own token), with the permissions and risks of each option as listed
  in design D6 and `docs/df/project.md`.
- Owner, after PR (b) is merged: the `DF Sandbox Image` run on `main` publishes the image; set the GHCR package
  `pipimink-df-sandbox` to public (or give the DF instance a pull secret), verify it with the `cosign verify` command of
  `docs/df/project.md` and `docker buildx imagetools inspect`, and copy the digest from the job summary.
- Owner, in the DF instance: model providers that serve the capability tiers of `docs/df/personas.md`; the six personas,
  all with harness `opencode`, role names as display names and `<handle>@dark-factory.localhost` as commit addresses;
  the project of `docs/df/project.md` (key `PPM`, image digest, Security tab with secret scan `reject` and the protected
  globs, subtask merges, agent branches); the three project egress rules; instance deny rules for harness telemetry hosts; optional
  forge webhooks.
- Owner, locally: add the DF instance, gateway, cluster and node names to the git-ignored `.public-check.local.txt`, and
  run `scripts/safety-check.sh --base origin/main` on every DF PR branch before merging it.
- Owner, first DF run (pilot `user-token-expiry`): start it on an empty task volume with only the three egress hosts,
  confirm that `scripts/df-check.sh` reports `0 fail` and the traffic page shows no blocked host (scenario "Cold cache
  under the egress contract"), and note what DF writes into the first draft PR title and body; tell the team, which
  records both in `docs/df/project.md`.
- Owner, when `router-core-rust` M1 or the console-2 UI milestones start: review and merge the image extension PR
  (Rust or Playwright, D7 extension rule) and pin the new digest in the DF project before their DF tasks start.
- Owner runs the Penpot design sessions with the Pi team (`brand-2`, then `console-2` together with
  `console-api-tokens`) before their UI milestones, and merges the approval commits himself.
- Owner, before the 2.0 tag: the consolidated `AGENTS.md` update listed in the `release-2-0` Handoff.

## Workflow follow-up

- Archive the change (`openspec archive df-readiness --yes`) after PR (c) is merged, in the next change's first commit or
  a small PR of its own.
