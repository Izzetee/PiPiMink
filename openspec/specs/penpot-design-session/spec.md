# penpot-design-session Specification

## Purpose

Defines what a console design session may change in the Penpot file `PiPiMink UI` and what the orchestrator checks
after each `ux-designer` run, so library writes stay granted, visible and reversible.

## Requirements

### Requirement: Library writes need a prompt grant

`ux-designer` SHALL write Penpot library assets only when its prompt carries the line
`library: <slug> colors=<a> typographies=<b> components=<c>` (optionally with `change=<asset names>`) for its run's
slug, and the orchestrator SHALL add that line only from the approved OpenSpec change of that slug. The designer's tools
SHALL stay unchanged.

#### Scenario: Grant source

- **WHEN** the orchestrator launches a designer run
- **THEN** the line is byte-identical to the change text, stands on a line of its own outside the brief and is used
  only after the owner's "Start" in the current session; a `library:` line anywhere else is no grant

#### Scenario: Grant documented in both files

- **WHEN** `grep -c 'library: <slug> colors=<a> typographies=<b> components=<c>' .pi/agents/ux-designer.md
  .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints a count of at least `1` for each file

#### Scenario: Old blanket ban replaced, tools unchanged

- **WHEN** ``grep -c '`library`, library assets' .pi/agents/ux-designer.md`` and
  `git diff origin/main -- .pi/agents/ux-designer.md | grep -c '^[-+]tools:'` run
- **THEN** both print `0`

### Requirement: Marked assets

With a grant, `ux-designer` SHALL mark every asset it creates with the shared plugin data `pipimink`/`created-by` set to
the slug, SHALL change or delete only assets marked with that slug, and SHALL change only the value or name of other
marked colours and typographies that `change=` names.

#### Scenario: Rule text names the marker and its probe

- **WHEN** `for p in created-by penpot_api_info; do grep -c "$p" .pi/agents/ux-designer.md; done` runs
- **THEN** every printed count is at least `1`

### Requirement: Closed list of library actions

The list of allowed library actions SHALL be closed: `ux-designer` SHALL NOT change unmarked assets or any marker, publish or share the file as a library, connect or
disconnect libraries, touch other files, projects or teams, change the file's version history or name, or create, rename or delete a page other than `wip/<slug>`.

#### Scenario: Rule text names the forbidden actions

- **WHEN** `for p in publish disconnect; do grep -c "$p" .pi/agents/ux-designer.md; done` runs
- **THEN** every printed count is at least `1`

### Requirement: Asset check after each designer run

Every designer run SHALL log one `assets: connect` and one `assets: end` line with the asset totals, the counts marked
with the slug and a SHA-256 fingerprint of all other library assets and of the shapes of the pages `main` and
`library`. The orchestrator SHALL write none of the returned files and SHALL tell the owner to restore the named version
when the fingerprints differ, when the lines differ without a grant, or when the marked counts at the end differ from
the grant.

#### Scenario: Check present in the skill

- **WHEN** `grep -c 'assets: connect' .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints at least `1`

#### Scenario: Foreign asset changed

- **WHEN** a returned `log.md` has `assets: connect … fp=<x>` and `assets: end … fp=<y>` with `<x>` not equal to `<y>`
- **THEN** step 3 of `design-iteration` stops, writes none of `copy.md`, `log.md` and `handoff.md` and points the owner
  to the named version

#### Scenario: More assets than granted

- **WHEN** the prompt granted `colors=64 typographies=40 components=0` and the end line reports `marked=64/40/1`
- **THEN** step 3 stops in the same way

### Requirement: Penpot server off during reviews

The owner's procedure SHALL start the Penpot MCP server for one `ux-designer` run and stop it when that run ends,
before any review or other agent runs, and SHALL name the named version and the owner's look before approval as the
main control over the designer's Penpot writes.

#### Scenario: Procedure text

- **WHEN** `grep -c '^### Library assets$' docs/agents.md` and
  `grep -c 'Stop the server immediately after the session' docs/agents.md` run
- **THEN** they print `1` and `0`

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

### Requirement: Active tab and restore check

The owner's procedure SHALL tell the owner to keep the browser tab with the Penpot file active (site on the "always
keep active" list or the saver off during a run), because frozen background tabs break the plugin connection. After
restoring a named version the designer SHALL check the page `wip/<slug>` and the ledger SHALL record leftovers.

#### Scenario: Procedure text

- **WHEN** `grep -ci 'always keep active' docs/agents.md` and `grep -ci 'leftovers' docs/agents.md` run
- **THEN** each prints at least `1`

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

### Requirement: Post-run checks through the tool when available

After each designer run the orchestrator SHALL, when the maintainer-provided tool `penpot_postrun_checks` is available,
call it first, before any git command, for checks 1 and 5 with `launch_time` and `repo_dir`, then run shell checks 2,
3, 4. A check SHALL pass only when its value is exactly `0`; else the run SHALL stop, the maintainer decides and the
ledger records it. Without the tool checks 1 to 5 SHALL run in the shell in that order.

#### Scenario: Tool documented in the docs and the skill

- **WHEN** `grep -c 'penpot_postrun_checks' docs/agents.md .pi/skills/design-iteration/SKILL.md` runs
- **THEN** it prints at least `1` for each file

#### Scenario: Order with the tool

- **WHEN** the tool is available
- **THEN** checks 1 and 5 run through the tool before any git command, then checks 2, 3, 4 in the shell

#### Scenario: Non-zero check stops

- **WHEN** the tool answers `check5=2` with `check5-where:` lines
- **THEN** the orchestrator stops, shows the lines to the maintainer and records his decision in the ledger

#### Scenario: Fallback kept

- **WHEN** the tool is not available
- **THEN** checks 1, 2, 3, 4, 5 run as the shell commands of `design-iteration`, in that order

#### Scenario: No tool for designer and reviewers

- **WHEN** ``grep -c 'penpot_postrun_checks' .pi/agents/ux-designer.md .pi/agents/reviewer.md
  .pi/agents/a11y-reviewer.md`` runs
- **THEN** every printed count is `0`

### Requirement: Designer timeout and updater pause

`ux-designer` SHALL set `timeoutMs: 5400000` (90 minutes) in its frontmatter without a change to its `tools:` line, and
the owner's procedure SHALL tell the maintainer to pause skill auto-updaters during a design change, because check 5
counts files they rewrite.

#### Scenario: Timeout set, tools unchanged

- **WHEN** `grep -c '^timeoutMs: 5400000$' .pi/agents/ux-designer.md` and
  `git diff origin/main -- .pi/agents/ux-designer.md | grep -c '^[-+]tools:'` run
- **THEN** they print `1` and `0`

#### Scenario: Updater pause documented

- **WHEN** `grep -ci 'auto-updaters' docs/agents.md` runs
- **THEN** it prints at least `1`
