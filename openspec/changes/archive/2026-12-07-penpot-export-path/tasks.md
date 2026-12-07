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

## 2. Review round 1

- [x] 2.1 R1: `docs/agents.md` and the skill state the export is the read-only orchestrator exception of `AGENTS.md`
  (`export_shape` alone, separate maintainer session), owner-only steps kept separate; check:
  `grep -ci 'read-only' docs/agents.md .pi/skills/design-iteration/SKILL.md` prints at least `1` for each file
- [x] 2.2 R2: spec bans persisted exports by the design session's shell and orchestrator, keeps the designer's inline
  `export_shape`; check: `grep -c 'inline' openspec/changes/penpot-export-path/specs/penpot-design-session/spec.md`
  prints at least `1`
- [x] 2.3 Board ids: the designer logs `board: <name> id: <id>`, the skill builds `EXPORT` from the ids; check:
  `grep -c 'board: <name> id: <id>' .pi/agents/ux-designer.md .pi/skills/design-iteration/SKILL.md` prints `1` for each
  file

## 3. Final checks

- [x] 3.1 `openspec validate --all --strict`; `npx markdownlint-cli2 "**/*.md" "#**/node_modules" "#.plans"`; the secret
  grep and the public text check of `AGENTS.md` print `0`; gitleaks passes

## Handoff

- Owner merges (guardrail paths).
- Owner keeps the export script, the launcher and the editor profile in the user-level setup; nothing of them enters the
  repository.
- Owner turns off the browser's tab saver for the Penpot site before a design run.
