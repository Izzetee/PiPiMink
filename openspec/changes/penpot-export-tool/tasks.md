# Tasks: penpot-export-tool

Branch `chore/penpot-export-tool`. All three files are guardrail paths: owner merge only.

## 1. Docs and agent text

- [x] 1.1 `docs/agents.md` section `## Penpot`: the tool `penpot_export` path, the kept handshake without it, the
  exception wording and the network limit; check: `grep -c 'penpot_export' docs/agents.md` prints at least `1` and
  `grep -c 'EXPORT <absolute frames dir>' docs/agents.md` prints `1`
- [x] 1.2 `.pi/skills/design-iteration/SKILL.md` "Exports and disconnect" and the sentences that name the export: tool
  first, `EXPORT` line still printed, same answer rule, export check, re-export and disconnect unchanged; check:
  `grep -c 'penpot_export' .pi/skills/design-iteration/SKILL.md` prints at least `1` and
  `grep -c 'EXPORT <absolute frames dir>' .pi/skills/design-iteration/SKILL.md` prints `1`
- [x] 1.3 `.pi/agents/ux-designer.md` export sentence names the tool or the separate session; check:
  `git diff origin/main -- .pi/agents/ux-designer.md | grep -c '^[-+]tools:'` prints `0` and
  `grep -c 'penpot_export' .pi/agents/ux-designer.md` prints `0` outside the sentence that says the designer never
  gets it (at most `1`)

## 2. Final checks

- [x] 2.1 `openspec validate --all --strict`; `npx markdownlint-cli2 "**/*.md" "#**/node_modules" "#.plans"`; the secret
  grep and the public text check of `AGENTS.md` print `0`; gitleaks passes

## Handoff

- Owner merges (guardrail paths).
- Owner keeps the extension, the launcher and its network check in the user-level setup; nothing of them enters the
  repository.
