# Spec Delta: penpot-design-session

## Purpose

Defines what a console design session may change in the Penpot file `PiPiMink UI` and what the orchestrator checks
after each `ux-designer` run, so library writes stay granted, visible and reversible.

## ADDED Requirements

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
