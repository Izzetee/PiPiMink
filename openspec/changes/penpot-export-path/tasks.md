# Tasks: penpot-export-path

Branch `chore/penpot-export-path`. All three files are guardrail paths: owner merge only.

## 1. Docs and agent text

- [x] 1.1 `docs/agents.md` section `## Penpot`: the export runs in a separate maintainer session with the local export
  script (handshake line, `exported n/n`), the tab-active note, the restore note and the editor agent profile; check:
  `grep -c 'EXPORT <absolute frames dir>' docs/agents.md` prints `1` and `grep -c 'base64 -d' docs/agents.md`
  prints `0`
- [x] 1.2 `.pi/skills/design-iteration/SKILL.md` "Exports and disconnect" and the two sentences that name the
  orchestrator's export: handshake line, export check, re-export of a missing board, no codemode or `base64 -d`;
  check: `grep -c 'EXPORT <absolute frames dir>' .pi/skills/design-iteration/SKILL.md` prints `1` and
  `grep -c 'base64 -d' .pi/skills/design-iteration/SKILL.md` prints `0`
- [x] 1.3 `.pi/agents/ux-designer.md` export sentence names the separate session; check: `git diff origin/main --
  .pi/agents/ux-designer.md | grep -c '^[-+]tools:'` prints `0`

## 2. Final checks

- [x] 2.1 `openspec validate --all --strict`; `npx markdownlint-cli2 "**/*.md" "#**/node_modules" "#.plans"`; the secret
  grep and the public text check of `AGENTS.md` print `0`; gitleaks passes

## Handoff

- Owner merges (guardrail paths).
- Owner keeps the export script, the launcher and the editor profile in the user-level setup; nothing of them enters the
  repository.
- Owner turns off the browser's tab saver for the Penpot site before a design run.
