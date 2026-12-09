# Design: penpot-checks-tool

## Context

`design-iteration` step 3 lists the checks after each designer run. Checks 1 (git config and hooks, without running
git) and 5 (user-level files below the Pi and agents folders of the home directory) read outside the working
directory. The maintainer's launcher can provide a maintainer-provided tool `penpot_postrun_checks` in a design session
that holds the key; it runs outside the bash sandbox.

## Decisions

- **D1 Tool first.** If the tool is available, the orchestrator calls it for checks 1 and 5 right after the run, before
  any git command, instead of the sandboxed shell. Arguments: `launch_time` (local `YYYY-MM-DD HH:MM:SS`) and
  `repo_dir` (absolute working tree inside the session's working directory). The tool runs the skill's exact commands,
  derives the git directories without running git, and answers `check1=<n>`, `check5=<n>` and, when check 5 is not `0`,
  up to 5 `check5-where: <count> <folder>` lines.
- **D2 Pass rule.** A check passes only when its value is exactly `0`. Any other value, a missing line or an error
  stops the run; the where-lines are shown to the maintainer, who decides, and the decision is recorded in the ledger.
- **D3 Fallback.** Without the tool the existing shell commands for checks 1 and 5 stay. Checks 2, 3, 4 and the exports
  check stay in the shell.
- **D4 Who has the tool.** Only the orchestrator of a design session that holds the key; no agent `tools:` line changes.
- **D5 Designer timeout.** `ux-designer` sets `timeoutMs: 5400000` (90 minutes, the per-agent default of
  pi-subagents); long Penpot runs exceeded 30 minutes.
- **D6 Auto-updaters.** Check 5 counts every file below the user-level folders that is newer than the launch, so the
  maintainer pauses skill auto-updaters during a design change (a documented rule, not enforced here).

## Risks

- The tool's correctness lives in the maintainer's extension; the pass rule `0` and the stop on any other answer live
  here.
- A paused auto-updater is a manual step; forgetting it produces a non-zero check 5, which stops the run safely.

## PR text

Title: `chore(agents): post-run checks through the maintainer's checks tool; designer timeout 90 min`

Body:

```markdown
## Description

OpenSpec change `penpot-checks-tool`: the maintainer's design launcher can provide a tool `penpot_postrun_checks`.

- After each `ux-designer` run the orchestrator calls it for post-run checks 1 (git config and hooks) and 5
  (user-level files) before any git command, instead of the sandboxed shell; each must be exactly `0`. Without the
  tool the shell commands stay. A non-zero answer stops the run: the maintainer sees the where-lines and decides, the
  ledger records it.
- `ux-designer` gets `timeoutMs: 5400000` (90 minutes); long Penpot runs exceeded 30 minutes. Its tools line is
  unchanged.
- `docs/agents.md`: pause skill auto-updaters during a design change, because check 5 counts them.

Guardrail paths (`docs/agents.md`, `.pi/`): owner merge only.

## Type of Change

- [x] CI / tooling

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

openspec validate --all --strict; npx markdownlint-cli2; public text check and secret grep print 0; gitleaks
```
