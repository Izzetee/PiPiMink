# Design: penpot-export-tool

## Context

`docs/agents.md` ("Each design run") and `design-iteration` ("Exports and disconnect") hand the printed `EXPORT` line to
the orchestrator of a separate, unsandboxed maintainer session. The maintainer's launcher can provide the Pi tool
`penpot_export` in a design session that holds the key. The tool runs outside the bash sandbox, so the sandbox rule for
the design session's shell stays true.

## Decisions

- **D1 Tool first.** After the post-run checks the orchestrator prints the `EXPORT <absolute frames dir> <board-id>
  ...` line (ledger record, unchanged format). If the tool `penpot_export` is available it calls it with the same
  arguments (`frames_dir`, `board_ids`) and treats its answer exactly like the separate session's answer: one line per
  board and `exported n/n`; any other answer stops the run and the owner is told. Otherwise the handshake with the
  separate session stays.
- **D2 Same checks.** The export check (only PNGs new in `design/`, count, names, `file -b` PNG), the re-export of a
  missing board for that id only (with the tool) and the owner's disconnect before any review are unchanged.
- **D3 Exception wording kept.** The export stays the read-only orchestrator exception of `AGENTS.md` (`export_shape`
  alone). The tool is the maintainer's way to perform it from the design session's orchestrator; the shell still never
  reaches Penpot and no other Penpot tool is called.
- **D4 Who has the tool.** Only the orchestrator of a design session that holds the key. `ux-designer` and the reviewers
  never get it; no agent `tools:` line changes.
- **D5 Network.** Design sessions start only inside the maintainer's local network; the launcher refuses otherwise, so
  the key would not leave it. Described generically; no host, address or script location is named.

## Risks

- The tool's path and board id checks live in the maintainer's extension, not in this repository; the session's own
  export check still runs afterwards.
- The network limit is a rule of the launcher, not enforced by this repository.

## PR text

Title: `chore(agents): export through the maintainer's export tool when available`

Body:

```markdown
## Description

OpenSpec change `penpot-export-tool`: the maintainer's design launcher can provide a Pi tool `penpot_export`.

- After the post-run checks the orchestrator calls the tool with the `EXPORT` arguments when it is available (the
  `EXPORT` line is still printed for the ledger) and treats its answer like the separate session's answer; otherwise
  the `EXPORT` handshake with the separate session stays.
- Export check, re-export of a missing id and the owner's disconnect before reviews are unchanged; `ux-designer` and
  the reviewers never get the tool.
- Design sessions start only inside the maintainer's local network.

Guardrail paths (`docs/agents.md`, `.pi/`): owner merge only.

## Type of Change

- [x] CI / tooling

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

openspec validate --all --strict; npx markdownlint-cli2; public text check and secret grep print 0; gitleaks
```
