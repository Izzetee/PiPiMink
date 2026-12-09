# Spec Delta: penpot-design-session

## ADDED Requirements

### Requirement: Post-run checks through the tool when available

After each designer run the orchestrator SHALL, when the maintainer-provided tool `penpot_postrun_checks` is available,
call it first, before any git command, for checks 1 and 5 with `launch_time` and `repo_dir`, then run shell checks 2,
3, 4. A check SHALL pass only when its value is exactly `0`; else the run SHALL stop, the maintainer decides and the
ledger records it. Without the tool checks 1 to 5 SHALL run in the shell in that order.

#### Scenario: Tool documented in the docs and the skill

- **WHEN** `grep -c 'penpot_postrun_checks' docs/agents.md .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints at least `1` for each file

#### Scenario: Order with the tool

- **WHEN** the tool is available
- **THEN** checks 1 and 5 run through the tool before any git command, then checks 2, 3, 4 in the shell

#### Scenario: Non-zero check stops

- **WHEN** the tool answers `check5=2` with `check5-where:` lines
- **THEN** the orchestrator stops, shows the lines to the maintainer and records his decision in the ledger

#### Scenario: Fallback kept

- **WHEN** the tool is not available
- **THEN** checks 1, 2, 3, 4, 5 run as the shell commands of `design-iteration`, in that order

#### Scenario: No tool for designer and reviewers

- **WHEN** ``grep -c 'penpot_postrun_checks' .pi/agents/ux-designer.md .pi/agents/reviewer.md
  .pi/agents/a11y-reviewer.md`` runs
- **THEN** every printed count is `0`

### Requirement: Designer timeout and updater pause

`ux-designer` SHALL set `timeoutMs: 5400000` (90 minutes) in its frontmatter without a change to its `tools:` line, and
the owner's procedure SHALL tell the maintainer to pause skill auto-updaters during a design change, because check 5
counts files they rewrite.

#### Scenario: Timeout set, tools unchanged

- **WHEN** `grep -c '^timeoutMs: 5400000$' .pi/agents/ux-designer.md` and
  `git diff origin/main -- .pi/agents/ux-designer.md | grep -c '^[-+]tools:'` run
- **THEN** they print `1` and `0`

#### Scenario: Updater pause documented

- **WHEN** `grep -ci 'auto-updaters' docs/agents.md` runs
- **THEN** it prints at least `1`
