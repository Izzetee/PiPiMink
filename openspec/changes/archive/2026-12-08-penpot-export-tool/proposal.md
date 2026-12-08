# Proposal: penpot-export-tool

## Why

Since `penpot-export-path` the design session prints `EXPORT <frames dir> <board-id> ...` and the owner hands the line
to a separate maintainer session that runs the export. That hand-off is manual and easy to forget.

The maintainer's design launcher can now provide a Pi tool `penpot_export`: a local extension, present only in design
sessions that hold the key, running outside the bash sandbox. It calls `export_shape` alone with the same arguments
(frames dir and board ids), refuses paths outside the session's working directory and answers one line per board and
`exported n/n`.

## What Changes

- After the post-run checks the orchestrator calls `penpot_export` with the `EXPORT` arguments when the tool is
  available, still prints the `EXPORT` line for the ledger, and treats the answer like the separate session's answer.
  Without the tool the `EXPORT` handshake with the separate session stays.
- The export check, the re-export of a missing id (with the tool) and the owner's disconnect before any review stay.
- Design sessions start only inside the maintainer's local network: the launcher refuses otherwise, so the key never
  leaves it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `penpot-design-session`: the export exception and the export check also cover the tool; adds the tool requirement
  and the network requirement.

## Impact

- Files: `docs/agents.md`, `.pi/skills/design-iteration/SKILL.md`, `.pi/agents/ux-designer.md`. Guardrail paths: the
  owner merges this PR himself, never on a GO line.
- Database schema: none. HTTP API: none. Environment variable names: none. `providers.json` fields: none. Docker image:
  none.
- No `tools:` line of any agent changes: `ux-designer` and the reviewers never get `penpot_export`.
- The extension and the launcher stay outside the repository; the repository names only the tool's contract.

## Out of scope

- The extension, the launcher and its network check.
- Any change to the owner-only steps (named version, "Connect here", disconnect, restore).
