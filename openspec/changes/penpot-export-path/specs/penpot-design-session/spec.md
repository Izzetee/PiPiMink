# Spec Delta: penpot-design-session

## ADDED Requirements

### Requirement: Exports from a separate session

The design session's shell and orchestrator SHALL NOT persist Penpot exports; `ux-designer` keeps inline
`export_shape` for its own inspection. After its checks the design session SHALL print exactly one line
`EXPORT <absolute frames dir> <board-id> ...` from the `id:` values of the designer's `board: <name> id: <id>` log lines
(ids match `^[A-Za-z0-9_-]+$`). No codemode export, no `base64 -d`.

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
orchestrator of a separate maintainer session. The owner-only steps (named version, "Connect here", disconnect, restore)
SHALL stay separate and the owner's.

#### Scenario: Exception stated

- **WHEN** `grep -ci 'read-only' docs/agents.md .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints at least `1` for each file

### Requirement: Export script and export check

A separate, unsandboxed maintainer session SHALL run the maintainer's local export script, which calls only
`export_shape` over the MCP HTTP endpoint with the key from the launcher environment, writes `<board-id>.png` with mode
0600 and answers `exported n/n`; any other answer SHALL stop the run. The design session SHALL then run its export check
(only PNGs new in `design/`, count, names, `file -b` PNG) before the owner disconnects and SHALL re-export a missing
board for that id only.

#### Scenario: Any other answer stops

- **WHEN** the export script answers anything but `exported n/n`
- **THEN** the design session stops and tells the owner; it writes no export itself

### Requirement: Active tab and restore check

The owner's procedure SHALL tell the owner to keep the browser tab with the Penpot file active (site on the "always
keep active" list or the saver off during a run), because frozen background tabs break the plugin connection. After
restoring a named version the designer SHALL check the page `wip/<slug>` and the ledger SHALL record leftovers.

#### Scenario: Procedure text

- **WHEN** `grep -ci 'always keep active' docs/agents.md` and `grep -ci 'leftovers' docs/agents.md` run
- **THEN** each prints at least `1`
