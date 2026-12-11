# Tasks: penpot-checks-tool

Branch `chore/penpot-checks-tool`. All three files are guardrail paths: owner merge only.

## 1. Docs and agent text

- [x] 1.1 `docs/agents.md`: the tool `penpot_postrun_checks` in the launcher paragraph of `## Penpot` and the rule to
  pause skill auto-updaters during a design change; check: `grep -c 'penpot_postrun_checks' docs/agents.md` prints at
  least `1` and `grep -ci 'auto-updaters' docs/agents.md` prints at least `1`
- [x] 1.2 `.pi/skills/design-iteration/SKILL.md` step 3: tool first for checks 1 and 5 before any git command, pass only
  at exactly `0`, stop and show the where-lines otherwise, ledger records the decision, shell fallback kept; check:
  `grep -c 'penpot_postrun_checks' .pi/skills/design-iteration/SKILL.md` prints at least `1`
- [x] 1.3 `.pi/agents/ux-designer.md` frontmatter `timeoutMs: 5400000`, tools line unchanged; check:
  `grep -c '^timeoutMs: 5400000$' .pi/agents/ux-designer.md` prints `1` and
  `git diff origin/main -- .pi/agents/ux-designer.md | grep -c '^[-+]tools:'` prints `0`

## 2. Final checks

- [x] 2.1 `openspec validate --all --strict`; `npx markdownlint-cli2 "**/*.md" "#**/node_modules" "#.plans"`; the secret
  grep and the public text check of `AGENTS.md` print `0`; gitleaks passes

## Handoff

- Owner merges (guardrail paths).
- Owner keeps the tool and the launcher in the user-level setup; nothing of them enters the repository.
