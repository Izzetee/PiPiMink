# Proposal: penpot-checks-tool

## Why

After each `ux-designer` run the orchestrator runs post-run checks in its sandboxed shell. Checks 1 (git config and
hooks) and 5 (user-level files) look at files outside the working directory, which the sandbox can block or report
wrongly. Long Penpot runs also exceeded the default 30 minutes of the agent.

The maintainer's design launcher can now provide a second tool, `penpot_postrun_checks`, only in design sessions that
hold the key (like `penpot_export`). It runs checks 1 and 5 outside the sandbox with the exact commands of the skill.

## What Changes

- After each `ux-designer` run, when the tool is available, the orchestrator calls it for checks 1 and 5 before any git
  command instead of the sandboxed shell; each must be exactly `0`. Otherwise the existing shell commands stay.
- A non-zero answer stops the run: the where-lines go to the maintainer, who decides; the ledger records the decision.
- `ux-designer` gets `timeoutMs: 5400000` (90 minutes) in its frontmatter.
- `docs/agents.md` tells the maintainer to pause skill auto-updaters during a design change, because check 5 counts
  files they rewrite.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `penpot-design-session`: adds the post-run checks tool requirement and the designer timeout requirement.

## Impact

- Files: `docs/agents.md`, `.pi/skills/design-iteration/SKILL.md`, `.pi/agents/ux-designer.md`. Guardrail paths: the
  owner merges this PR himself, never on a GO line.
- Database schema: none. HTTP API: none. Environment variable names: none. `providers.json` fields: none. Docker image:
  none.
- The `tools:` line of `ux-designer` does not change; `ux-designer` and the reviewers never get the tool.
- The tool stays outside the repository; the repository names only its contract.

## Out of scope

- The tool, its launcher and where it lives.
- Checks 2, 3, 4 and the exports check; they stay in the shell.
