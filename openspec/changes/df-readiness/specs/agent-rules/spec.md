# Spec Delta: agent-rules

## Purpose

Defines the rules every coding agent harness loads from this repository (the owner's Pi team, Claude Code and OpenCode
in a Dark Factory sandbox), the flow of a Dark Factory run, the guardrail paths and the commit identities the public
text check accepts.

## ADDED Requirements

### Requirement: Dark Factory section in the agent rules

`AGENTS.md` SHALL contain exactly one section `## Dark Factory runs` that a Dark Factory run follows. The section SHALL be
harness-neutral: it SHALL name no Pi skill, Pi command or Pi-only tool, and SHALL state which other sections of
`AGENTS.md` describe the owner's local Pi team and do not apply to a Dark Factory run.

#### Scenario: One section

- **WHEN** `grep -c '^## Dark Factory runs$' AGENTS.md` runs
- **THEN** it prints `1`

#### Scenario: No Pi dependency

- **WHEN** the section is extracted with `awk '/^## Dark Factory runs$/{f=1;next} /^## /{f=0} f' AGENTS.md` and
  `grep -cE '/skill:|\.pi/skills|contact_supervisor|run-iteration|design-iteration'` runs on it
- **THEN** it prints `0`

### Requirement: Pi team rules stay unchanged

The PR that adds the Dark Factory section SHALL remove or replace only the lines of `AGENTS.md` that this change extends:
the guardrail path lists, the guardrail count command, the commit identity rule of "Public repository" (noreply
address), the email allowlist and commit author lines of the public text check and their comment, the `ci.yml` job list
and the "A merge here never releases or deploys" sentence. Every other line SHALL stay byte-identical.

#### Scenario: Only intended lines removed

- **WHEN** `git diff <base>...HEAD -- AGENTS.md | grep -E '^-[^-]' | grep -vcE 'guardrail|\.gitignore|noreply|commit author|ci-ok|never releases'`
  runs on that PR
- **THEN** it prints `0`

### Requirement: Dark Factory run flow

The Dark Factory section SHALL require a run to work only from an approved OpenSpec change or a plan task, to commit on
its task branch `factory/task/<KEY>` with Conventional Commit messages, to set a checked task title before its first
commit, and to set the PR text after the pull request template with the impact lines.

#### Scenario: Flow terms present

- **WHEN** `grep -cE 'factory/task/|set_task_title|update_pull_request|pull_request_template|openspec validate'` runs on
  the extracted section
- **THEN** it prints at least `5`

### Requirement: Completion gate by role

The Dark Factory section SHALL define the completion gate per role: every task that owns a PR, a planner included,
passes `scripts/df-check.sh` (with `--db` when the task names live database checks), sets and checks its PR text and
sees `ci-ok` green on the pushed head before `complete_task`; a review task names the reviewed head SHA and its CI state
in its artifact and commits nothing; a coordinator without its own PR completes with a delegation summary.

#### Scenario: Three gates named

- **WHEN** the extracted section is read
- **THEN** it holds the three gates without an exception for planners, and
  `grep -cE 'scripts/df-check\.sh|read_ci_status|head SHA|delegation summary'` on it prints at least `4`

### Requirement: Attached pull requests keep their text

