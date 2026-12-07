# Tasks: penpot-library-rule

Order: the owner's plan OK first. Guardrail change: one implementer on branch `chore/penpot-library-rule`, owner merge
only. Wording and decisions: `design.md` (D1-D7, "Wording").

## 1. Guardrail edits (implementer)

- [x] 1.1 Edit `.pi/agents/ux-designer.md` (D1-D4, "Wording"); check: the scenarios "Grant documented in both files"
  (this file), "Old blanket ban replaced, tools unchanged", "Rule text names the marker and its probe" and "Rule text
  names the forbidden actions" of `specs/penpot-design-session/spec.md` print their expected counts
- [x] 1.2 Edit `.pi/skills/design-iteration/SKILL.md` step 3 (D1, D5, D7); check: the scenarios "Grant documented in
  both files" (this file) and "Check present in the skill" print their expected counts
- [x] 1.3 Edit `docs/agents.md`, `## Penpot` (D5, D7); check: the scenario "Procedure text" prints `1` and `0`
- [x] 1.4 Commit locally with explicit paths, `chore(agents): Penpot library rule and asset check for ux-designer`;
  check: `npx markdownlint-cli2 "**/*.md" "#node_modules"` passes, `openspec validate --all --strict` passes,
  `git config user.email | grep -c '@users\.noreply\.github\.com$'` prints `1`, the staged secret grep and the public
  text check of `AGENTS.md` print `0`, the guardrail count of `AGENTS.md` (workflow step 7) prints `4`, and
  `git diff --name-only origin/main...HEAD | grep -cvE '^(AGENTS\.md|\.pi/agents/ux-designer\.md|\.pi/skills/design-iteration/SKILL\.md|docs/agents\.md|openspec/changes/penpot-library-rule/)'`
  prints `0`

## 2. Review and PR (orchestrator)

- [x] 2.1 Diff review by `reviewer` and `security`; check: both verdicts `OK` or `OK with notes` (done before merge: reviewer and security OK on the branch)
- [x] 2.2 Push the branch and open the PR with the PR text of `design.md`; check: `ci-ok` is green on the reviewed head (done: #130 merged 2026-12-06 by the owner, `ci-ok` green)

## Handoff

- Approve this plan together with `penpot-import` (G0 of that change).
- Read the diff and merge the PR yourself: guardrail paths, never on a GO line, never in a lead packet.

## Workflow follow-up

- Archive the change after the merge (`openspec archive penpot-library-rule --yes`) in the next change or its own small
  PR.
