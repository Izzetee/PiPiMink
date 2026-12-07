# Design: penpot-export-path

## Context

`docs/agents.md` ("Each design run") and `design-iteration` ("Exports and disconnect") let the orchestrator export every
board with a codemode script and write the base64 PNG with `base64 -d`. The first hosted run showed that the adapter
returns only text to codemode, so the image is lost. The design session's shell is sandboxed on purpose and must not
reach the Penpot endpoint.

## Decisions

- **D1 Separate export session.** The export is done by the orchestrator of a separate, unsandboxed maintainer session,
  not by the design session. This is the existing read-only orchestrator exception of `AGENTS.md` (`export_shape`
  alone), now performed by the orchestrator of a separate maintainer session; the design session never exports. The
  owner-only steps of `## Penpot` (named version, "Connect here", disconnect, restore) stay separate.
- **D2 Handshake.** After checks 1-5 and the assets check pass, the design session prints exactly one line
  `EXPORT <absolute frames dir> <board-id> ...` (the dir is `.plans/<slug>/design/frames` as an absolute path; the ids are the `id:` values of the designer's
  `board: <name> id: <id>` log lines, since names contain `/`; every id matches `^[A-Za-z0-9_-]+$`, else stop). The maintainer runs the local export script
  with that line. The script calls only `export_shape` over the MCP HTTP endpoint with the key from the launcher
  environment, retries on timeouts or a missing image, writes `<board-id>.png` with mode 0600 and answers
  `exported n/n`. Any other answer: stop and tell the owner. The key is never printed or passed on a command line.
- **D3 Check afterwards.** The design session runs its export check (only PNGs new in `design/`, their count equals the
  board count, names match, `file -b` says PNG) before the owner disconnects. A missing board is re-exported for that
  id only, through the same handshake with that one id.
- **D4 Tab.** The Penpot tab stays active: browser memory or energy savers freeze background tabs and break the plugin
  connection. Add the Penpot site to the "always keep active" list or turn the saver off during a run.
- **D5 Restore.** Restoring a named version may not reset `wip/<slug>`. After a restore the designer checks the page
  and the ledger records leftovers.
- **D6 Editor profile.** A session may start from the editor's agent panel through a separate agent profile that runs
  the launcher (the key is all it needs; no extra tool flag). The normal profile stays keyless. Described generically;
  no path, host or script location is named.
- **D7 No tool change.** `ux-designer` keeps `export_shape` to look at its own work (inline image); only the text about
  who writes the files and the board log line format change.

## Risks

- The handshake line is typed or pasted by the owner; ids are validated by the script and by the session's check.
- The sandbox is a rule of the setup, not enforced by this repository.

## PR text

Title: `chore(agents): export Penpot boards from a separate session`

Body:

```markdown
## Description

OpenSpec change `penpot-export-path`: the first hosted Penpot design run showed that the export step does not work as
documented.

- A codemode script cannot export (the adapter returns only text); the codemode and `base64 -d` instructions are gone.
- Exports run in a separate, unsandboxed maintainer session: the design session prints one `EXPORT <frames dir>
  <board-id> ...` line, the maintainer's local export script calls only `export_shape` and answers `exported n/n`, then
  the design session checks the PNGs before the owner disconnects.
- Docs: keep the Penpot tab active, check the `wip/<slug>` page after restoring a version, start sessions from a
  separate editor agent profile that runs the launcher.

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