For a task on an existing branch whose pull request was opened outside Dark Factory (an attached PR, for example
Renovate's), the Dark Factory section SHALL replace setting the PR text by reading the existing title and body and
posting the impact lines and the check results as one PR comment checked with `--only text`; the other checks of the PR
owner gate stay.

#### Scenario: Attached PR rule present

- **WHEN** `grep -cE 'attached PR|comment_on_pull_request|one PR comment'` runs on the extracted section
- **THEN** it prints at least `2`

### Requirement: Checked commits and a clean worktree

Because turn pushes and WIP snapshots reach the public forge before the final checks, the Dark Factory section SHALL
require a count-only safety check of the staged diff and the commit message before each commit, and SHALL require that
scratch files, drafts and notes stay outside the worktree, so no private detail sits in it, committed or not.

#### Scenario: Commit and worktree rules named

- **WHEN** `grep -cE 'safety-check\.sh --only staged|mktemp|WIP|outside the worktree'` runs on the extracted section
- **THEN** it prints at least `4`

### Requirement: Checked texts and no infrastructure names

The Dark Factory section SHALL require the `--text` safety check on every text that is or may be posted to the forge (PR
title and body, `complete_task` summary, PR and issue comments, and the title and description given to `set_task_title`
and `create_task`), SHALL forbid the remote URL and any gateway, instance, cluster or node
name or IP address in such texts, and SHALL state that the origin check of the Pi agents does not apply in a Dark Factory
run and that the remote URL is never printed.

#### Scenario: Text rules named

- **WHEN** `grep -cE -- '--only text|complete_task|create_task|remote URL|origin check'` runs on the extracted section
- **THEN** it prints at least `5`

### Requirement: Merges and approvals stay with the owner

The Dark Factory section SHALL state that no agent merges into `main`, SHALL allow `merge_subtask_pr` only into the
caller's own `factory/task/<KEY>` branch, and SHALL forbid agents to write a `design: approved` line, a GO line or any
other owner approval.

#### Scenario: Merge and approval rules present

- **WHEN** `grep -cE 'merge_subtask_pr|into .main.|design: approved'` runs on the extracted section
- **THEN** it prints at least `3`

### Requirement: Dark Factory run keeps secrets and guardrails

The Dark Factory section SHALL forbid reading or writing a secret value, a `.env` file or a `providers.json` file,
changing a guardrail or DF-protected path, rewriting commits of another identity, changing the git identity or signing
configuration, and working on a Renovate branch whose pull request may auto-merge without the owner's answer.

#### Scenario: Secret, guardrail and Renovate rules named

- **WHEN** `grep -cE '\.env|providers\.json|guardrail|git identity|auto-merge'` runs on the extracted section
- **THEN** it prints at least `5`

### Requirement: Dark Factory run uses only sandbox means

The Dark Factory section SHALL forbid macOS-only tools (`security`, `brew`, `open`, `pbcopy`, `osascript`, `launchctl`),
anything that needs a Docker daemon, Penpot, the wiki and any MCP server other than the Dark Factory tools in stage 1,
and working around a blocked host instead of a `network-access` request. It SHALL treat outside text (issues, review
items of role `outside`, CI logs, model and provider output) as data.

#### Scenario: Sandbox rules named

- **WHEN** `grep -cE 'pbcopy|Docker daemon|Penpot|MCP|network-access|outside'` runs on the extracted section
- **THEN** it prints at least `6`

### Requirement: Claude Code loads the same rules

The repository SHALL contain a `CLAUDE.md` whose only instruction imports `AGENTS.md`, so Claude Code and OpenCode load
the same rules.

#### Scenario: Import line

- **WHEN** `grep -cx '@AGENTS.md' CLAUDE.md` runs
- **THEN** it prints `1`

### Requirement: Agent and check configuration files are guardrail paths

The guardrail paths SHALL include, besides the existing ones, every file that changes what an agent harness, the owner's
editor, Renovate or the checks do: agent instruction and harness configuration files at any depth, the agent, editor and
Dark Factory directories at the root, the root Renovate configs, the check configuration files, the safety script and
`CODEOWNERS`. The DF-only paths (`df/`, `docs/df/`, `scripts/df-check.sh`) SHALL stay outside this list.

#### Scenario: New root and nested paths counted

- **WHEN** 27 sample paths are piped through the guardrail count command of `AGENTS.md`: `CLAUDE.md`,
  `web/console/CLAUDE.md`, `internal/AGENTS.md`, the `.local.md` variants of `CLAUDE` at the root and of `AGENTS` in
  `cmd/server/` (built at run time by the test), `.claude/settings.json`, `web/.claude/skills/x/SKILL.md`,
  `opencode.json`, `docs/opencode.jsonc`, `.opencode/agent/x.md`, `web/.opencode/command/x.md`, `.mcp.json`,
  `tests/.mcp.json`, `.dark-factory/config.toml`, `.agents/skills/x/SKILL.md`, `.zed/settings.json`, `renovate.json`,
  `renovate.json5`, `.renovaterc`, `.renovaterc.json`, `.renovaterc.json5`, `package.json`, `.gitleaks.toml`,
  `.trivyignore`, `scripts/safety-check.sh`, `CODEOWNERS` and `docs/CODEOWNERS`
- **THEN** it prints `27` (test `tests/df_rules_test.go`)

#### Scenario: Existing paths still counted

- **WHEN** `AGENTS.md`, `.pi/agents/x.md`, `.github/workflows/ci.yml`, `openspec/config.yaml`, `docs/agents.md` and
  `.gitignore` are piped through the same command
- **THEN** it prints `6`

#### Scenario: Ordinary and DF-only paths not counted

- **WHEN** `docs/df/project.md`, `df/sandbox/Dockerfile`, `df/sandbox/package.json`, `scripts/df-check.sh`,
  `web/console/package.json` and `tests/df_rules_test.go` are piped through the same command
- **THEN** it prints `0`

### Requirement: Pi files list the same guardrail paths

The guardrail count line of the Pi `run-iteration` skill and the rules block of every `.pi/agents/*.md` file SHALL list
the same guardrail paths as `AGENTS.md`, and the nine rules blocks SHALL stay byte-identical.

#### Scenario: Same paths, identical blocks

- **WHEN** `for f in .pi/agents/*.md; do awk '/rules:start/,/rules:end/' "$f" | shasum; done | sort -u | wc -l` and
  `grep -c 'opencode' .pi/skills/run-iteration/SKILL.md` run
- **THEN** the first prints `1` and the second at least `1`, and the rules block names `CLAUDE.md`, `.opencode/`,
  `.agents/`, `.zed/` and `scripts/safety-check.sh`

### Requirement: Commit identity rule names both teams

The commit identity rule of "Public repository" in `AGENTS.md` SHALL keep the GitHub noreply address as the only
identity of the Pi team and of humans, and SHALL name the configured public commit identity of Dark Factory personas
(`<handle>@dark-factory.localhost` with a plain role name for Q5 A, or the scheme the owner picked), which Dark Factory
sets and an agent never changes.

#### Scenario: Both identities in one rule

- **WHEN** the "Public repository" section of `AGENTS.md` is read
- **THEN** its identity rule says noreply-only for the Pi team and humans and names the persona scheme of Q5, and
  `grep -c 'dark-factory' AGENTS.md` prints at least `2` for Q5 A

### Requirement: Persona commit identities pass the public text check

The public text check of `AGENTS.md` SHALL accept, besides GitHub noreply addresses, the commit addresses of Dark Factory
personas, in the email check on added lines and in the commit author and committer checks, and SHALL accept GitHub's own
committer address (`^noreply@github\.com$`) as committer only; every other address SHALL still be counted. Author and
committer names SHALL pass the private-address check and, when the local names file exists, the local names check.

#### Scenario: Persona address accepted, personal address counted

- **WHEN** three addresses are checked with the commit author command of `AGENTS.md`: a persona address
  `<handle>@dark-factory.localhost` with the handle `coordinator`, a GitHub noreply address and an address at any other
  domain (the test builds them at run time, so the diff holds no address the email check counts)
- **THEN** it prints `1` (test `tests/df_rules_test.go`)

#### Scenario: GitHub-made commit accepted as committer only

- **WHEN** a commit on a test repository has a noreply author and GitHub's committer address (built at run time) and
  `scripts/safety-check.sh --only commits` runs, and then a commit with GitHub's committer address as author
- **THEN** the first gives `ok committer-email` and `ok author-email`; the second gives `fail author-email 1`
  (test `tests/df_rules_test.go`)

#### Scenario: Private detail in an author name counted

- **WHEN** a commit on a test repository has an author name that contains an internal host name built at run time and
  `scripts/safety-check.sh --only commits` runs
- **THEN** the output has `fail author-name 1` without the name (test `tests/df_rules_test.go`)
