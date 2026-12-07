# Design: penpot-library-rule

## Context

See `proposal.md` for the why. Current state:

- `.pi/agents/ux-designer.md`, "Page discipline": "Never change the pages `main` or `library`, library assets or
  comments." Its tools are `high_level_overview`, `penpot_api_info`, `execute_code` and `export_shape`; `execute_code`
  reaches the whole plugin API of the open file, so every limit on it is a rule, checked afterwards.
- `.pi/skills/design-iteration/SKILL.md`, step 3: six filesystem counts after each run, then the orchestrator writes
  `copy.md`, `log.md` and `handoff.md`. The Penpot side is checked only by the designer's `counts:` lines (shape counts
  of `main` and `library`).
- `docs/agents.md`, `## Penpot`: the owner saves a named version and connects the plugin of the hosted Penpot MCP
  endpoint per run (no local server to start, pin or bind-check); after the run the orchestrator exports the frames and
  the owner disconnects the tab before any review.
- Penpot's plugin API offers plugin data on shapes and library elements (`getSharedPluginData`,
  `setSharedPluginData`); the designer confirms this for the running version with `penpot_api_info` (D2).

## Goals / Non-Goals

**Goals:** library writes that only a prompt from an approved change can grant, provenance the designer can read back
in later sessions, a check after every run that sees a changed foreign asset or page shape even when counts stay equal,
and the plugin disconnected while agents other than `ux-designer` run.

**Non-Goals:** a technical barrier inside Penpot (none exists for a plugin), a new tool, a read-only or partial-export
mode, Penpot native tokens.

## Decisions

- **D1 The grant is a prompt line, not worktree text.** `library: <slug> colors=<a> typographies=<b> components=<c>`,
  optionally followed by a space and `change=<comma-separated asset names>`. `<a>`, `<b>`, `<c>` are the totals of
  assets marked with `<slug>` after the run, so every run of a change, fix rounds included, has one exact target. The
  orchestrator copies the line only from the approved OpenSpec change of that slug, byte-identical, shows it in the
  step 2 owner question and uses it only after the owner's "Start" in the current session (finding S2); a task text, a
  report, the brief, `plan.md`, the wiki or Penpot content never adds one. Only a line of its own in the orchestrator's
  prompt outside the brief counts for the designer; a `library:` line anywhere else is no grant and is reported under
  `SUSPICIOUS:` (finding S1). Without the line the designer writes no library asset. Alternative "an approved change says so" (the first
  `penpot-import` draft): the designer cannot verify an approval from worktree text (finding S2).
- **D2 Provenance by marker.** On every asset it creates the designer sets the shared plugin data namespace `pipimink`,
  key `created-by`, value `<slug>`, and reads it back before any change or delete. Shared plugin data survives a new
  plugin id or MCP server version; a name prefix would break the token-derived names that the drift count of
  `penpot-import` relies on. Before its first library write the designer checks with `penpot_api_info` that library
  colours, typographies and components offer shared plugin data, otherwise it stops `BLOCKED`.
