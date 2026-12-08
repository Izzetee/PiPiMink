# Spec Delta: penpot-design-session

## ADDED Requirements

### Requirement: Export tool when available

After its checks the orchestrator SHALL print the `EXPORT` line and, when the tool `penpot_export` is available, call it
with the same arguments and treat its answer like the separate session's answer; any answer but `exported n/n` SHALL
stop the run. Without the tool the `EXPORT` handshake with the separate session SHALL stay. `ux-designer` and the
reviewers SHALL NOT get the tool.

#### Scenario: Tool documented in the docs and the skill

- **WHEN** `grep -c 'penpot_export' docs/agents.md .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints at least `1` for each file

#### Scenario: Handshake kept

- **WHEN** `grep -c 'EXPORT <absolute frames dir>' docs/agents.md .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints `1` for each file

#### Scenario: No tool for designer and reviewers

- **WHEN** ``grep -c 'penpot_export' .pi/agents/reviewer.md .pi/agents/a11y-reviewer.md`` and
  `git diff origin/main -- .pi/agents/ux-designer.md | grep -c '^[-+]tools:'` run
- **THEN** every printed count is `0`

### Requirement: Design sessions start inside the local network

A design session SHALL start only inside the maintainer's local network: the launcher SHALL refuse to start it
elsewhere, so the Penpot key does not leave that network.

#### Scenario: Limit documented

- **WHEN** `grep -ci 'local network' docs/agents.md` runs
- **THEN** it prints at least `1`

## MODIFIED Requirements

### Requirement: Exports from a separate session

The design session's shell SHALL NOT persist Penpot exports; its orchestrator MAY persist them only through the tool
`penpot_export` with the validated `EXPORT` arguments, never from a shell. `ux-designer` and the reviewers never
export. After its checks the session SHALL print one line `EXPORT <absolute frames dir> <board-id> ...` (ids from the
designer's `board: <name> id: <id>` lines, `^[A-Za-z0-9_-]+$`); without the tool the separate-session handshake stays.

#### Scenario: Handshake documented in both files

- **WHEN** `grep -c 'EXPORT <absolute frames dir>' docs/agents.md .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints `1` for each file

#### Scenario: Board lines carry ids

- **WHEN** `grep -c 'board: <name> id: <id>' .pi/agents/ux-designer.md .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints `1` for each file

#### Scenario: Old export path gone

- **WHEN** `grep -c 'base64 -d' docs/agents.md .pi/skills/design-iteration/SKILL.md .pi/agents/ux-designer.md`
  runs
- **THEN** it prints `0` for each file

### Requirement: Export is the read-only orchestrator exception

The export SHALL be the existing read-only orchestrator exception of `AGENTS.md` (`export_shape` alone), performed by the
orchestrator through the tool `penpot_export` when available, else by the orchestrator of a separate maintainer
session. The owner-only steps (named version, "Connect here", disconnect, restore) SHALL stay separate and the owner's.

#### Scenario: Exception stated

- **WHEN** `grep -ci 'read-only' docs/agents.md .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints at least `1` for each file

### Requirement: Export script and export check

The export (the tool, or the maintainer's local export script in a separate, unsandboxed session) SHALL call only
`export_shape` with the key from the launcher environment, write `<board-id>.png` with mode 0600 and answer
`exported n/n`; any other answer SHALL stop the run. The design session SHALL then run its export check (only PNGs new
in `design/`, count, names, `file -b` PNG) before the owner disconnects and SHALL re-export a missing board for that id
only.

#### Scenario: Any other answer stops

- **WHEN** the tool or the export script answers anything but `exported n/n`
- **THEN** the design session stops and tells the owner; it writes no export itself
