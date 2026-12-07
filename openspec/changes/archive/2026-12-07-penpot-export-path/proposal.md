# Proposal: penpot-export-path

## Why

The first design run against the hosted Penpot MCP endpoint (`penpot-sync-a11y`, 2026-12-07) showed that the export
step of `docs/agents.md` and `design-iteration` does not work as written:

- A codemode script cannot export a board: the MCP adapter hands only text to codemode scripts, so the image block of
  `export_shape` is lost. The documented `base64 -d` path never receives a PNG.
- The shell of the design session is sandboxed and must not reach the Penpot endpoint; that is what keeps "no agent but
  `ux-designer` contacts Penpot" true. An export from that session would have to break the rule.
- A browser tab in the background is frozen by memory or energy savers and the plugin connection breaks.
- Restoring a named Penpot version did not reset the page `wip/<slug>`.

## What Changes

- Exports move to a separate, unsandboxed maintainer session. After the post-run checks the design session prints one
  line `EXPORT <absolute frames dir> <board-id> ...`; the maintainer runs a local export script that calls only
  `export_shape` over the MCP HTTP endpoint with the key from the launcher environment, writes `<board-id>.png` and
  answers `exported n/n`. Any other answer stops the run. The design session then runs its export check and asks the
  owner to disconnect.
- The codemode and `base64 -d` instructions go.
- Docs name the active browser tab, the page check after a version restore and the editor agent profile that wraps the
  launcher.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `penpot-design-session`: adds requirements for the export path, the active tab and the check after a restore.

## Impact

- Files: `docs/agents.md`, `.pi/skills/design-iteration/SKILL.md`, `.pi/agents/ux-designer.md`. All three are
  guardrail paths: the owner merges this PR himself, never on a GO line.
- Database schema: none. HTTP API: none. Environment variable names: none (the launcher already injects
  `PENPOT_MCP_KEY`). `providers.json` fields: none. Docker image: none.
- No agent tools change (`tools:` of `ux-designer` stays). No code, no dependency, no workflow change.
- The export script lives outside the repository (the maintainer's local export script); the repository names only its
  contract.

## Out of scope

- The script itself, the launcher and the editor profile: they stay in the maintainer's user-level setup.
- Automating the restore of a Penpot version or the tab setting.