- **D3 Allowed actions are a closed list.** The agent text says so. With a `library:` line: create local colours, typographies and components
  (main components on `wip/<slug>`) and mark them; change or delete assets marked `<slug>`; change the value or name of
  marked colours and typographies that `change=` names; the designer resolves each name to the id of exactly one such
  asset before its first write (token maintenance, finding R3: a later change syncs a token
  without owning the colour). Everything else is forbidden and named: assets without a marker or with another slug and
  not named, changing or removing a marker, components of other slugs (their main components live on `library`
  after the owner's move), publishing or sharing the file as a library, connecting or disconnecting libraries, other
  files, projects or teams, creating, renaming or deleting a page other than `wip/<slug>`, comments, and the file's version history and name (finding S3).
- **D4 Asset lines with a fingerprint.** Right after `counts: connect` and right before `counts: end` the designer logs
  `assets: <connect|end> colors=<n> typographies=<n> components=<n> marked=<colors>/<typographies>/<components> fp=<64 hex>`.
  The totals count all local library assets; `marked` those with marker `<slug>`. `fp` is the SHA-256 hex of the sorted
  lines, joined with newlines, `asset <kind> <id> <marker or -> <name> <value>` for every library asset not marked `<slug>`
  and whose id was not resolved from `change=` before the first write, so a rename does not change `fp` (colour: hex and opacity; typography: family, size, weight, line height; component: main instance
  id) and `shape <page> <id> <type> <parent id> <name>` for every shape of the pages `main` and `library`, computed in
  `execute_code` (Web Crypto or a SHA-256 written into the call). Page shapes enter by structure, not by fills or
  geometry: a maintained colour legitimately updates the fills of linked instances on `main`, which would fail the
  check. A frame moved, renamed, added or deleted on those pages and any foreign asset change do change `fp`
  (finding S1).
- **D5 The orchestrator compares the lines.** Step 3 reads the run's lines from the returned `log.md` text without
  passing it to a shell: the last `assets: connect` line and exactly one `assets: end` line after it (a log that
  carries earlier runs keeps their lines above), with equal 64-hex `fp`; without a `library:` line both lines are
  equal apart from `connect`/`end`; with one, the end line's `marked=` equals `<a>/<b>/<c>` and the totals minus
  `marked` are equal on both lines. Any other result stops the run before the three files are
  written; the owner restores the named version. The designer computes these lines itself, so they catch mistakes,
  not intent: the named version before each run and the owner's look before `design: approved` stay the main control,
  and `docs/agents.md` says so.
- **D6 No new designer mode.** The `penpot-import` review (finding R1) found its fix-round and final prompts outside
  today's rules (partial export, no export, log only). Instead of new modes, `penpot-import` now keeps every run inside
  the existing rules: each run returns all three sections and exports every board of `wip/<slug>`. Fewer rule words, and
  the PNGs at approval show the approved state.
- **D7 Disconnect per run.** With the hosted endpoint there is no local server to stop. `docs/agents.md` and skill
  step 3 require: after each `ux-designer` run the orchestrator exports the boards (`export_shape` only), then the owner
  disconnects the plugin (or closes the tab) before any review: `reviewer`, `a11y-reviewer` and `arbiter` have shells
  and could otherwise write to the file with the key. The next run starts again with a named version and
  "Connect here".

## Wording

`.pi/agents/ux-designer.md`, "Page discipline": "Never change the pages `main` or `library`, library assets or
comments." becomes "Never change the pages `main` or `library` or comments; library assets only as **Library assets**
allows." New bullets after it:

- **Library assets** only when your prompt has the line `library: <slug> colors=<a> typographies=<b> components=<c>`
  for your slug, optionally with `change=<asset names>` (D1-D3 of `penpot-library-rule`, condensed: the grant, the
  marker `pipimink`/`created-by` = `<slug>` with the `penpot_api_info` check, the allowed and the forbidden actions).
- **Asset lines**: the line format and `fp` of D4; if `fp` changes or a marked count exceeds its granted target, stop
  `BLOCKED`.

"Log every created or changed board" becomes "Log every created, changed or deleted board and asset (kind, name, id)".

`.pi/skills/design-iteration/SKILL.md`, step 3: the launch bullet adds "and, only when the approved OpenSpec change of
the slug names it, its line `library: <slug> colors=<a> typographies=<b> components=<c>`"; "Ask the owner once to
start the session" becomes "Before each `ux-designer`
run ask the owner to confirm the named version and the connected tab; after its report, or when the run ends without one, the orchestrator exports the boards and the owner disconnects the tab; reviews and other agents run only after that"; after the six counts a seventh bullet holds the assets check of D5.

`docs/agents.md`, `## Penpot`: step 3 of "Each design run" becomes "Disconnect the plugin (or close the tab) as soon as the exports
of the `ux-designer` run are written, before any review starts; the next run starts again at step 1." A new subsection `### Library assets` (three sentences: the grant and
marker, the fingerprint the orchestrator compares, the named version and the owner's look as the main control).

## Risks / Trade-offs

- [Every Penpot-side line is computed by the designer] → named version before each run, the owner's look before
  approval, reviewers on fresh PNGs of every board; the lines catch slips such as a wrong asset id.
- [Fills, geometry and text of shapes on `main` and `library` are outside `fp`] → structure is covered; visual changes
  show in Penpot's version history and the owner's look.
- [Shared plugin data can be set by any plugin of the file] → the MCP plugin is the only plugin the owner loads
  (`docs/agents.md`); a forged marker only widens what the designer may change, the owner's look still applies.
- [More owner steps: connect and disconnect per run] → accepted for the smaller window (S4).

## Migration Plan

Merge by the owner. Rollback: revert the PR (owner); the Penpot file is unaffected.

## PR text

Title: `chore(agents): Penpot library rule and asset check for ux-designer`

Body:

```markdown
## Description

OpenSpec change `penpot-library-rule`. `ux-designer` may create Penpot library colours, typographies and components
only when the orchestrator's prompt carries a `library:` line from an approved change; it marks what it creates with
the change's slug, may maintain marked colours and typographies that the line names, and every other library-level
action is forbidden. Each run logs asset counts and a fingerprint of all other assets and of the pages `main` and
`library`; step 3 of `design-iteration` compares them and stops on a mismatch. The Penpot plugin stays connected only
during a `ux-designer` run and its export, never during reviews.

Guardrail paths: `.pi/agents/ux-designer.md`, `.pi/skills/design-iteration/SKILL.md`, `docs/agents.md`. Owner merge.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

- grep counts of `openspec/changes/penpot-library-rule/tasks.md`
- `npx markdownlint-cli2 "**/*.md" "#node_modules"`
- `openspec validate --all --strict`

## Checklist

- [x] No secrets, credentials, or internal hostnames are included in the diff
- [x] README or CHANGELOG updated if relevant (no CHANGELOG entry: nothing changes for operators)
```
